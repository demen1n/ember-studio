package config

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// writeHistory makes a history of n different statements of about 400 bytes
// over the last years, the oldest first; every thousandth has a rare word.
func writeHistory(t *testing.T, dir, profileID string, n int) {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o700))
	f, err := os.Create(filepath.Join(dir, profileID+".jsonl")) //nolint:gosec // a file of the test
	require.NoError(t, err)
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	const years = 5 * 365 * 24 * time.Hour
	start := time.Now().Add(-years)
	for i := range n {
		word := ""
		if i%1000 == 0 {
			word = " -- Редкое"
		}
		require.NoError(t, enc.Encode(HistoryEntry{
			Time: start.Add(years / time.Duration(n) * time.Duration(i)),
			SQL: fmt.Sprintf("select g.id, g.name, g.price%s\nfrom goods g join stock s on s.goods_id = g.id\nwhere g.id = %d %s",
				word, i, strings.Repeat("and s.qty > 0 ", 20)),
			Elapsed: 5, Rows: 1, Stats: &ExecStats{Fetches: 100, IdxReads: 10},
		}))
	}
	require.NoError(t, w.Flush())
	require.NoError(t, f.Close())
}

func heap() uint64 {
	s := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	metrics.Read(s)
	return s[0].Value.Uint64()
}

// peak runs f and returns how long it took and how much the heap grew at most.
func peak(f func()) (took time.Duration, grew uint64) {
	runtime.GC()
	before := heap()
	var top atomic.Uint64
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			top.Store(max(top.Load(), heap()))
			select {
			case <-stop:
				return
			case <-time.After(time.Millisecond):
			}
		}
	}()
	start := time.Now()
	f()
	took = time.Since(start)
	close(stop)
	<-stopped
	return took, top.Load() - min(before, top.Load())
}

// TestHistoryMeasure prints how the history does when it is large (#235):
//
//	EMBER_MEASURE=1 go test -v -run TestHistoryMeasure ./internal/config
func TestHistoryMeasure(t *testing.T) { //nolint:paralleltest // it measures time and memory
	if os.Getenv("EMBER_MEASURE") == "" {
		t.Skip("EMBER_MEASURE is not set")
	}
	mb := func(b uint64) string { return fmt.Sprintf("%d MB", b>>20) }
	for _, n := range []int{10_000, 100_000, 1_000_000} {
		dir := t.TempDir()
		writeHistory(t, dir, "aa", n)
		st, err := os.Stat(filepath.Join(dir, "aa.jsonl"))
		require.NoError(t, err)
		t.Logf("%d entries, file %s", n, mb(uint64(st.Size()))) //nolint:gosec // a size

		// The first statement of the day reads the file.
		h := NewHistory(dir, DefaultHistoryFold)
		took, _ := peak(func() { require.NoError(t, h.Add("aa", HistoryEntry{Time: time.Now(), SQL: "first"})) })
		t.Logf("  first Add: %v", took)

		h = NewHistory(dir, DefaultHistoryFold)
		var total int
		took, grew := peak(func() { _, total, err = h.Find([]string{"aa"}, HistoryQuery{}, 500) })
		require.NoError(t, err)
		require.Greater(t, total, n)
		runtime.GC()
		t.Logf("  first Find: %v, peak %s, kept %s", took, mb(grew), mb(heap()))

		week := time.Now().Add(-7 * 24 * time.Hour)
		for name, q := range map[string]HistoryQuery{
			"no filter": {}, "often": {Text: "goods"}, "rare": {Text: "редкое"}, "none": {Text: "no such text"},
			"week": {From: week}, "unique": {Unique: true}, "often, unique": {Text: "goods", Unique: true},
		} {
			took, grew := peak(func() { _, total, err = h.Find([]string{"aa"}, q, 500) })
			require.NoError(t, err)
			t.Logf("  %-14s %v, peak %s, found %d", name, took, mb(grew), total)
		}

		// Statements run while the list is searched over and over.
		stop, stopped := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(stopped)
			for {
				select {
				case <-stop:
					return
				default:
					_, _, _ = h.Find([]string{"aa"}, HistoryQuery{Text: "goods"}, 500)
				}
			}
		}()
		var worst time.Duration
		for range 100 {
			start := time.Now()
			require.NoError(t, h.Add("aa", HistoryEntry{Time: time.Now(), SQL: "x"}))
			worst = max(worst, time.Since(start))
			time.Sleep(5 * time.Millisecond)
		}
		close(stop)
		<-stopped
		t.Logf("  Add during a search, the longest of 100: %v", worst)

		three := t.TempDir()
		for _, id := range []string{"aa", "bb", "cc"} {
			writeHistory(t, three, id, n/3)
		}
		h = NewHistory(three, DefaultHistoryFold)
		_, _, err = h.Find([]string{"aa", "bb", "cc"}, HistoryQuery{}, 500)
		require.NoError(t, err)
		took, grew = peak(func() { _, _, err = h.Find([]string{"aa", "bb", "cc"}, HistoryQuery{}, 500) })
		require.NoError(t, err)
		t.Logf("  the same in 3 profiles, no filter: %v, peak %s", took, mb(grew))
	}
}

package diag

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRotatingFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	r, err := OpenRotating(path, 10, 3)
	require.NoError(t, err)

	for _, rec := range []string{"aaaaaa\n", "bbbbbb\n", "cccccc\n", "dddddd\n"} {
		_, err := r.Write([]byte(rec))
		require.NoError(t, err)
	}
	require.NoError(t, r.Close())

	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // test temp dir
		if err != nil {
			return "<none>"
		}
		return string(data)
	}
	assert.Equal(t, "dddddd\n", read("app.log"))
	assert.Equal(t, "cccccc\n", read("app.1.log"))
	assert.Equal(t, "bbbbbb\n", read("app.2.log"))
	assert.Equal(t, "<none>", read("app.3.log"), "three files in all")

	// Reopening appends to the current file.
	r, err = OpenRotating(path, 100, 3)
	require.NoError(t, err)
	_, err = r.Write([]byte("eeeeee\n"))
	require.NoError(t, err)
	require.NoError(t, r.Close())
	assert.Equal(t, "dddddd\neeeeee\n", read("app.log"))
}

func TestOps(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	ops := NewOps(log, func(op string) time.Duration {
		if op == "slow" {
			return -1 // even when the clock did not tick
		}
		return time.Hour
	})

	ops.Start("fast", "conn", "c1").End(nil, nil)
	ops.Start("fast").End(errors.New("boom"), func(error) []any { return []any{"code", 42} })
	ops.Start("slow").End(nil, nil)
	ops.Start("complete.items").End(nil, nil) // frequent: counted, not logged

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	require.Len(t, lines, 3)
	assert.Contains(t, lines[0], "level=DEBUG")
	assert.Contains(t, lines[0], "op=fast")
	assert.Contains(t, lines[0], "conn=c1")
	assert.Contains(t, lines[1], "level=WARN")
	assert.Contains(t, lines[1], "code=42")
	assert.NotContains(t, lines[1], "boom", "errAttr decides what the error shows")
	assert.Contains(t, lines[2], "level=WARN")
	assert.Contains(t, lines[2], "slow=true")

	sum := ops.Summary()
	require.Len(t, sum, 3)
	assert.Equal(t, "complete.items", sum[0].Op)
	assert.Equal(t, 1, sum[0].Count)
	assert.Equal(t, "fast", sum[1].Op)
	assert.Equal(t, 2, sum[1].Count)
	assert.Equal(t, 1, sum[1].Failed)
	assert.Equal(t, 1, sum[2].Slow)
}

func TestNilOps(t *testing.T) {
	t.Parallel()

	var ops *Ops
	ops.Start("x").End(errors.New("ignored"), nil)
	assert.Nil(t, ops.Summary())
}

func TestPercentile(t *testing.T) {
	t.Parallel()

	var s []time.Duration
	for i := 1; i <= 100; i++ {
		s = append(s, time.Duration(i))
	}
	assert.Equal(t, time.Duration(50), percentile(s, 50))
	assert.Equal(t, time.Duration(95), percentile(s, 95))
	assert.Equal(t, time.Duration(100), percentile(s, 100))
	assert.Equal(t, time.Duration(0), percentile(nil, 50))
}

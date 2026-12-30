package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// find returns the texts found in one profile.
func find(t *testing.T, h *History, id string, q HistoryQuery) []string {
	t.Helper()
	rows, total, err := h.Find([]string{id}, q, 100)
	require.NoError(t, err)
	assert.Equal(t, len(rows), total)
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.SQL)
	}
	return out
}

func TestHistoryFind(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := NewHistory(dir, 100)
	add := func(id string, at int64, sql string) {
		require.NoError(t, h.Add(id, HistoryEntry{Time: time.Unix(at, 0), SQL: sql}))
	}
	add("ab12", 1, "select 1 from T")
	add("cd34", 2, "select 2 from T")
	add("ab12", 3, "update T")
	add("ab12", 4, "select 1 from T")

	for name, h := range map[string]*History{"same": h, "read again": NewHistory(dir, 100)} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, []string{"select 1 from T", "update T", "select 1 from T"}, find(t, h, "ab12", HistoryQuery{}))
			assert.Equal(t, []string{"select 1 from T", "select 1 from T"}, find(t, h, "ab12", HistoryQuery{Text: "FROM t"}))
			assert.Equal(t, []string{"select 1 from T", "update T"}, find(t, h, "ab12", HistoryQuery{Unique: true}))
			assert.Equal(t, []string{"update T"},
				find(t, h, "ab12", HistoryQuery{From: time.Unix(3, 0), To: time.Unix(4, 0)}))
			assert.Empty(t, find(t, h, "ffff", HistoryQuery{}))

			ids, err := h.ProfileIDs()
			require.NoError(t, err)
			assert.Equal(t, []string{"ab12", "cd34"}, ids)
			rows, total, err := h.Find(ids, HistoryQuery{}, 3)
			require.NoError(t, err)
			assert.Equal(t, 4, total)
			require.Len(t, rows, 3)
			assert.Equal(t, "cd34", rows[2].ProfileID, "by time over all profiles")
		})
	}
}

// TestHistoryFold: nothing but repeated old runs goes away.
func TestHistoryFold(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := NewHistory(dir, 3)
	now := time.Now()
	year := now.AddDate(-1, 0, 0)
	for i, sql := range []string{"tricky", "daily", "daily", "daily"} {
		require.NoError(t, h.Add("ab12", HistoryEntry{Time: year.Add(time.Duration(i) * time.Hour), SQL: sql}))
		require.Len(t, find(t, h, "ab12", HistoryQuery{}), i+1, "read once, then kept up")
	}
	for range 2 {
		require.NoError(t, h.Add("ab12", HistoryEntry{Time: now, SQL: "new"}))
	}
	assert.Len(t, find(t, h, "ab12", HistoryQuery{}), 6)

	want := []string{"new", "new", "daily", "tricky"}
	assert.Equal(t, want, find(t, NewHistory(dir, 3), "ab12", HistoryQuery{}))
	assert.Equal(t, want, find(t, NewHistory(dir, 100), "ab12", HistoryQuery{}), "the file is folded too")
}

func TestHistoryTornLine(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "01.jsonl"), []byte("{\"sql\":\"a\"}\n{\"sql\":"), 0o600))
	assert.Equal(t, []string{"a"}, find(t, NewHistory(dir, 10), "01", HistoryQuery{}))
}

func TestBadProfileID(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, id := range []string{"", "../x", "AB", "a/b"} {
		require.ErrorIs(t, NewHistory(dir, 10).Add(id, HistoryEntry{}), ErrBadProfileID, id)
		_, err := NewDrafts(dir).Load(id)
		require.ErrorIs(t, err, ErrBadProfileID, id)
	}
}

func TestDrafts(t *testing.T) {
	t.Parallel()
	d := NewDrafts(t.TempDir())

	got, err := d.Load("0a")
	require.NoError(t, err)
	assert.Empty(t, got)

	want := []Draft{
		{ID: "d1", Title: "SQL", Tabs: []DraftTab{{Title: "Запрос 1", Text: "select 'привет' from rdb$database"}, {Title: "Запрос 2"}}, Active: 1},
		{ID: "d2", Title: "SQL 2", Tabs: []DraftTab{{Title: "Запрос 1"}}},
	}
	require.NoError(t, d.Save("0a", want))
	got, err = d.Load("0a")
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

// TestDraftsBeforeTabs: an editor saved before query tabs opens with one tab.
func TestDraftsBeforeTabs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	old := `[{"id":"d1","title":"SQL","text":"select 1 from rdb$database"},{"id":"d2","title":"SQL 2","text":""}]`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "0a.json"), []byte(old), 0o600))

	got, err := NewDrafts(dir).Load("0a")
	require.NoError(t, err)
	assert.Equal(t, []Draft{
		{ID: "d1", Title: "SQL", Tabs: []DraftTab{{Text: "select 1 from rdb$database"}}},
		{ID: "d2", Title: "SQL 2", Tabs: []DraftTab{{}}},
	}, got)
}

// TestDraftsBroken: a file that cannot be decoded is kept under another name.
func TestDraftsBroken(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "0a.json")
	require.NoError(t, os.WriteFile(path, []byte(`[{"id":`), 0o600))

	_, err := NewDrafts(dir).Load("0a")
	require.Error(t, err)
	assert.NoFileExists(t, path)
	assert.FileExists(t, path+".broken")
}

func TestHistoryClear(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := NewHistory(dir, 3)
	require.NoError(t, h.Clear("ab12"), "nothing to clear")
	require.NoError(t, h.Add("ab12", HistoryEntry{SQL: "select 1"}))
	require.NoError(t, h.Add("cd34", HistoryEntry{SQL: "select 2"}))

	require.NoError(t, h.Clear("ab12"))
	assert.NoFileExists(t, filepath.Join(dir, "ab12.jsonl"))
	for _, store := range []*History{h, NewHistory(dir, 3)} {
		assert.Empty(t, find(t, store, "ab12", HistoryQuery{}))
		assert.Len(t, find(t, store, "cd34", HistoryQuery{}), 1, "of another profile")
	}

	require.NoError(t, h.Add("ab12", HistoryEntry{SQL: "select 3"}))
	assert.Len(t, find(t, h, "ab12", HistoryQuery{}), 1)
	require.ErrorIs(t, h.Clear("../x"), ErrBadProfileID)
}

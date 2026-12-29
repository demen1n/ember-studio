package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := NewHistory(dir, 3)

	for i := range 7 {
		require.NoError(t, h.Add("ab12", HistoryEntry{Time: time.Unix(int64(i), 0), SQL: fmt.Sprintf("select %d from T", i), Rows: -1}))
	}
	got, err := h.Search("ab12", "", 100)
	require.NoError(t, err)
	assert.Equal(t, "select 6 from T", got[0].SQL)
	assert.LessOrEqual(t, len(got), 6, "trimmed past twice the limit")

	// A fresh store reads the file back.
	got, err = NewHistory(dir, 3).Search("ab12", "FROM t", 2)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "select 6 from T", got[0].SQL)
	assert.Equal(t, "select 5 from T", got[1].SQL)

	got, err = h.Search("ab12", "select 1 ", 10)
	require.NoError(t, err)
	assert.Empty(t, got)

	got, err = h.Search("ffff", "", 10)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestHistoryTornLine(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "01.jsonl"), []byte("{\"sql\":\"a\"}\n{\"sql\":"), 0o600))
	got, err := NewHistory(dir, 10).Search("01", "", 10)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "a", got[0].SQL)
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
		got, err := store.Search("ab12", "", 10)
		require.NoError(t, err)
		assert.Empty(t, got)
		got, err = store.Search("cd34", "", 10)
		require.NoError(t, err)
		assert.Len(t, got, 1, "of another profile")
	}

	require.NoError(t, h.Add("ab12", HistoryEntry{SQL: "select 3"}))
	got, err := h.Search("ab12", "", 10)
	require.NoError(t, err)
	assert.Len(t, got, 1)
	require.ErrorIs(t, h.Clear("../x"), ErrBadProfileID)
}

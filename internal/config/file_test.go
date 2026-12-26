package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAppendAfterTornLine: a crash left a line without its end; what is
// added later must not be glued to it.
func TestAppendAfterTornLine(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "01.jsonl")
	require.NoError(t, os.WriteFile(path, []byte("{\"sql\":\"a\"}\n{\"sql\":"), 0o600))

	require.NoError(t, NewHistory(dir, 10).Add("01", HistoryEntry{SQL: "b"}))
	got, err := NewHistory(dir, 10).Search("01", "", 10)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "b", got[0].SQL)
	assert.Equal(t, "a", got[1].SQL)
}

// TestHistoryLongLine: a huge statement does not hide the ones after it.
func TestHistoryLongLine(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := NewHistory(dir, 10)
	require.NoError(t, h.Add("01", HistoryEntry{SQL: strings.Repeat("x", 17<<20)}))
	require.NoError(t, h.Add("01", HistoryEntry{SQL: "after"}))

	got, err := NewHistory(dir, 10).Search("01", "", 10)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "after", got[0].SQL)
}

// TestDraftsUnread: drafts that could not be read are not overwritten by
// the empty editor shown instead of them.
func TestDraftsUnread(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "0a.json")
	// A directory in place of the file: reading fails on every system.
	require.NoError(t, os.Mkdir(path, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(path, "texts"), []byte("mine"), 0o600))

	d := NewDrafts(dir)
	_, err := d.Load("0a")
	require.Error(t, err)

	want := []Draft{{ID: "new", Tabs: []DraftTab{{Text: "x"}}}}
	require.NoError(t, d.Save("0a", want))
	assert.FileExists(t, filepath.Join(path+".broken", "texts"))
	got, err := d.Load("0a")
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

package api

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/config"
)

func TestDrafts(t *testing.T) {
	t.Parallel()
	a := newTestApp(t)
	path := filepath.Join(t.TempDir(), "s.sql")
	require.NoError(t, os.WriteFile(path, []byte("on disk"), 0o600))

	script := func(id string, s config.ScriptDraft) config.Draft {
		return config.Draft{ID: id, Type: config.DraftScript, Title: id, Script: &s}
	}
	gone := path + ".gone"
	require.NoError(t, a.SaveDrafts("0a", []config.Draft{
		script("same", config.ScriptDraft{Path: path, Encoding: Encoding1251}),
		script("edited", config.ScriptDraft{Path: path, Encoding: EncodingUTF8, Edited: true, Text: "mine"}),
		script("gone", config.ScriptDraft{Path: gone, Encoding: EncodingUTF8}),
		script("gone, edited", config.ScriptDraft{Path: gone, Encoding: EncodingUTF8, Edited: true, Text: "mine"}),
		script("new", config.ScriptDraft{Encoding: EncodingUTF8, Edited: true, Text: "mine"}),
		{ID: "table", Type: config.DraftObject, Kind: "table", Name: "T", Open: true},
		{ID: "search", Type: "search"},
	}))

	got, err := a.Drafts("0a")
	require.NoError(t, err)
	assert.Equal(t, []config.Draft{
		script("same", config.ScriptDraft{Path: path, Encoding: EncodingUTF8, Text: "on disk", Saved: "on disk"}),
		script("edited", config.ScriptDraft{Path: path, Encoding: EncodingUTF8, Edited: true, Text: "mine", Saved: "on disk"}),
		script("gone, edited", config.ScriptDraft{Path: gone, Encoding: EncodingUTF8, Edited: true, Text: "mine"}),
		script("new", config.ScriptDraft{Encoding: EncodingUTF8, Edited: true, Text: "mine"}),
		{ID: "table", Type: config.DraftObject, Kind: "table", Name: "T", Open: true},
		{ID: "search", Type: "search"},
	}, got)
	assert.NotContains(t, a.logs.String(), "s.sql")
}

// TestDraftsLateFile: a file that does not answer keeps no other tab waiting.
func TestDraftsLateFile(t *testing.T) {
	t.Parallel()
	a := newTestApp(t)
	hang := make(chan struct{})
	t.Cleanup(func() { close(hang) })
	read := func(path string) (*ScriptFile, error) {
		if path == "slow" {
			<-hang
			return nil, errors.New("gone")
		}
		return &ScriptFile{Text: "text", Encoding: EncodingUTF8}, nil
	}
	drafts := []config.Draft{
		{ID: "1", Type: config.DraftScript, Script: &config.ScriptDraft{Path: "slow"}},
		{ID: "2", Type: config.DraftScript, Script: &config.ScriptDraft{Path: "fast"}},
	}

	got := a.fillScripts(drafts, read, 200*time.Millisecond)
	require.Len(t, got, 1)
	assert.Equal(t, "2", got[0].ID)
	assert.Equal(t, "text", got[0].Script.Text)
}

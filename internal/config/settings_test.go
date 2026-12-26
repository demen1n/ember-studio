package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettingsFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "app", "settings.json")
	f := NewSettingsFile(path)

	s, err := f.Load()
	require.NoError(t, err)
	assert.Equal(t, Settings{Panels: map[string]int{}, Favorites: []Favorite{}, Snippets: []Snippet{}}, s)

	want := Settings{
		Theme:      "dark",
		Scale:      125,
		CodeFont:   CodeFont{Family: "PragmataPro Mono", Size: 15, Ligatures: true},
		GridFont:   GridFont{Family: "code", Size: 13},
		DateFormat: "iso", DecimalMark: "point", TriggerView: "form", EndIdleTx: true,
		Panels:    map[string]int{"size:explorer": 300, "flag:explorer": 0},
		Favorites: []Favorite{{Profile: "p1", Kind: "table", Name: "GOODS"}},
		Snippets:  []Snippet{{Name: "sel", Text: "select $1"}},
	}
	require.NoError(t, f.Save(want))
	s, err = f.Load()
	require.NoError(t, err)
	assert.Equal(t, want, s)

	// A file of another version: unknown fields are ignored.
	require.NoError(t, os.WriteFile(path, []byte(`{"theme":"light","future":{"a":1}}`), 0o600))
	s, err = f.Load()
	require.NoError(t, err)
	assert.Equal(t, Settings{Theme: "light", Panels: map[string]int{}, Favorites: []Favorite{}, Snippets: []Snippet{}}, s)
}

func TestSettingsFileBroken(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "settings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"theme":`), 0o600))
	f := NewSettingsFile(path)

	s, err := f.Load()
	require.Error(t, err)
	assert.Equal(t, Settings{Panels: map[string]int{}, Favorites: []Favorite{}, Snippets: []Snippet{}}, s)
	kept, err := os.ReadFile(path + ".bad") //nolint:gosec // test temp dir
	require.NoError(t, err)
	assert.Equal(t, `{"theme":`, string(kept))

	_, err = f.Load()
	require.NoError(t, err)
}

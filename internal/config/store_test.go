package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStoreMissingFile(t *testing.T) {
	t.Parallel()

	s, err := Open(filepath.Join(t.TempDir(), "nested", "connections.json"))
	require.NoError(t, err)
	assert.Empty(t, s.List())
}

func TestStoreRoundTrip(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "nested", "connections.json")
	s, err := Open(path)
	require.NoError(t, err)

	b, err := s.Save(Profile{Name: "beta", Host: "h", Database: "d", User: "u"})
	require.NoError(t, err)
	require.NotEmpty(t, b.ID)
	assert.Equal(t, DefaultPort, b.Port)

	a, err := s.Save(Profile{Name: "Alpha", Host: "h", Database: "d", User: "u", Env: EnvProd})
	require.NoError(t, err)

	a.ReadOnly = true
	_, err = s.Save(a)
	require.NoError(t, err)

	reopened, err := Open(path)
	require.NoError(t, err)

	list := reopened.List()
	require.Len(t, list, 2)
	assert.Equal(t, "Alpha", list[0].Name, "sorted by name, case-insensitive")
	assert.True(t, list[0].ReadOnly)
	assert.Equal(t, EnvProd, list[0].Env)

	got, err := reopened.Get(b.ID)
	require.NoError(t, err)
	assert.Equal(t, b, got)

	require.NoError(t, reopened.Delete(b.ID))
	_, err = reopened.Get(b.ID)
	require.ErrorIs(t, err, ErrNotFound)

	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temp files left behind")
}

func TestStoreErrors(t *testing.T) {
	t.Parallel()

	s, err := Open(filepath.Join(t.TempDir(), "connections.json"))
	require.NoError(t, err)

	_, err = s.Save(Profile{Name: "x"})
	require.ErrorIs(t, err, ErrInvalidProfile)

	_, err = s.Save(Profile{ID: "missing", Name: "x", Host: "h", Database: "d", User: "u"})
	require.ErrorIs(t, err, ErrNotFound)

	require.ErrorIs(t, s.Delete("missing"), ErrNotFound)
	assert.Empty(t, s.List(), "failed saves change nothing")
}

func TestStoreBrokenFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "connections.json")
	require.NoError(t, os.WriteFile(path, []byte("{not json"), 0o600))

	s, err := Open(path)
	require.Error(t, err)
	kept, err := os.ReadFile(path + ".bad") //nolint:gosec // test temp dir
	require.NoError(t, err)
	assert.Equal(t, "{not json", string(kept))

	_, err = s.Save(Profile{Name: "new", Host: "h", Database: "d", User: "u"})
	require.NoError(t, err)
	s, err = Open(path)
	require.NoError(t, err)
	assert.Len(t, s.List(), 1)
}

// TestStoreUnreadFile: a file that could not be read is not overwritten.
func TestStoreUnreadFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "connections.json")
	require.NoError(t, os.Mkdir(path, 0o700)) // reading fails on every system

	s, err := Open(path)
	require.Error(t, err)
	assert.Empty(t, s.List())
	_, err = s.Save(Profile{Name: "new", Host: "h", Database: "d", User: "u"})
	require.ErrorContains(t, err, "kept as they are")
	assert.DirExists(t, path)
}

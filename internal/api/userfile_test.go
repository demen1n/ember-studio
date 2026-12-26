package api

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplaceUserFile(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("modes and links of Unix")
	}
	mode := func(path string) fs.FileMode {
		st, err := os.Lstat(path)
		require.NoError(t, err)
		return st.Mode()
	}
	write := func(t *testing.T, dir string, perm fs.FileMode) string {
		t.Helper()
		path := filepath.Join(dir, "s.sql")
		require.NoError(t, os.WriteFile(path, []byte("old"), 0o600))
		require.NoError(t, os.Chmod(path, perm))
		return path
	}

	t.Run("keeps the mode, leaves nothing behind", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		path := write(t, dir, 0o640)
		require.NoError(t, replaceUserFile(path, []byte("new"), 0o644))
		assert.Equal(t, "new", readFile(t, path))
		assert.Equal(t, fs.FileMode(0o640), mode(path))
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Len(t, entries, 1)
	})
	t.Run("a link stays a link", func(t *testing.T) {
		t.Parallel()
		path := write(t, t.TempDir(), 0o600)
		link := filepath.Join(t.TempDir(), "link.sql")
		require.NoError(t, os.Symlink(path, link))
		require.NoError(t, replaceUserFile(link, []byte("new"), 0o644))
		assert.Equal(t, "new", readFile(t, path))
		assert.NotZero(t, mode(link)&fs.ModeSymlink)
	})
	t.Run("a protected file stays", func(t *testing.T) {
		t.Parallel()
		path := write(t, t.TempDir(), 0o400)
		require.ErrorIs(t, replaceUserFile(path, []byte("new"), 0o644), fs.ErrPermission)
		assert.Equal(t, "old", readFile(t, path))
	})
	t.Run("a directory that takes no new files", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		path := write(t, dir, 0o600)
		require.NoError(t, os.Chmod(dir, 0o500))                       //nolint:gosec // a directory needs x
		t.Cleanup(func() { require.NoError(t, os.Chmod(dir, 0o700)) }) //nolint:gosec // a directory needs x
		require.NoError(t, replaceUserFile(path, []byte("new"), 0o644))
		assert.Equal(t, "new", readFile(t, path))
	})
}

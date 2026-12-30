package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// contents reads the data of the program in base, without its copies.
func contents(t *testing.T, base string) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.Name() == "backups" {
				return filepath.SkipDir
			}
			return err
		}
		data, err := os.ReadFile(path) //nolint:gosec // a file of the test
		name, _ := filepath.Rel(base, path)
		out[filepath.ToSlash(name)] = string(data)
		return err
	}))
	return out
}

// plannedHome has a planned restore of a copy that differs in every kind of
// file: replaced, joined, new, and not in the copy.
func plannedHome(t *testing.T) (h home, id string) {
	t.Helper()
	h = openHome(t, t.TempDir())
	id = h.profile(t, "first")
	require.NoError(t, h.history.Add(id, HistoryEntry{Time: noon, SQL: "old"}))
	require.NoError(t, h.drafts.Save("aa", []Draft{{ID: "a"}}))
	dir := h.backups.DefaultDir()
	require.NoError(t, h.backups.Create(dir, noon))
	list, err := h.backups.List(dir)
	require.NoError(t, err)

	h.profile(t, "second")
	require.NoError(t, h.history.Add(id, HistoryEntry{Time: noon.Add(time.Hour), SQL: "new"}))
	require.NoError(t, h.history.Add("cc", HistoryEntry{Time: noon, SQL: "later"}))
	require.NoError(t, h.drafts.Save(id, []Draft{{ID: "later"}}))
	require.NoError(t, os.Remove(filepath.Join(h.base, "drafts", "aa.json")))
	require.NoError(t, h.settings.Save(Settings{Theme: "light"}))
	require.NoError(t, h.backups.PlanRestore(dir, list[0].Name))
	return h, id
}

func TestRestoreRemovesWhatTheCopyLacks(t *testing.T) {
	t.Parallel()
	h, id := plannedHome(t)
	done, err := ApplyRestore(h.base, noon.Add(2*time.Hour))
	require.NoError(t, err)
	assert.True(t, done)

	got := contents(t, h.base)
	assert.Contains(t, got, "drafts/aa.json")
	assert.NotContains(t, got, "drafts/"+id+".json")
	assert.NotContains(t, got, "settings.json")
	h = openHome(t, h.base)
	require.Len(t, h.profiles.List(), 1)
	assert.Equal(t, []string{"new", "old"}, find(t, h.history, id, HistoryQuery{}))
	assert.Equal(t, []string{"later"}, find(t, h.history, "cc", HistoryQuery{}), "a history stays")
	assert.NoDirExists(t, filepath.Join(h.base, swapDir))
}

func TestRestoreKeepsBackupDir(t *testing.T) {
	t.Parallel()
	h, _ := plannedHome(t)
	other := t.TempDir()
	require.NoError(t, h.settings.Save(Settings{Theme: "light", BackupDir: other}))
	_, err := ApplyRestore(h.base, noon)
	require.NoError(t, err)
	s, err := h.settings.Load()
	require.NoError(t, err)
	assert.Equal(t, other, s.BackupDir)
	assert.Empty(t, s.Theme)
}

// TestRestoreStopped stops a restore before each of its moves, by an error
// and by the end of the program.
func TestRestoreStopped(t *testing.T) {
	t.Parallel()
	errDisk := errors.New("disk")
	// stop runs a restore up to a move; reached is false when it has fewer.
	stop := func(base string, at int, how func() error) (reached bool, err error) {
		n := 0
		sw := swapper{base: base, rename: func(from, to string) error {
			if n++; n == at {
				reached = true
				return how()
			}
			return os.Rename(from, to)
		}}
		defer func() {
			if recover() != nil {
				err = errDisk
			}
		}()
		_, err = applyRestore(sw, noon)
		return reached, err
	}
	for name, how := range map[string]func() error{
		"error":  func() error { return errDisk },
		"killed": func() error { panic(errDisk) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for at := 1; ; at++ {
				h, _ := plannedHome(t)
				before := contents(t, h.base)
				delete(before, restoreFile)
				reached, err := stop(h.base, at, how)
				if !reached {
					require.NoError(t, err)
					assert.Greater(t, at, 5)
					return
				}
				require.ErrorIs(t, err, errDisk)
				if name == "killed" {
					assert.NotEqual(t, before, contents(t, h.base))
					assert.True(t, RestorePending(h.base))
					done, err := ApplyRestore(h.base, noon)
					require.ErrorIs(t, err, ErrRestoreInterrupted)
					assert.False(t, done)
				}
				assert.Equal(t, before, contents(t, h.base), "stopped at %d", at)
				done, err := ApplyRestore(h.base, noon)
				require.NoError(t, err)
				assert.False(t, done, "told and tried once")
			}
		})
	}
}

// A file cannot be written: nothing is touched.
func TestRestoreNoSpace(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(base, "a.json"), []byte("1"), 0o600))
	sw := swapper{base: base, rename: os.Rename}
	// "b" is a file and a folder at once.
	err := sw.swap(map[string][]byte{"a.json": []byte("2"), "b": []byte("x"), "b/c.json": []byte("3")})
	require.Error(t, err)
	assert.Equal(t, map[string]string{"a.json": "1"}, contents(t, base))
}

func TestLockData(t *testing.T) {
	t.Parallel()
	base := filepath.Join(t.TempDir(), "new")
	first, err := LockData(base, 0)
	require.NoError(t, err)
	_, err = LockData(base, 0)
	require.ErrorIs(t, err, ErrInUse)

	// The first copy closes while the second one waits.
	go func() {
		time.Sleep(2 * lockRetry)
		_ = first.Close()
	}()
	second, err := LockData(base, time.Minute)
	require.NoError(t, err)
	require.NoError(t, second.Close())
	require.NoError(t, (*Lock)(nil).Close())
}

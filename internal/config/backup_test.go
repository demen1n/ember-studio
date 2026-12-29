package config

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// home is a folder with all the stores of the program.
type home struct {
	base     string
	profiles *Store
	settings *SettingsFile
	history  *History
	drafts   *Drafts
	backups  *Backups
}

func openHome(t *testing.T, base string) home {
	t.Helper()
	p, err := Open(filepath.Join(base, "connections.json"))
	require.NoError(t, err)
	h := home{
		base: base, profiles: p,
		settings: NewSettingsFile(filepath.Join(base, "settings.json")),
		history:  NewHistory(filepath.Join(base, "history"), 100),
		drafts:   NewDrafts(filepath.Join(base, "drafts")),
	}
	h.backups = NewBackups(base, p, h.settings, h.history, h.drafts, NewVersions(filepath.Join(base, "versions")))
	return h
}

func (h home) profile(t *testing.T, name string) string {
	t.Helper()
	p, err := h.profiles.Save(Profile{Name: name, Host: "localhost", Database: "demo", User: "APP"})
	require.NoError(t, err)
	return p.ID
}

var noon = time.Date(2026, 12, 29, 12, 0, 0, 0, time.Local)

func TestBackupRestore(t *testing.T) {
	t.Parallel()
	h := openHome(t, t.TempDir())
	dir := h.backups.DefaultDir()

	made, err := h.backups.Daily(dir, noon)
	require.NoError(t, err)
	assert.False(t, made, "nothing to copy yet")

	id := h.profile(t, "first")
	draft := []Draft{{ID: "d", Title: "SQL", Tabs: []DraftTab{{Text: "before"}}}}
	require.NoError(t, h.drafts.Save(id, draft))
	require.NoError(t, h.history.Add(id, HistoryEntry{Time: noon, SQL: "old"}))
	require.NoError(t, h.settings.Save(Settings{Theme: "dark"}))
	require.NoError(t, os.WriteFile(filepath.Join(h.base, "drafts", "0a.json.broken"), []byte("x"), 0o600))

	made, err = h.backups.Daily(dir, noon)
	require.NoError(t, err)
	assert.True(t, made)
	made, err = h.backups.Daily(dir, noon.Add(time.Hour))
	require.NoError(t, err)
	assert.False(t, made, "one a day")

	// After the copy everything changes.
	h.profile(t, "second")
	other := t.TempDir()
	require.NoError(t, h.settings.Save(Settings{Theme: "light", BackupDir: other}))
	require.NoError(t, h.drafts.Save(id, []Draft{}))
	require.NoError(t, h.history.Clear(id))
	require.NoError(t, h.history.Add(id, HistoryEntry{Time: noon.Add(time.Hour), SQL: "new"}))

	list, err := h.backups.List(dir)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Positive(t, list[0].Size)
	require.NoError(t, h.backups.PlanRestore(dir, list[0].Name))
	assert.Len(t, h.profiles.List(), 2, "nothing changes while the program runs")

	done, err := ApplyRestore(h.base, noon.Add(2*time.Hour))
	require.NoError(t, err)
	assert.True(t, done)
	h = openHome(t, h.base)
	require.Len(t, h.profiles.List(), 1)
	assert.Equal(t, "first", h.profiles.List()[0].Name)
	assert.Equal(t, []string{"new", "old"}, find(t, h.history, id, HistoryQuery{}), "the histories are joined")
	drafts, err := h.drafts.Load(id)
	require.NoError(t, err)
	assert.Equal(t, draft, drafts)
	s, err := h.settings.Load()
	require.NoError(t, err)
	assert.Equal(t, "dark", s.Theme)
	assert.Equal(t, other, s.BackupDir, "the folder stays")

	list, err = h.backups.List(other)
	require.NoError(t, err)
	assert.Len(t, list, 1, "what there was before the restore is copied")
	done, err = ApplyRestore(h.base, noon)
	require.NoError(t, err)
	assert.False(t, done, "only once")
}

func TestBadBackup(t *testing.T) {
	t.Parallel()
	zipped := func(name, text string) []byte {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		if name != "" {
			w, err := z.Create(name)
			require.NoError(t, err)
			_, err = w.Write([]byte(text))
			require.NoError(t, err)
		}
		require.NoError(t, z.Close())
		return buf.Bytes()
	}
	for name, data := range map[string][]byte{
		"not a zip":   []byte("hello"),
		"empty":       zipped("", ""),
		"a way out":   zipped("../evil.json", "{}"),
		"other files": zipped("history/x.exe", "{}"),
		"broken json": zipped("connections.json", "{"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := openHome(t, t.TempDir())
			dir := t.TempDir()
			file := "ember-studio-20261229-120000.zip"
			require.NoError(t, os.WriteFile(filepath.Join(dir, file), data, 0o600))
			require.ErrorIs(t, h.backups.PlanRestore(dir, file), ErrBadBackup)
			assert.NoFileExists(t, filepath.Join(h.base, restoreFile))
		})
	}
	h := openHome(t, t.TempDir())
	require.ErrorIs(t, h.backups.PlanRestore(t.TempDir(), "../connections.json"), ErrBadBackup)
}

func TestOutdated(t *testing.T) {
	t.Parallel()
	list := make([]Backup, 0, 800)
	for i := range cap(list) { // two copies a day for more than a year
		list = append(list, Backup{Time: noon.Add(-time.Duration(i) * 12 * time.Hour)})
	}
	gone := map[time.Time]bool{}
	for _, b := range outdated(list, noon) {
		gone[b.Time] = true
	}
	days, months := map[string]bool{}, map[string]bool{}
	left := 0
	for _, b := range list {
		if !gone[b.Time] {
			left++
			days[day(b.Time)] = true
			months[b.Time.Format("200601")] = true
		}
	}
	assert.False(t, gone[list[0].Time])
	assert.False(t, gone[list[1].Time], "all of today")
	assert.Len(t, months, backupMonths)
	assert.Len(t, days, backupDays+backupMonths-1, "the newest day is of the newest month too")
	assert.Equal(t, len(days)+1, left, "one a day before today")
}

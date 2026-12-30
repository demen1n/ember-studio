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

// eventUI remembers the errors of the daily copy.
type eventUI struct {
	noUI
	failures []string
}

func (u *eventUI) Emit(event string, data ...any) {
	if event == EventBackupFailed {
		u.failures = append(u.failures, data[0].(string))
	}
}

func TestDailyBackup(t *testing.T) {
	t.Parallel()
	app := newTestApp(t)
	ui := &eventUI{}
	app.ui = ui
	now := time.Now()

	// A file stands where the folder should be.
	dir := filepath.Join(t.TempDir(), "copies")
	require.NoError(t, os.WriteFile(dir, nil, 0o600))
	require.NoError(t, app.SaveSettings(config.Settings{BackupDir: dir}))
	failed := app.dailyBackup(now, false)
	assert.True(t, failed)
	assert.True(t, app.dailyBackup(now, failed))
	require.Len(t, ui.failures, 1, "told once")
	assert.NotEmpty(t, ui.failures[0])
	assert.NotContains(t, app.logs.String(), dir, "no user paths in the log")

	require.NoError(t, os.Remove(dir))
	assert.False(t, app.dailyBackup(now, true))
	require.Len(t, ui.failures, 2)
	assert.Empty(t, ui.failures[1], "it works again")
	list, err := app.Backups()
	require.NoError(t, err)
	assert.Equal(t, dir, list.Dir)
	require.Len(t, list.Items, 1)
	require.NoError(t, app.RestoreBackup(list.Items[0].Name))

	require.NoError(t, app.SaveSettings(config.Settings{BackupDir: dir, BackupsOff: true}))
	app.dailyBackup(now.AddDate(0, 0, 1), false)
	list, err = app.Backups()
	require.NoError(t, err)
	assert.Len(t, list.Items, 1, "switched off")
}

func TestRestoreNews(t *testing.T) {
	t.Parallel()
	app := newTestApp(t)
	assert.Equal(t, RestoreNews{}, app.RestoreNews())
	app.restored = Restored{Err: errors.New("broken")}
	assert.Equal(t, RestoreNews{Error: "broken"}, app.RestoreNews())
	assert.Equal(t, RestoreNews{}, app.RestoreNews(), "told once")
	app.restored = Restored{Err: config.ErrRestoreInterrupted}
	assert.Contains(t, app.RestoreNews().Error, "возвращены прежние данные")
}

func TestHistoryOfAll(t *testing.T) {
	t.Parallel()
	app := newTestApp(t)
	p, err := app.SaveProfile(ProfileInput{Profile: Profile{Name: "dev", Host: "localhost", Database: "x", User: "U"}})
	require.NoError(t, err)
	at := func(day int) time.Time { return time.Date(2025, 12, day, 23, 30, 0, 0, time.Local) }
	require.NoError(t, app.history.Add(p.ID, config.HistoryEntry{Time: at(1), SQL: "select 1"}))
	require.NoError(t, app.history.Add("ff", config.HistoryEntry{Time: at(2), SQL: "select 2"}))

	got, err := app.History(p.ID, HistoryFilter{}, 10)
	require.NoError(t, err)
	assert.Equal(t, 1, got.Total)

	got, err = app.History(p.ID, HistoryFilter{All: true, Text: "SELECT"}, 10)
	require.NoError(t, err)
	require.Len(t, got.Items, 2)
	assert.Empty(t, got.Items[0].Profile, "of a deleted connection")
	assert.Equal(t, "dev", got.Items[1].Profile)

	got, err = app.History(p.ID, HistoryFilter{All: true, From: "2025-12-01", To: "2025-12-01"}, 10)
	require.NoError(t, err)
	require.Len(t, got.Items, 1, "the last day is included")
	assert.Equal(t, "select 1", got.Items[0].Entry.SQL)
	_, err = app.History(p.ID, HistoryFilter{From: "yesterday"}, 10)
	require.Error(t, err)
}

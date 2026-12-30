package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/demen1n/ember-studio/internal/config"
)

// The daily copy is made soon after the start; later hours are for a program
// that is not closed for days, and for a folder that was away.
const (
	firstBackupAfter = 10 * time.Second
	backupCheckEvery = time.Hour
)

// Restored tells what became of a restore planned in the previous run.
type Restored struct {
	Done bool
	Err  error
}

// BackupList is the folder of the copies and what is in it.
type BackupList struct {
	Dir   string          `json:"dir"`
	Items []config.Backup `json:"items"` // the newest first
}

func (a *App) backupDir() string {
	return cmp.Or(a.Settings().BackupDir, a.backups.DefaultDir())
}

// Backups lists the copies of the local data.
func (a *App) Backups() (BackupList, error) {
	dir := a.backupDir()
	items, err := a.backups.List(dir)
	return BackupList{Dir: dir, Items: items}, err
}

// MakeBackup copies the local data now.
func (a *App) MakeBackup() (err error) {
	sp := a.ops.Start("backup.make")
	defer func() { sp.End(err, fileErrAttrs) }()
	err = a.backups.Create(a.backupDir(), time.Now())
	if errors.Is(err, config.ErrNothingToCopy) {
		return errors.New("копировать пока нечего")
	}
	return err
}

// PickBackupDir asks for a folder for the copies, "" if the user cancelled.
func (a *App) PickBackupDir() (string, error) {
	return a.ui.PickDir("Папка для резервных копий")
}

// OpenBackupDir shows the folder of the copies in the file manager.
func (a *App) OpenBackupDir() error {
	return a.ui.OpenDir(a.backupDir())
}

// RestoreBackup makes the next start of the program restore a copy: the
// stores and the window have the present data in memory. The frontend closes
// the program after it.
func (a *App) RestoreBackup(name string) (err error) {
	sp := a.ops.Start("backup.restore")
	defer func() { sp.End(err, fileErrAttrs) }()
	err = a.backups.PlanRestore(a.backupDir(), name)
	if errors.Is(err, config.ErrBadBackup) {
		return fmt.Errorf("файл повреждён или это не копия Ember Studio: %w", err)
	}
	return err
}

// RestoreNews is what the user learns after a planned restore.
type RestoreNews struct {
	Done  bool   `json:"done"`
	Error string `json:"error"`
}

// RestoreNews tells once what became of a planned restore.
func (a *App) RestoreNews() RestoreNews {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := a.restored
	a.restored = Restored{}
	out := RestoreNews{Done: r.Done}
	if r.Err != nil {
		out.Error = r.Err.Error()
	}
	if errors.Is(r.Err, config.ErrRestoreInterrupted) {
		out.Error = "программа была остановлена посередине, возвращены прежние данные"
	}
	return out
}

// keepBackups makes a copy a day while the program runs.
func (a *App) keepBackups(ctx context.Context) {
	defer a.logPanic("backups")
	t := time.NewTimer(firstBackupAfter)
	defer t.Stop()
	failed := false
	for {
		select {
		case <-t.C:
			failed = a.dailyBackup(time.Now(), failed)
			t.Reset(backupCheckEvery)
		case <-ctx.Done():
			return
		}
	}
}

// dailyBackup makes the copy of the day if it is not there. failed tells
// whether the last try failed: the user hears of a failure once.
func (a *App) dailyBackup(now time.Time, failed bool) bool {
	if a.Settings().BackupsOff {
		return false
	}
	made, err := a.backups.Daily(a.backupDir(), now)
	if err != nil {
		a.log.Warn("daily backup", fileErrAttrs(err)...)
		if !failed {
			a.ui.Emit(EventBackupFailed, err.Error())
		}
		return true
	}
	if made {
		a.log.Info("daily backup")
	}
	if failed {
		a.ui.Emit(EventBackupFailed, "")
	}
	return false
}

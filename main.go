// Command ember-studio is a desktop IDE for Firebird developers.
package main

import (
	"embed"
	"errors"
	stdlog "log"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"github.com/demen1n/ember-studio/internal/api"
	"github.com/demen1n/ember-studio/internal/config"
	"github.com/demen1n/ember-studio/internal/diag"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := run(); err != nil {
		slog.Error("ember-studio", "err", err)
		showFailure(err.Error())
		os.Exit(1)
	}
}

func run() error {
	migrated, migrateErr := config.MigrateLegacyDir()
	path, err := config.DefaultPath()
	if err != nil {
		return err
	}
	logDir := filepath.Join(filepath.Dir(path), "logs")
	log, logFile, err := diag.Open(logDir)
	if err != nil {
		return err
	}
	defer func() { _ = logFile.Close() }()
	log.Info("start", "version", api.BuildVersion(), "os", runtime.GOOS, "arch", runtime.GOARCH,
		"go", runtime.Version())
	if migrated || migrateErr != nil {
		log.Info("legacy config dir", "moved", migrated, "failed", migrateErr != nil) // the error holds user paths
	}
	stdlog.SetFlags(0)
	stdlog.SetOutput(&fatalLog{log: log, fail: failWindow(logDir)})
	crashed, err := diag.CatchCrashes(logDir, log)
	if err != nil {
		log.Warn("crash file", "failed", true) // the error holds user paths
	}
	dir := filepath.Dir(path)
	lock, restored := restoreData(dir, log)
	defer func() { _ = lock.Close() }()
	profiles, profilesErr := config.Open(path)

	st := api.Stores{
		Profiles:  profiles,
		Unread:    profilesErr,
		Passwords: config.Keyring{},
		History:   config.NewHistory(filepath.Join(dir, "history"), config.DefaultHistoryFold),
		Versions:  config.NewVersions(filepath.Join(dir, "versions")),
		Drafts:    config.NewDrafts(filepath.Join(dir, "drafts")),
		Settings:  config.NewSettingsFile(filepath.Join(dir, "settings.json")),
		LogDir:    logDir,
		Crashed:   crashed,
		Restored:  restored,
	}
	st.Backups = config.NewBackups(dir, st.Profiles, st.Settings, st.History, st.Drafts, st.Versions)
	app := api.New(st, log)

	allowForeground()
	if err := wails.Run(&options.App{
		Title:     "Ember Studio",
		Width:     1280,
		Height:    800,
		MinWidth:  800,
		MinHeight: 500,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 30, G: 30, B: 30, A: 1},
		// Copy and paste of the input fields; elsewhere the runtime hides it.
		EnableDefaultContextMenu: true,
		SingleInstanceLock:       api.SingleInstance(app),
		OnStartup:                app.Startup,
		OnBeforeClose:            app.BeforeClose,
		OnShutdown:               app.Shutdown,
		Bind:                     []any{app},
		Logger:                   api.NewWailsLogger(app),
		Windows: &windows.Options{
			Messages:             webviewMessages(),
			IsZoomControlEnabled: true, // as without these options
		},
	}); err != nil {
		log.Error("run", "failed", true) // the error may hold user paths
		return err
	}
	return nil
}

// closingFor is how long another copy of the program may take to close: the
// user restores a copy, the program closes, and they start it again.
const closingFor = 5 * time.Second

// restoreData does a planned restore. The lock is held while the program
// runs: a second launch leaves the plan alone and goes on to Wails, which
// shows the window of the first one.
func restoreData(dir string, log *slog.Logger) (*config.Lock, api.Restored) {
	var wait time.Duration
	if config.RestorePending(dir) {
		wait = closingFor
	}
	lock, err := config.LockData(dir, wait)
	if errors.Is(err, config.ErrInUse) {
		log.Info("data in use", "waited", wait)
		return nil, api.Restored{}
	}
	if err != nil {
		log.Warn("lock data", "failed", true) // some network folders have no locks; the error holds user paths
	}
	done, err := config.ApplyRestore(dir, time.Now())
	if done || err != nil {
		log.Info("restore from a copy", "done", done, "failed", err != nil) // the error holds user paths
	}
	return lock, api.Restored{Done: done, Err: err}
}

// Package api is the only package that knows about Wails. It exposes the core
// to the frontend as bound methods and pushes progress as Wails events.
package api

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/demen1n/ember-studio/internal/config"
	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/update"
)

// PasswordStore keeps profile passwords outside the profiles file.
type PasswordStore interface {
	Password(profileID string) (string, error)
	SetPassword(profileID, password string) error
	DeletePassword(profileID string) error
}

// Stores are the local files the App works with.
type Stores struct {
	Profiles  *config.Store
	Unread    error // why Profiles is empty though its file is there
	Passwords PasswordStore
	History   *config.History
	Versions  *config.Versions
	Drafts    *config.Drafts
	Settings  *config.SettingsFile
	Backups   *config.Backups
	LogDir    string    // where the log files are, for "open logs"
	Crashed   time.Time // when the previous run crashed; zero if it did not
	Restored  Restored  // what became of a planned restore
}

// App holds the state shared by all bound methods.
type App struct {
	ctx       context.Context
	profiles  *config.Store
	unread    error // told to the frontend once
	passwords PasswordStore
	history   *config.History
	versions  *config.Versions
	drafts    *config.Drafts
	settings  *config.SettingsFile
	backups   *config.Backups
	log       *slog.Logger
	ops       *diag.Ops
	logDir    string
	crashed   time.Time // told to the frontend once
	restored  Restored  // this too
	updateURL string
	ui        UI

	mu      sync.Mutex
	seq     uint64 // last connection number
	conns   map[string]*session
	running map[string]context.CancelFunc // running metadata searches and comparisons by ID
	pastes  string                        // directory of pasted import data, "" until a paste

	closeAsked time.Time // when BeforeClose asked the frontend; zero once it answered
	quitting   bool      // the user agreed to close

	beat, retry, endIdle time.Duration // see keepAlive
}

// New returns an App ready to be bound to Wails. Until Startup, events go
// nowhere and file dialogs are cancelled.
func New(st Stores, log *slog.Logger) *App {
	return &App{
		ctx:       context.Background(),
		profiles:  st.Profiles,
		unread:    st.Unread,
		passwords: st.Passwords,
		history:   st.History,
		versions:  st.Versions,
		drafts:    st.Drafts,
		settings:  st.Settings,
		backups:   st.Backups,
		log:       log,
		ops:       diag.NewOps(log, nil),
		logDir:    st.LogDir,
		crashed:   st.Crashed,
		restored:  st.Restored,
		updateURL: update.LatestURL,
		ui:        noUI{},
		conns:     make(map[string]*session),
		running:   make(map[string]context.CancelFunc),
		beat:      beatEvery,
		retry:     retryEvery,
		endIdle:   endIdleAfter,
	}
}

// Startup is called by Wails once the window is created. The context is the
// Wails runtime context, required by event and dialog calls.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.mu.Lock() // a second launch may ask for the window right now
	a.ui = wailsUI{ctx: ctx}
	a.mu.Unlock()
	go a.summarize(ctx)
	go a.keepBackups(ctx)
}

// summaryEvery is how often the operation statistics go to the log, so
// that they survive a killed process.
const summaryEvery = 15 * time.Minute

func (a *App) summarize(ctx context.Context) {
	t := time.NewTicker(summaryEvery)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			a.logSummary()
		case <-ctx.Done():
			return
		}
	}
}

// logSummary keeps a panic away from the loop: the next summary still comes.
func (a *App) logSummary() {
	defer a.logPanic("summary")
	a.ops.LogSummary()
}

// Shutdown is called by Wails when the window closes.
func (a *App) Shutdown(context.Context) {
	a.closeAll()
	a.removePastes()
	a.ops.LogSummary()
	a.log.Info("stop")
}

// Version returns the module version of the running build, "dev" for local builds.
func (a *App) Version() string {
	return BuildVersion()
}

// version is set by release builds:
// -ldflags "-X github.com/demen1n/ember-studio/internal/api.version=v1.2.3".
var version string

// BuildVersion returns the release version, else the module version of the
// running build, "dev" for local builds.
func BuildVersion() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}

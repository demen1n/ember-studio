// Package api is the only package that knows about Wails. It exposes the core
// to the frontend as bound methods and pushes progress as Wails events.
package api

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"

	"github.com/demen1n/fbstudio/internal/config"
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
	Passwords PasswordStore
	History   *config.History
	Drafts    *config.Drafts
}

// App holds the state shared by all bound methods.
type App struct {
	ctx       context.Context
	profiles  *config.Store
	passwords PasswordStore
	history   *config.History
	drafts    *config.Drafts
	log       *slog.Logger
	ui        UI

	mu    sync.Mutex
	seq   uint64 // last connection number
	conns map[string]*session
}

// New returns an App ready to be bound to Wails. Until Startup, events go
// nowhere and file dialogs are cancelled.
func New(st Stores, log *slog.Logger) *App {
	return &App{
		ctx:       context.Background(),
		profiles:  st.Profiles,
		passwords: st.Passwords,
		history:   st.History,
		drafts:    st.Drafts,
		log:       log,
		ui:        noUI{},
		conns:     make(map[string]*session),
	}
}

// Startup is called by Wails once the window is created. The context is the
// Wails runtime context, required by event and dialog calls.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.ui = wailsUI{ctx: ctx}
}

// Shutdown is called by Wails when the window closes.
func (a *App) Shutdown(context.Context) {
	a.closeAll()
}

// Version returns the module version of the running build, "dev" for local builds.
func (a *App) Version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}

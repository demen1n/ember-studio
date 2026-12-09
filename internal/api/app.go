// Package api is the only package that knows about Wails. It exposes the core
// to the frontend as bound methods and pushes progress as Wails events.
package api

import (
	"context"
	"runtime/debug"
)

// App holds the state shared by all bound methods.
type App struct {
	ctx context.Context
}

// New returns an App ready to be bound to Wails.
func New() *App {
	return &App{}
}

// Startup is called by Wails once the window is created. The context is the
// Wails runtime context, required by event and dialog calls.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// Version returns the module version of the running build, "dev" for local builds.
func (a *App) Version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}

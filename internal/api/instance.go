package api

import "github.com/wailsapp/wails/v2/pkg/options"

// instanceID names the lock of the running copy. Changing it lets an old and
// a new version run together and overwrite each other's files.
const instanceID = "ember-studio"

// SingleInstance makes a second launch show the window of the running copy
// and exit: profiles, drafts and settings are read once and written whole, so
// two copies would lose each other's changes. It is a function, not a method:
// methods of App are bound to the frontend.
func SingleInstance(a *App) *options.SingleInstanceLock {
	return &options.SingleInstanceLock{
		UniqueId: instanceID,
		// The arguments and the directory of the second copy stay out of the log.
		OnSecondInstanceLaunch: func(options.SecondInstanceData) { a.secondLaunch() },
	}
}

func (a *App) secondLaunch() {
	defer a.logPanic("second launch")
	a.log.Info("second launch")
	// It may come before Startup: then the window is about to show anyway.
	a.mu.Lock()
	ui := a.ui
	a.mu.Unlock()
	ui.Raise()
}

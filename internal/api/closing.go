package api

import (
	"context"
	"time"
)

// closeAnswerIn is how long the frontend may take to answer EventClosing.
// After that it is taken for dead and the next attempt closes the window.
const closeAnswerIn = 3 * time.Second

// BeforeClose is called by Wails when the user closes the window, and tells
// whether to keep it open. Only the frontend knows about edits not saved: it
// is asked by EventClosing and answers with Quit or HoldClose. Wails calls
// this on the window thread on Windows, so it never waits.
func (a *App) BeforeClose(context.Context) (prevent bool) {
	a.mu.Lock()
	asked := a.closeAsked
	dead := !asked.IsZero() && time.Since(asked) > closeAnswerIn
	// Before the first connection there are no tabs, so nothing to lose. Those
	// of a closed connection may still wait to be saved.
	if a.quitting || dead || a.seq == 0 {
		a.mu.Unlock()
		if dead {
			a.log.Warn("window closed without an answer of the frontend")
		}
		return false
	}
	if asked.IsZero() {
		a.closeAsked = time.Now()
	}
	a.mu.Unlock()

	a.ui.Emit(EventClosing)
	return true
}

// HoldClose tells that the frontend got EventClosing and asks the user.
func (a *App) HoldClose() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closeAsked = time.Time{}
}

// Quit closes the program without asking again.
func (a *App) Quit() {
	a.mu.Lock()
	a.quitting = true
	a.mu.Unlock()
	a.ui.Quit()
}

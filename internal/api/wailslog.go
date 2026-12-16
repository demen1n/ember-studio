package api

import (
	"encoding/json"
	"os"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/logger"

	"github.com/demen1n/ember-studio/internal/diag"
)

// WailsLogger sends errors of Wails to the application log; lower levels go
// to the console as before.
//
// It is also the only place that sees a panic of a bound method. Wails
// recovers it, logs "process message error: C{call} -> text" and sends no
// answer, so the frontend would wait forever: WailsLogger logs the stack and
// rejects the call.
type WailsLogger struct {
	logger.Logger
	app *App

	mu     sync.Mutex
	failed []string // messages whose error Wails is about to log again
}

// maxFailed bounds WailsLogger.failed, should Wails not repeat an error.
const maxFailed = 16

// NewWailsLogger returns a logger for the Wails options.
func NewWailsLogger(a *App) *WailsLogger {
	return &WailsLogger{Logger: logger.NewDefaultLogger(), app: a}
}

// failedCallRe finds the call in a message of the Wails dispatcher.
var failedCallRe = regexp.MustCompile(`process message error: C\{`)

// failedCall is the part of a Wails call that may be logged: the arguments
// may hold passwords and data.
type failedCall struct {
	Name       string `json:"name"`
	CallbackID string `json:"callbackID"`
}

// repeated reports whether message is the bare error text of a message that
// failed before: the window logs it after the dispatcher did. It may be the
// text of a panic, with data in it.
func (l *WailsLogger) repeated(message string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	i := slices.IndexFunc(l.failed, func(f string) bool { return strings.HasSuffix(f, " -> "+message) })
	if i < 0 {
		return false
	}
	l.failed = slices.Delete(l.failed, i, i+1)
	return true
}

func (l *WailsLogger) remember(message string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.failed) == maxFailed {
		l.failed = slices.Delete(l.failed, 0, 1)
	}
	l.failed = append(l.failed, message)
}

// Error implements logger.Logger.
func (l *WailsLogger) Error(message string) {
	if l.repeated(message) {
		return
	}
	if strings.Contains(message, "process message error: ") {
		l.remember(message)
	}
	loc := failedCallRe.FindStringIndex(message)
	if loc == nil {
		if strings.Contains(message, "process message error: ") {
			message = "process message error" // the rest is what the frontend sent
		}
		l.app.log.Error("wails", "err", scrub(message))
		return
	}
	var call failedCall
	// The panic text follows the call: decode the first value only.
	if err := json.NewDecoder(strings.NewReader(message[loc[1]-1:])).Decode(&call); err != nil {
		l.app.log.Error("wails call failed", "call", "unknown")
		return
	}
	// Wails logs from the deferred function that recovered: the frames that
	// panicked are still on the stack.
	stack := string(debug.Stack())
	if !strings.Contains(stack, "\npanic(") {
		l.app.log.Error("wails call failed", "call", call.Name) // Wails has answered
		return
	}
	l.app.log.Error("panic", "where", call.Name, "stack", stack)
	l.app.ui.RejectCall(call.CallbackID, (&diag.PanicError{Kind: call.Name}).Error())
}

// Fatal implements logger.Logger: Wails cannot go on.
func (l *WailsLogger) Fatal(message string) {
	l.app.log.Error("wails fatal", "err", scrub(message))
	os.Exit(1)
}

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// UI is what the core asks of the window: events, file dialogs and the
// clipboard.
type UI interface {
	Emit(event string, data ...any)
	// SaveFile asks for a file to write; "" when the user cancels.
	SaveFile(title, name, pattern string) (string, error)
	// OpenFile asks for a file to read; "" when the user cancels.
	OpenFile(title, pattern string) (string, error)
	// PickDir asks for a folder; "" when the user cancels.
	PickDir(title string) (string, error)
	// OpenDir shows a directory in the file manager.
	OpenDir(path string) error
	// OpenURL shows a page in the browser of the user.
	OpenURL(url string)
	// ClipboardText returns the text in the clipboard.
	ClipboardText() (string, error)
	// RejectCall fails a call of the frontend that Wails left unanswered.
	RejectCall(callbackID, message string)
	// Raise restores the window and brings it to the front.
	Raise()
	// Quit closes the program.
	Quit()
}

// Events sent to the frontend.
const (
	// EventMetaChanged carries the connection ID whose metadata was reloaded.
	EventMetaChanged = "meta:changed"
	// EventConnState carries a ConnState when a connection is lost or back.
	EventConnState = "conn:state"
	// EventTxLost carries a TxLost.
	EventTxLost = "tx:lost"
	// EventTxChanged carries a TxChanged.
	EventTxChanged = "tx:changed"
	// EventTxIdle carries a TxIdle.
	EventTxIdle = "tx:idle"
	// EventCompileProgress carries a CompileProgress.
	EventCompileProgress = "compile:progress"
	// EventBackupFailed carries the error of the daily copy, "" once a copy
	// is made again.
	EventBackupFailed = "backup:failed"
	// EventClosing asks the frontend whether the window may close.
	EventClosing = "app:closing"
)

type wailsUI struct{ ctx context.Context }

func (u wailsUI) Emit(event string, data ...any) {
	runtime.EventsEmit(u.ctx, event, data...)
}

func (u wailsUI) OpenURL(url string) { runtime.BrowserOpenURL(u.ctx, url) }

func (u wailsUI) Quit() { runtime.Quit(u.ctx) }

func (u wailsUI) Raise() {
	// Only when minimised: on Windows it would also shrink a maximised window.
	if runtime.WindowIsMinimised(u.ctx) {
		runtime.WindowUnminimise(u.ctx)
	}
	runtime.WindowShow(u.ctx)
}

func (u wailsUI) SaveFile(title, name, pattern string) (string, error) {
	path, err := runtime.SaveFileDialog(u.ctx, runtime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: name,
		Filters:         []runtime.FileFilter{{DisplayName: pattern, Pattern: pattern}},
	})
	if err != nil {
		return "", fmt.Errorf("save dialog: %w", err)
	}
	return path, nil
}

func (u wailsUI) OpenFile(title, pattern string) (string, error) {
	path, err := runtime.OpenFileDialog(u.ctx, runtime.OpenDialogOptions{
		Title:   title,
		Filters: []runtime.FileFilter{{DisplayName: pattern, Pattern: pattern}},
	})
	if err != nil {
		return "", fmt.Errorf("open dialog: %w", err)
	}
	return path, nil
}

func (u wailsUI) PickDir(title string) (string, error) {
	path, err := runtime.OpenDirectoryDialog(u.ctx, runtime.OpenDialogOptions{Title: title, CanCreateDirectories: true})
	if err != nil {
		return "", fmt.Errorf("folder dialog: %w", err)
	}
	return path, nil
}

func (u wailsUI) ClipboardText() (string, error) {
	text, err := runtime.ClipboardGetText(u.ctx)
	if err != nil {
		return "", fmt.Errorf("read clipboard: %w", err)
	}
	return text, nil
}

// RejectCall answers the way the Callback method of the Wails frontend does;
// that method is not exported.
func (u wailsUI) RejectCall(callbackID, message string) {
	answer, err := json.Marshal(map[string]string{"callbackid": callbackID, "error": message})
	if err != nil {
		return // strings always marshal
	}
	arg, err := json.Marshal(string(answer))
	if err != nil {
		return
	}
	runtime.WindowExecJS(u.ctx, "window.wails.Callback("+string(arg)+");")
}

func (wailsUI) OpenDir(path string) error {
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path) //nolint:gosec // the log directory or that of the copies
	case "darwin":
		cmd = exec.Command("open", path) //nolint:gosec // the log directory or that of the copies
	default:
		cmd = exec.Command("xdg-open", path) //nolint:gosec // the log directory or that of the copies
	}
	// explorer exits with 1 even when it opened the folder: start, do not wait.
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// noUI is used before Startup and in tests.
type noUI struct{}

func (noUI) Emit(string, ...any) {}

func (noUI) Quit() {}

func (noUI) Raise() {}

func (noUI) OpenURL(string) {}

func (noUI) RejectCall(string, string) {}

func (noUI) OpenDir(string) error { return nil }

func (noUI) SaveFile(string, string, string) (string, error) { return "", nil }

func (noUI) OpenFile(string, string) (string, error) { return "", nil }

func (noUI) PickDir(string) (string, error) { return "", nil }

func (noUI) ClipboardText() (string, error) { return "", nil }

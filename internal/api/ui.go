package api

import (
	"context"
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
	// OpenDir shows a directory in the file manager.
	OpenDir(path string) error
	// ClipboardText returns the text in the clipboard.
	ClipboardText() (string, error)
}

// Events sent to the frontend.
const (
	// EventMetaChanged carries the connection ID whose metadata was reloaded.
	EventMetaChanged = "meta:changed"
)

type wailsUI struct{ ctx context.Context }

func (u wailsUI) Emit(event string, data ...any) {
	runtime.EventsEmit(u.ctx, event, data...)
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

func (u wailsUI) ClipboardText() (string, error) {
	text, err := runtime.ClipboardGetText(u.ctx)
	if err != nil {
		return "", fmt.Errorf("read clipboard: %w", err)
	}
	return text, nil
}

func (wailsUI) OpenDir(path string) error {
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path) //nolint:gosec // our own log directory
	case "darwin":
		cmd = exec.Command("open", path) //nolint:gosec // our own log directory
	default:
		cmd = exec.Command("xdg-open", path) //nolint:gosec // our own log directory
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

func (noUI) OpenDir(string) error { return nil }

func (noUI) SaveFile(string, string, string) (string, error) { return "", nil }

func (noUI) OpenFile(string, string) (string, error) { return "", nil }

func (noUI) ClipboardText() (string, error) { return "", nil }

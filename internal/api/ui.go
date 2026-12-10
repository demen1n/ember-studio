package api

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// UI is what the core asks of the window: events and file dialogs.
type UI interface {
	Emit(event string, data ...any)
	// SaveFile asks for a file to write; "" when the user cancels.
	SaveFile(title, name, pattern string) (string, error)
	// OpenFile asks for a file to read; "" when the user cancels.
	OpenFile(title, pattern string) (string, error)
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

// noUI is used before Startup and in tests.
type noUI struct{}

func (noUI) Emit(string, ...any) {}

func (noUI) SaveFile(string, string, string) (string, error) { return "", nil }

func (noUI) OpenFile(string, string) (string, error) { return "", nil }

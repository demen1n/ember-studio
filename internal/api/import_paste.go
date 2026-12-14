package api

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/demen1n/ember-studio/internal/importer"
)

// ErrEmptyClipboard is returned when there is no text to load.
var ErrEmptyClipboard = errors.New("the clipboard has no text")

// pasteLabel names a pasted source in the wizard.
const pasteLabel = "буфер обмена"

// PasteImport takes the text in the clipboard, a range copied from Excel
// or LibreOffice (tab-separated, cells with line breaks in quotes), as the
// source of a load. The text is kept in a temporary file until the app
// exits, so the wizard reads it as any other file.
func (a *App) PasteImport() (importer.FileOptions, error) {
	text, err := a.ui.ClipboardText()
	if err != nil {
		return importer.FileOptions{}, err
	}
	if strings.TrimSpace(text) == "" {
		return importer.FileOptions{}, ErrEmptyClipboard
	}
	path, err := a.savePaste(text)
	if err != nil {
		return importer.FileOptions{}, err
	}
	return importer.FileOptions{
		Path: path, Label: pasteLabel, Format: importer.FormatCSV, Encoding: importer.EncodingUTF8,
		Delimiter: `\t`, Quote: true, Header: true, HeaderRow: 1,
	}, nil
}

func (a *App) savePaste(text string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pastes == "" {
		dir, err := os.MkdirTemp("", "ember-studio-paste-")
		if err != nil {
			return "", fmt.Errorf("keep the paste: %w", err)
		}
		a.pastes = dir
	}
	f, err := os.CreateTemp(a.pastes, "paste-*.tsv")
	if err != nil {
		return "", fmt.Errorf("keep the paste: %w", err)
	}
	_, err = f.WriteString(text)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("keep the paste: %w", err)
	}
	return f.Name(), nil
}

// removePastes deletes the pasted data at exit.
func (a *App) removePastes() {
	a.mu.Lock()
	dir := a.pastes
	a.pastes = ""
	a.mu.Unlock()
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
}

package api

import (
	"errors"
	"fmt"

	"github.com/demen1n/ember-studio/internal/config"
)

// ErrNotText is returned when a text view is asked for a binary BLOB.
var ErrNotText = errors.New("binary blob")

// BlobText returns the full text of a text BLOB cell of the last result.
func (a *App) BlobText(connID, docID string, row, col int) (_ string, err error) {
	sp := a.op("sql.blob", connID)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.session(connID)
	if err != nil {
		return "", err
	}
	d, tab := s.doc(docID)
	v, err := d.Blob(tab, row, col)
	if err != nil {
		return "", err
	}
	text, ok := v.(string)
	if !ok {
		return "", ErrNotText
	}
	return text, nil
}

// SaveBlob asks for a file and writes a BLOB cell of the last result to it.
// It returns the path, "" if the user cancelled.
func (a *App) SaveBlob(connID, docID string, row, col int) (string, error) {
	s, err := a.session(connID)
	if err != nil {
		return "", err
	}
	d, tab := s.doc(docID)
	v, err := d.Blob(tab, row, col)
	if err != nil {
		return "", err
	}

	path, err := a.ui.SaveFile("Сохранить BLOB", "blob.bin", "*.*")
	if err != nil || path == "" {
		return "", err
	}
	var data []byte
	switch v := v.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	}
	if err := replaceUserFile(path, data, 0o600); err != nil {
		return "", fmt.Errorf("save blob: %w", err)
	}
	return path, nil
}

// History returns up to 200 statements of a profile containing q, newest first.
func (a *App) History(profileID, q string) ([]config.HistoryEntry, error) {
	return a.history.Search(profileID, q, 200)
}

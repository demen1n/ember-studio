package api

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Encodings of script files.
const (
	EncodingUTF8    = "UTF-8"
	EncodingUTF8BOM = "UTF-8 BOM"
	Encoding1251    = "WINDOWS-1251"
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// ScriptFile is a script on disk. Encoding is kept to save it back the
// same way.
type ScriptFile struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Text     string `json:"text"`
	Encoding string `json:"encoding"`
}

// OpenScriptFile asks for a .sql file and reads it; nil when the user
// cancels. Files that are not valid UTF-8 are read as WINDOWS-1251.
func (a *App) OpenScriptFile() (*ScriptFile, error) {
	path, err := a.ui.OpenFile("Открыть скрипт", "*.sql")
	if err != nil || path == "" {
		return nil, err
	}
	return readScript(path)
}

func readScript(path string) (*ScriptFile, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the file the user chose
	if err != nil {
		return nil, fmt.Errorf("read script: %w", err)
	}
	f := &ScriptFile{Path: path, Name: filepath.Base(path), Encoding: EncodingUTF8}
	switch {
	case bytes.HasPrefix(data, utf8BOM):
		f.Encoding, f.Text = EncodingUTF8BOM, string(data[len(utf8BOM):])
	case utf8.Valid(data):
		f.Text = string(data)
	default:
		text, err := charmap.Windows1251.NewDecoder().Bytes(data)
		if err != nil {
			return nil, fmt.Errorf("decode script: %w", err)
		}
		f.Encoding, f.Text = Encoding1251, string(text)
	}
	return f, nil
}

// SaveScriptFile writes a script in its encoding. Without a path, or with
// saveAs, it asks where; nil when the user cancels.
func (a *App) SaveScriptFile(path, text, encoding string, saveAs bool) (*ScriptFile, error) {
	if path == "" || saveAs {
		name := "script.sql"
		if path != "" {
			name = filepath.Base(path)
		}
		chosen, err := a.ui.SaveFile("Сохранить скрипт", name, "*.sql")
		if err != nil || chosen == "" {
			return nil, err
		}
		path = chosen
	}
	if err := writeScript(path, text, encoding); err != nil {
		return nil, err
	}
	return &ScriptFile{Path: path, Name: filepath.Base(path), Text: text, Encoding: encoding}, nil
}

// ErrNotEncodable is returned when a script has characters its encoding
// lacks.
var ErrNotEncodable = errors.New("the script has characters its encoding cannot store")

func writeScript(path, text, encoding string) error {
	var data []byte
	switch encoding {
	case Encoding1251:
		b, err := charmap.Windows1251.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return fmt.Errorf("%w: %s", ErrNotEncodable, encoding)
		}
		data = b
	case EncodingUTF8BOM:
		data = append(append([]byte{}, utf8BOM...), text...)
	default:
		data = []byte(text)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil { //nolint:gosec // a user file, readable as usual
		return fmt.Errorf("write script: %w", err)
	}
	return nil
}

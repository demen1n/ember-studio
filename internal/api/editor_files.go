package api

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/demen1n/ember-studio/internal/config"
	"github.com/demen1n/ember-studio/internal/export"
	"github.com/demen1n/ember-studio/internal/query"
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
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", fmt.Errorf("save blob: %w", err)
	}
	return path, nil
}

// ExportResult reports a finished export.
type ExportResult struct {
	Path string `json:"path"` // "" when the user cancelled
	Rows int64  `json:"rows"`
}

// Export runs a SELECT again in the editor transaction and writes all its rows
// to a CSV or XLSX file the user picks; dates in dateFormat of the settings
// (dmy or iso), as the grids show them.
func (a *App) Export(connID, docID, sql string, params map[string]*string, format, dateFormat string) (_ ExportResult, err error) {
	sp := a.op("sql.export", connID, "format", format)
	defer func() { sp.End(err, errAttrs) }()
	if format != "csv" && format != "xlsx" {
		return ExportResult{}, fmt.Errorf("export format %q: %w", format, errors.ErrUnsupported)
	}
	s, err := a.session(connID)
	if err != nil {
		return ExportResult{}, err
	}
	if err := checkParams(s.conn.Charset(), params); err != nil {
		return ExportResult{}, err
	}
	path, err := a.ui.SaveFile("Экспорт результата", "result."+format, "*."+format)
	if err != nil || path == "" {
		return ExportResult{}, err
	}
	d, _ := s.doc(docID)
	rows, err := exportTo(d, sql, params, format, export.DateFormat(dateFormat), path)
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{Path: path, Rows: rows}, nil
}

// exportTo writes the file next to path and renames it into place, so a
// failed export leaves no half-written file.
func exportTo(d *query.Doc, sql string, params map[string]*string, format string, df export.DateFormat, path string) (int64, error) {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*.tmp")
	if err != nil {
		return 0, fmt.Errorf("export: %w", err)
	}
	defer os.Remove(f.Name()) //nolint:errcheck // renamed on success

	rows, err := writeExport(d, sql, params, format, df, f)
	if cerr := f.Close(); err == nil && cerr != nil {
		err = fmt.Errorf("export: %w", cerr)
	}
	if err != nil {
		return 0, err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return 0, fmt.Errorf("export: %w", err)
	}
	return rows, nil
}

func writeExport(d *query.Doc, sql string, params map[string]*string, format string, df export.DateFormat, f *os.File) (int64, error) {
	if format == "csv" {
		w, err := export.NewCSV(f, df)
		if err != nil {
			return 0, err
		}
		rows, err := d.Export(sql, params, w)
		if err != nil {
			return rows, err
		}
		return rows, w.Close()
	}

	w, err := export.NewXLSX(df)
	if err != nil {
		return 0, err
	}
	defer w.Close() //nolint:errcheck // temporary files only
	rows, err := d.Export(sql, params, w)
	if err != nil {
		return rows, err
	}
	_, err = w.WriteTo(f)
	return rows, err
}

// History returns up to 200 statements of a profile containing q, newest first.
func (a *App) History(profileID, q string) ([]config.HistoryEntry, error) {
	return a.history.Search(profileID, q, 200)
}

// Drafts returns the saved SQL tabs of a profile.
func (a *App) Drafts(profileID string) ([]config.Draft, error) {
	return a.drafts.Load(profileID)
}

// SaveDrafts keeps the SQL tabs of a profile for the next start.
func (a *App) SaveDrafts(profileID string, drafts []config.Draft) error {
	return a.drafts.Save(profileID, drafts)
}

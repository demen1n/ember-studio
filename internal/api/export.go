package api

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/demen1n/ember-studio/internal/export"
	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/query"
)

// EventExportProgress carries an ExportProgress.
const EventExportProgress = "export:progress"

// ExportProgress tells how many rows an export has written.
type ExportProgress struct {
	ConnID string `json:"connId"`
	DocID  string `json:"docId"`
	Rows   int64  `json:"rows"`
}

// ExportOptions are the file format and the settings of the grids for it.
type ExportOptions struct {
	Format      string `json:"format"`      // csv or xlsx
	DateFormat  string `json:"dateFormat"`  // dmy or iso
	DecimalMark string `json:"decimalMark"` // comma or point; CSV only
}

// ExportResult reports a finished export.
type ExportResult struct {
	Path string `json:"path"` // "" when there is no file
	Rows int64  `json:"rows"`
	// Shortened is how many texts did not fit a cell and lost their end.
	Shortened int64 `json:"shortened"`
	Canceled  bool  `json:"canceled"`
	// Error is why the export failed: then Tx tells what has become of the
	// transaction.
	Error string        `json:"error"`
	Tx    query.TxState `json:"tx"`
}

// Export writes all the rows of the last result, that of sql, to a file the
// user picks: a SELECT runs again in the editor transaction, other
// statements do not (see query.Doc.Export). Cancel stops it.
func (a *App) Export(connID, docID, sql string, params map[string]*string, opt ExportOptions) (out ExportResult, err error) {
	sp := a.op("sql.export", connID, "format", opt.Format)
	var failed error
	defer func() {
		sp.Add("rows", out.Rows, "shortened", out.Shortened, "canceled", out.Canceled)
		sp.End(errors.Join(err, failed), errAttrs)
	}()
	if opt.Format != "csv" && opt.Format != "xlsx" {
		return ExportResult{}, fmt.Errorf("export format %q: %w", opt.Format, errors.ErrUnsupported)
	}
	s, err := a.session(connID)
	if err != nil {
		return ExportResult{}, err
	}
	if err := checkParams(s.conn.Charset(), params); err != nil {
		return ExportResult{}, err
	}
	d, tab := s.doc(docID)
	path, err := a.ui.SaveFile("Экспорт результата", "result."+opt.Format, "*."+opt.Format)
	if err != nil {
		return ExportResult{}, err
	}
	if path == "" {
		return ExportResult{Canceled: true, Tx: d.State()}, nil
	}

	run := func(w query.RowWriter) (int64, error) {
		return d.Export(tab, sql, params, &countingWriter{RowWriter: w, last: time.Now(), report: func(rows int64) {
			a.ui.Emit(EventExportProgress, ExportProgress{ConnID: connID, DocID: docID, Rows: rows})
		}})
	}
	out.Rows, out.Shortened, failed = exportTo(path, opt, run)
	out.Tx = d.State()
	switch {
	case errors.Is(failed, query.ErrStopped):
		out.Canceled, failed = true, nil
	case fb.Canceled(failed):
		out.Error = canceledText(failed)
	case failed != nil:
		out.Error = failed.Error()
	default:
		out.Path = path
	}
	return out, nil
}

// countingWriter reports the number of rows from time to time.
type countingWriter struct {
	query.RowWriter
	rows   int64
	last   time.Time
	report func(rows int64)
}

func (c *countingWriter) Row(vals []any) error {
	if err := c.RowWriter.Row(vals); err != nil {
		return err
	}
	c.rows++
	if time.Since(c.last) >= progressEvery {
		c.last = time.Now()
		c.report(c.rows)
	}
	return nil
}

// exportTo writes the file next to path and renames it into place, so a
// failed export leaves no half-written file. run sends the rows to a writer.
func exportTo(path string, opt ExportOptions, run func(query.RowWriter) (int64, error)) (rows, shortened int64, err error) {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*.tmp")
	if err != nil {
		return 0, 0, fmt.Errorf("export: %w", err)
	}
	defer os.Remove(f.Name()) //nolint:errcheck // renamed on success

	rows, shortened, err = writeExport(f, opt, run)
	if cerr := f.Close(); err == nil && cerr != nil {
		err = fmt.Errorf("export: %w", cerr)
	}
	if err != nil {
		return rows, shortened, err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return rows, shortened, fmt.Errorf("export: %w", err)
	}
	return rows, shortened, nil
}

func writeExport(f *os.File, opt ExportOptions, run func(query.RowWriter) (int64, error)) (rows, shortened int64, err error) {
	df := export.DateFormat(opt.DateFormat)
	if opt.Format == "csv" {
		w, err := export.NewCSV(f, df, opt.DecimalMark != "point")
		if err != nil {
			return 0, 0, err
		}
		rows, err := run(w)
		if err != nil {
			return rows, 0, err
		}
		return rows, 0, w.Close()
	}

	w, err := export.NewXLSX(df)
	if err != nil {
		return 0, 0, err
	}
	defer w.Close() //nolint:errcheck // temporary files only
	rows, err = run(w)
	if err != nil {
		return rows, 0, err
	}
	_, err = w.WriteTo(f)
	return rows, w.Shortened(), err
}

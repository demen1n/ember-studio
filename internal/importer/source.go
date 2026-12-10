// Package importer loads rows of a CSV, XLSX or DBF file into a table:
// sources, column mapping, conversion with checks and the load itself.
package importer

import (
	"errors"
	"fmt"
	"strconv"
)

// Formats of a source file.
const (
	FormatCSV  = "csv"
	FormatXLSX = "xlsx"
	FormatDBF  = "dbf"
)

// FileOptions say how to read a source file.
type FileOptions struct {
	Path     string `json:"path"`
	Format   string `json:"format"`   // csv, xlsx, dbf
	Encoding string `json:"encoding"` // auto, UTF-8, CP1251, CP866; csv and dbf
	// CSV and TSV.
	Delimiter string `json:"delimiter"` // one character; "\t" for TSV
	Quote     bool   `json:"quote"`     // values may be in double quotes
	Header    bool   `json:"header"`    // the first line names the columns
	// XLSX.
	Sheet     string `json:"sheet"`
	HeaderRow int    `json:"headerRow"` // 1-based row with column names, 0 for none; data follows it
}

// Source is a file read row by row. Next returns io.EOF after the last
// row; Line is the row number in the file of the last row read.
type Source interface {
	Columns() []string
	Next() ([]string, error)
	Line() int
	Close() error
}

// ErrFormat is returned for an unknown format or a bad option.
var ErrFormat = errors.New("unsupported source")

// Open opens a source file.
func Open(o FileOptions) (Source, error) {
	switch o.Format {
	case FormatCSV:
		return openCSV(o)
	case FormatXLSX:
		return openXLSX(o)
	case FormatDBF:
		return openDBF(o)
	default:
		return nil, fmt.Errorf("format %q: %w", o.Format, ErrFormat)
	}
}

// numbered names columns of a file without a header.
func numbered(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "#" + strconv.Itoa(i+1)
	}
	return out
}

// Preview is the start of a source file for the wizard.
type Preview struct {
	Columns  []string   `json:"columns"`
	Rows     [][]string `json:"rows"`
	Encoding string     `json:"encoding"` // the one used, after detection
	Sheets   []string   `json:"sheets"`   // XLSX
}

// ReadPreview reads up to n rows of a source.
func ReadPreview(o FileOptions, n int) (Preview, error) {
	p := Preview{Rows: [][]string{}, Sheets: []string{}}
	switch o.Format {
	case FormatCSV:
		enc, err := resolveEncoding(o.Path, o.Encoding)
		if err != nil {
			return p, err
		}
		o.Encoding, p.Encoding = enc, enc
	case FormatXLSX:
		sheets, err := Sheets(o.Path)
		if err != nil {
			return p, err
		}
		p.Sheets = sheets
		if o.Sheet == "" && len(sheets) > 0 {
			o.Sheet = sheets[0]
		}
	}
	src, err := Open(o)
	if err != nil {
		return p, err
	}
	defer src.Close() //nolint:errcheck // read only
	p.Columns = src.Columns()
	if d, ok := src.(interface{ Encoding() string }); ok {
		p.Encoding = d.Encoding()
	}
	for range n {
		row, err := src.Next()
		if err != nil {
			if isEOF(err) {
				break
			}
			return p, err
		}
		p.Rows = append(p.Rows, append([]string(nil), row...))
	}
	return p, nil
}

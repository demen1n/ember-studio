// Package export writes query results to CSV and XLSX files.
package export

import (
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/demen1n/ember-studio/internal/query"
)

// DateFormat is how dates are written, as the grids show them.
type DateFormat string

// Date formats; any other value is DMY, the default of the settings.
const (
	DMY DateFormat = "dmy" // 29.02.2024
	ISO DateFormat = "iso" // 2024-02-29
)

// formatTime prints a date or time value in the date format df.
func formatTime(t time.Time, typ string, df DateFormat) string {
	s := query.FormatTime(t, typ)
	if df == ISO || !strings.HasPrefix(typ, "DATE") && !strings.HasPrefix(typ, "TIMESTAMP") {
		return s
	}
	// s starts with yyyy-mm-dd.
	return s[8:10] + "." + s[5:7] + "." + s[0:4] + s[10:]
}

// text prints a driver value for CSV.
func text(v any, typ string, df DateFormat) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case []byte:
		return "0x" + hex.EncodeToString(v)
	case time.Time:
		return formatTime(v, typ, df)
	case float64:
		if typ == "FLOAT" {
			return strconv.FormatFloat(v, 'g', -1, 32)
		}
		return strconv.FormatFloat(v, 'g', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}

// CSV writes UTF-8 CSV with a byte order mark and ';' separators, which
// Excel with Russian regional settings opens as columns.
type CSV struct {
	w     *csv.Writer
	types []string
	df    DateFormat
}

// NewCSV starts a CSV export to w with dates in the format df.
func NewCSV(w io.Writer, df DateFormat) (*CSV, error) {
	if _, err := io.WriteString(w, "\uFEFF"); err != nil {
		return nil, fmt.Errorf("write csv: %w", err)
	}
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	cw.UseCRLF = true
	return &CSV{w: cw, df: df}, nil
}

// Header implements query.RowWriter.
func (c *CSV) Header(cols []query.Column) error {
	names := make([]string, len(cols))
	c.types = make([]string, len(cols))
	for i, col := range cols {
		names[i], c.types[i] = col.Name, col.Type
	}
	return c.write(names)
}

// Row implements query.RowWriter.
func (c *CSV) Row(vals []any) error {
	rec := make([]string, len(vals))
	for i, v := range vals {
		rec[i] = text(v, c.types[i], c.df)
	}
	return c.write(rec)
}

func (c *CSV) write(rec []string) error {
	if err := c.w.Write(rec); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	return nil
}

// Close flushes the output.
func (c *CSV) Close() error {
	c.w.Flush()
	if err := c.w.Error(); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	return nil
}

// maxXLSXRows is the row limit of a worksheet, header included.
const maxXLSXRows = 1 << 20

// ErrTooManyRows is returned when a result does not fit a worksheet.
var ErrTooManyRows = fmt.Errorf("more than %d rows do not fit an XLSX sheet", maxXLSXRows-1)

// XLSX writes one worksheet with typed cells.
type XLSX struct {
	f     *excelize.File
	sw    *excelize.StreamWriter
	types []string
	row   int
	df    DateFormat
	date  int // style IDs
	stamp int
}

// NewXLSX starts an XLSX export; date cells show in the format df.
func NewXLSX(df DateFormat) (*XLSX, error) {
	f := excelize.NewFile()
	sw, err := f.NewStreamWriter("Sheet1")
	if err != nil {
		return nil, fmt.Errorf("create xlsx: %w", err)
	}
	x := &XLSX{f: f, sw: sw, df: df}
	date, stamp := "dd.mm.yyyy", "dd.mm.yyyy hh:mm:ss"
	if df == ISO {
		date, stamp = "yyyy-mm-dd", "yyyy-mm-dd hh:mm:ss"
	}
	if x.date, err = f.NewStyle(&excelize.Style{CustomNumFmt: &date}); err != nil {
		return nil, fmt.Errorf("create xlsx: %w", err)
	}
	if x.stamp, err = f.NewStyle(&excelize.Style{CustomNumFmt: &stamp}); err != nil {
		return nil, fmt.Errorf("create xlsx: %w", err)
	}
	return x, nil
}

// Header implements query.RowWriter.
func (x *XLSX) Header(cols []query.Column) error {
	names := make([]any, len(cols))
	x.types = make([]string, len(cols))
	for i, col := range cols {
		names[i], x.types[i] = col.Name, col.Type
	}
	return x.write(names)
}

// Row implements query.RowWriter.
func (x *XLSX) Row(vals []any) error {
	cells := make([]any, len(vals))
	for i, v := range vals {
		cells[i] = x.cell(v, x.types[i])
	}
	return x.write(cells)
}

func (x *XLSX) cell(v any, typ string) any {
	switch v := v.(type) {
	case nil, bool, int64, float64:
		return v
	case time.Time:
		switch typ {
		case "DATE":
			return excelize.Cell{StyleID: x.date, Value: v}
		case "TIMESTAMP":
			return excelize.Cell{StyleID: x.stamp, Value: v}
		}
	case string:
		if isNumeric(typ) {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return f
			}
		}
	}
	return text(v, typ, x.df)
}

// isNumeric tells types the driver returns as decimal strings.
func isNumeric(typ string) bool {
	switch typ {
	case "SHORT", "LONG", "INT64", "INT128", "DECFLOAT(16)", "DECFLOAT(34)", "DECFIXED":
		return true
	}
	return false
}

func (x *XLSX) write(cells []any) error {
	x.row++
	if x.row > maxXLSXRows {
		return ErrTooManyRows
	}
	axis, err := excelize.CoordinatesToCellName(1, x.row)
	if err != nil {
		return fmt.Errorf("write xlsx: %w", err)
	}
	if err := x.sw.SetRow(axis, cells); err != nil {
		return fmt.Errorf("write xlsx: %w", err)
	}
	return nil
}

// WriteTo finishes the workbook and writes it to w.
func (x *XLSX) WriteTo(w io.Writer) (int64, error) {
	if err := x.sw.Flush(); err != nil {
		return 0, fmt.Errorf("write xlsx: %w", err)
	}
	n, err := x.f.WriteTo(w)
	if err != nil {
		return n, fmt.Errorf("write xlsx: %w", err)
	}
	return n, nil
}

// Close releases temporary files of the workbook.
func (x *XLSX) Close() error {
	if err := x.f.Close(); err != nil {
		return fmt.Errorf("close xlsx: %w", err)
	}
	return nil
}

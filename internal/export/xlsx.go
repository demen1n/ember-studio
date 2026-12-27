package export

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/xuri/excelize/v2"

	"github.com/demen1n/ember-studio/internal/query"
)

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

	shortened int64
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
	case nil, bool:
		return v
	case time.Time:
		// There are no earlier dates in a worksheet.
		if v.Year() < 1900 {
			break
		}
		switch typ {
		case "DATE":
			return excelize.Cell{StyleID: x.date, Value: v}
		case "TIMESTAMP":
			return excelize.Cell{StyleID: x.stamp, Value: v}
		}
	case int64, float64:
		return number(text(v, typ, x.df))
	case string:
		if isNumeric(typ) {
			return number(v)
		}
	}
	return x.cut(text(v, typ, x.df))
}

// maxDigits is how many significant digits Excel keeps in a number.
const maxDigits = 15

// number returns a cell of a decimal number: a number if Excel shows all its
// digits, else text. DOUBLE has up to 17 digits, too.
func number(s string) any {
	mantissa, _, _ := strings.Cut(strings.ToLower(s), "e")
	digits := strings.Trim(strings.Replace(strings.TrimLeft(mantissa, "+-"), ".", "", 1), "0")
	if len(digits) > maxDigits {
		return s
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f == 0 && digits != "" {
		return s
	}
	return f
}

// cut shortens a text to what a cell holds and counts it.
func (x *XLSX) cut(s string) string {
	if len(s) <= excelize.TotalCellChars {
		return s
	}
	units := 0
	for i, r := range s {
		units += max(utf16.RuneLen(r), 1)
		if units > excelize.TotalCellChars {
			x.shortened++
			return s[:i]
		}
	}
	return s
}

// Shortened returns how many values did not fit a cell and lost their end.
func (x *XLSX) Shortened() int64 { return x.shortened }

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

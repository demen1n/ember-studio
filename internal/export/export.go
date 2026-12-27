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

// isNumeric tells the types of numbers; the driver returns exact ones with a
// fraction as decimal strings.
func isNumeric(typ string) bool {
	switch typ {
	case "SHORT", "LONG", "INT64", "INT128", "FLOAT", "DOUBLE", "D_FLOAT", "DECFLOAT(16)", "DECFLOAT(34)", "DECFIXED":
		return true
	}
	return false
}

// CSV writes UTF-8 CSV with a byte order mark and ';' separators, which
// Excel with Russian regional settings opens as columns.
type CSV struct {
	w     *csv.Writer
	types []string
	df    DateFormat
	comma bool
}

// NewCSV starts a CSV export to w with dates in the format df. With comma it
// separates the fraction in numbers, as Russian regional settings do: Excel
// would take 12.05 for a date.
func NewCSV(w io.Writer, df DateFormat, comma bool) (*CSV, error) {
	if _, err := io.WriteString(w, "\uFEFF"); err != nil {
		return nil, fmt.Errorf("write csv: %w", err)
	}
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	cw.UseCRLF = true
	return &CSV{w: cw, df: df, comma: comma}, nil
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
		if c.comma && isNumeric(c.types[i]) {
			rec[i] = strings.Replace(rec[i], ".", ",", 1)
		}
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

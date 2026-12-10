package importer

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

// WriteReport writes failed rows as CSV for Excel: UTF-8 with a BOM, ";"
// between values; the line in the source, its values and the error.
func WriteReport(w io.Writer, columns []string, errs []RowError) error {
	if _, err := w.Write(utf8BOM); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	head := append(append([]string{"Строка"}, columns...), "Ошибка")
	if err := cw.Write(head); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	for _, e := range errs {
		rec := make([]string, 0, len(columns)+2)
		rec = append(rec, strconv.Itoa(e.Line))
		for i := range columns {
			v := ""
			if i < len(e.Values) {
				v = e.Values[i]
			}
			rec = append(rec, v)
		}
		if err := cw.Write(append(rec, e.Error)); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

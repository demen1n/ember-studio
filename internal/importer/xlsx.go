package importer

import (
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Sheets lists the sheets of a workbook.
func Sheets(path string) ([]string, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("open workbook: %w", err)
	}
	defer f.Close() //nolint:errcheck // read only
	return f.GetSheetList(), nil
}

type xlsxSource struct {
	f    *excelize.File
	rows *excelize.Rows
	cols []string
	line int
}

func openXLSX(o FileOptions) (Source, error) {
	// Built-in date formats come out as ISO dates; custom ones as they
	// are written, which the converter reads too.
	f, err := excelize.OpenFile(o.Path, excelize.Options{ShortDatePattern: "yyyy-mm-dd", LongTimePattern: "hh:mm:ss"})
	if err != nil {
		return nil, fmt.Errorf("open workbook: %w", err)
	}
	sheet := o.Sheet
	if sheet == "" {
		sheet = f.GetSheetName(0)
	}
	rows, err := f.Rows(sheet)
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("sheet %q: %w", sheet, err)
	}
	s := &xlsxSource{f: f, rows: rows}
	for s.line < o.HeaderRow {
		if !rows.Next() {
			break
		}
		s.line++
		if s.line == o.HeaderRow {
			hdr, err := rows.Columns()
			if err != nil {
				_ = s.Close()
				return nil, fmt.Errorf("read header: %w", err)
			}
			for _, h := range hdr {
				s.cols = append(s.cols, strings.TrimSpace(h))
			}
		}
	}
	if o.HeaderRow == 0 {
		s.cols = numbered(widest(f, sheet))
	}
	return s, nil
}

// widest is the number of columns of a sheet without a header: the
// longest row, found by a pass over the sheet.
func widest(f *excelize.File, sheet string) int {
	rows, err := f.Rows(sheet)
	if err != nil {
		return 0
	}
	defer rows.Close() //nolint:errcheck // read only
	n := 0
	for rows.Next() {
		if row, err := rows.Columns(); err == nil {
			n = max(n, len(row))
		}
	}
	return n
}

func (s *xlsxSource) Columns() []string { return s.cols }
func (s *xlsxSource) Line() int         { return s.line }

func (s *xlsxSource) Close() error {
	_ = s.rows.Close()
	return s.f.Close()
}

func (s *xlsxSource) Next() ([]string, error) {
	for s.rows.Next() {
		s.line++
		row, err := s.rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", s.line, err)
		}
		if blank(row) {
			continue
		}
		for len(row) < len(s.cols) {
			row = append(row, "")
		}
		return row, nil
	}
	if err := s.rows.Error(); err != nil {
		return nil, fmt.Errorf("read sheet: %w", err)
	}
	return nil, io.EOF
}

func blank(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

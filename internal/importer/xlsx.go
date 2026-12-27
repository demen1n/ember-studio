package importer

import (
	"fmt"
	"io"
	"slices"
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

	date1904 bool // dates are counted from 1904

	sheet  string
	stored *excelize.Rows // the same rows as they are stored, opened when needed
	at     int            // row of stored
}

func openXLSX(o FileOptions) (Source, error) {
	f, err := excelize.OpenFile(o.Path)
	if err != nil {
		return nil, fmt.Errorf("open workbook: %w", err)
	}
	if err := rawFormats(f); err != nil {
		_ = f.Close()
		return nil, err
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
	s := &xlsxSource{f: f, rows: rows, sheet: sheet}
	if p, err := f.GetWorkbookProps(); err == nil && p.Date1904 != nil {
		s.date1904 = *p.Date1904
	}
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
				s.cols = append(s.cols, strings.TrimSpace(cellText(h, s.date1904)))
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
	if s.stored != nil {
		_ = s.stored.Close()
	}
	return s.f.Close()
}

// restore puts back the digits of long numbers of the current row.
func (s *xlsxSource) restore(row []string) error {
	if s.stored == nil {
		var err error
		if s.stored, err = s.f.Rows(s.sheet); err != nil {
			return err
		}
	}
	for ; s.at < s.line; s.at++ {
		if !s.stored.Next() {
			return s.stored.Error()
		}
	}
	stored, err := s.stored.Columns(excelize.Options{RawCellValue: true})
	if err != nil {
		return err
	}
	for i, c := range row {
		if i < len(stored) && cutNumber.MatchString(c) {
			row[i] = longNumber(c, stored[i])
		}
	}
	return nil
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
		if slices.ContainsFunc(row, cutNumber.MatchString) {
			if err := s.restore(row); err != nil {
				return nil, fmt.Errorf("row %d: %w", s.line, err)
			}
		}
		for i, c := range row {
			row[i] = cellText(c, s.date1904)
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

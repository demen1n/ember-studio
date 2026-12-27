package importer

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

type csvSource struct {
	f       *os.File
	r       *csvReader
	cols    []string
	pending *csvRow // the first row of a file without a header
	enc     string
}

type csvRow struct {
	values []string
	err    error
}

func openCSV(o FileOptions) (Source, error) {
	enc, err := resolveEncoding(o.Path, o.Encoding)
	if err != nil {
		return nil, err
	}
	delim, size := utf8.DecodeRuneInString(o.Delimiter)
	if o.Delimiter == `\t` {
		delim, size = '\t', len(o.Delimiter)
	}
	if size != len(o.Delimiter) || delim == utf8.RuneError || delim == '"' {
		return nil, fmt.Errorf("delimiter %q: %w", o.Delimiter, ErrFormat)
	}
	r, f, err := textReader(o.Path, enc)
	if err != nil {
		return nil, err
	}
	s := &csvSource{f: f, enc: enc, r: newCSVReader(r, string(delim), o.Quote)}
	first, err := s.r.read()
	switch {
	case isEOF(err):
		return s, nil
	case err != nil && (o.Header || first == nil):
		_ = f.Close()
		return nil, fmt.Errorf("line %d: %w", max(s.r.row, 1), err)
	}
	if !o.Header {
		s.cols = numbered(len(first))
		s.pending = &csvRow{first, err}
		return s, nil
	}
	s.cols = make([]string, len(first))
	for i, c := range first {
		s.cols[i] = strings.TrimSpace(c)
	}
	return s, nil
}

func (s *csvSource) Columns() []string { return s.cols }
func (s *csvSource) Line() int         { return s.r.row }
func (s *csvSource) Encoding() string  { return s.enc }
func (s *csvSource) Close() error      { return s.f.Close() }

func (s *csvSource) Next() ([]string, error) {
	if p := s.pending; p != nil {
		s.pending = nil
		return p.values, p.err
	}
	row, err := s.r.read()
	switch {
	case isEOF(err):
		return nil, io.EOF
	case err != nil && row == nil:
		return nil, fmt.Errorf("after line %d: %w", s.r.row, err)
	case err != nil:
		return row, err
	}
	return row, checkWidth(row, len(s.cols))
}

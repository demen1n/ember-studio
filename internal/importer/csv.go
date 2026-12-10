package importer

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

type csvSource struct {
	f       *os.File
	read    func() ([]string, error)
	cols    []string
	pending []string // the first row of a file without a header
	line    int
	enc     string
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
	s := &csvSource{f: f, enc: enc}
	if o.Quote {
		cr := csv.NewReader(r)
		cr.Comma, cr.FieldsPerRecord, cr.LazyQuotes, cr.ReuseRecord = delim, -1, true, true
		s.read = cr.Read
	} else {
		s.read = splitLines(r, string(delim))
	}
	first, err := s.read()
	switch {
	case isEOF(err):
		first = nil
	case err != nil:
		_ = f.Close()
		return nil, fmt.Errorf("read source: %w", err)
	}
	s.line = 1
	if o.Header {
		s.cols = make([]string, len(first))
		for i, c := range first {
			s.cols[i] = strings.TrimSpace(c)
		}
	} else {
		s.cols = numbered(len(first))
		s.pending, s.line = append([]string(nil), first...), 0
	}
	return s, nil
}

// splitLines reads lines split at a delimiter, without quoting.
func splitLines(r io.Reader, sep string) func() ([]string, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), 16<<20)
	return func() ([]string, error) {
		if !sc.Scan() {
			if err := sc.Err(); err != nil {
				return nil, err
			}
			return nil, io.EOF
		}
		return strings.Split(strings.TrimSuffix(sc.Text(), "\r"), sep), nil
	}
}

func (s *csvSource) Columns() []string { return s.cols }
func (s *csvSource) Line() int         { return s.line }
func (s *csvSource) Encoding() string  { return s.enc }
func (s *csvSource) Close() error      { return s.f.Close() }

func (s *csvSource) Next() ([]string, error) {
	s.line++
	if s.pending != nil {
		row := s.pending
		s.pending = nil
		return row, nil
	}
	for {
		row, err := s.read()
		if err != nil {
			if isEOF(err) {
				return nil, io.EOF
			}
			return nil, fmt.Errorf("line %d: %w", s.line, err)
		}
		if len(row) == 1 && strings.TrimSpace(row[0]) == "" {
			s.line++ // a blank line
			continue
		}
		return row, nil
	}
}

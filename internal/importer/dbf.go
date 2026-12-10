package importer

import (
	"fmt"
	"io"

	"github.com/d1n-go/dbf"
	"golang.org/x/text/encoding/unicode"
)

type dbfSource struct {
	r      *dbf.Reader
	fields []string
	line   int
	row    []string
}

// dbfSystem is the type of the hidden _NullFlags column of Visual FoxPro.
const dbfSystem = '0'

func openDBF(o FileOptions) (Source, error) {
	opts := []dbf.Option{dbf.WithSkipDeleted()}
	switch o.Encoding {
	case "", EncodingAuto: // the Language Driver ID of the file
	case EncodingCP1251:
		opts = append(opts, dbf.WithCP1251())
	case EncodingCP866:
		opts = append(opts, dbf.WithCP866())
	case EncodingUTF8:
		opts = append(opts, dbf.WithDecoder(unicode.UTF8.NewDecoder()))
	default:
		return nil, fmt.Errorf("encoding %q: %w", o.Encoding, ErrFormat)
	}
	r, err := dbf.NewFromFile(o.Path, opts...)
	if err != nil {
		return nil, fmt.Errorf("open dbf: %w", err)
	}
	s := &dbfSource{r: r}
	for _, f := range r.Fields() {
		if f.Type != dbfSystem {
			s.fields = append(s.fields, f.Name)
		}
	}
	s.row = make([]string, len(s.fields))
	return s, nil
}

func (s *dbfSource) Columns() []string { return s.fields }
func (s *dbfSource) Line() int         { return s.line }
func (s *dbfSource) Close() error      { return s.r.Close() }

func (s *dbfSource) Next() ([]string, error) {
	if !s.r.Next() {
		if err := s.r.Err(); err != nil {
			return nil, fmt.Errorf("record %d: %w", s.line+1, err)
		}
		return nil, io.EOF
	}
	s.line++
	rec, err := s.r.Read()
	if err != nil {
		return nil, fmt.Errorf("record %d: %w", s.line, err)
	}
	for i, name := range s.fields {
		s.row[i] = rec.Data[name]
	}
	return s.row, nil
}

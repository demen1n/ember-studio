package stepper

import (
	"strings"
	"unicode"

	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Position is a place in the source as editors count: from 1, the column in
// UTF-16 units.
type Position struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

// Place is a part of the source.
type Place struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

func position(src string, offset int) Position {
	before := src[:offset]
	line := before[strings.LastIndexByte(before, '\n')+1:]
	return Position{
		Line:   strings.Count(before, "\n") + 1,
		Column: sqlparse.UTF16Offset(line, len(line)) + 1,
	}
}

// place is a span without the spaces at its end.
func place(src string, s psql.Span) *Place {
	end := s.Start + len(strings.TrimRightFunc(s.Of(src), unicode.IsSpace))
	return &Place{Start: position(src, s.Start), End: position(src, end)}
}

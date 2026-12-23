package api

import (
	"github.com/demen1n/ember-studio/internal/sqlformat"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// TextEdit replaces a part of an editor text; offsets are UTF-16.
type TextEdit struct {
	Start int    `json:"start"`
	End   int    `json:"end"`
	Text  string `json:"text"`
}

// FormatSQL lays out the queries of an editor text, all or, with a selection,
// those that it touches. DDL and PSQL bodies stay as they are.
func (a *App) FormatSQL(text string, selStart, selEnd int) []TextEdit {
	from, to := 0, len(text)
	if selStart < selEnd {
		from, to = sqlparse.ByteOffset(text, selStart), sqlparse.ByteOffset(text, selEnd)
	}
	edits := []TextEdit{}
	var at []int
	for _, s := range sqlparse.Split(text) {
		if s.End <= from || s.Start >= to {
			continue
		}
		if out := sqlformat.Format(s.Text); out != s.Text {
			edits = append(edits, TextEdit{Text: out})
			at = append(at, s.Start, s.End)
		}
	}
	for i, o := range sqlparse.UTF16Offsets(text, at) {
		if i%2 == 0 {
			edits[i/2].Start = o
		} else {
			edits[i/2].End = o
		}
	}
	return edits
}

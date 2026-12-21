package complete

import (
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Item is one completion.
type Item struct {
	Label   string `json:"label"`
	Kind    string `json:"kind"`
	Detail  string `json:"detail"`
	Insert  string `json:"insert"`
	Snippet bool   `json:"snippet"` // Insert is a Monaco snippet
}

// Result lists completions for the word that starts at From (a byte offset
// in the text) and ends at the cursor.
type Result struct {
	From  int    `json:"from"`
	Items []Item `json:"items"`
}

const maxItems = 300

// Complete returns completions at a byte offset of the editor text. trigger
// is the character that opened the list (".", " " or ":"), "" when the user
// typed a letter or asked explicitly.
func (x *Index) Complete(text string, offset int, trigger string) Result {
	offset = min(max(offset, 0), len(text))
	stmt, base := statementAround(text, offset)
	c := analyze(stmt, offset-base)
	res := Result{From: base + c.from, Items: []Item{}}
	if c.kind == ctxNone {
		return res
	}

	b := &builder{x: x, c: c}
	b.build()
	b.joins()
	if trigger == ":" && c.kind != ctxVariables {
		return res
	}
	if trigger == " " && !spaceContext(c.kind) && (!b.linked || c.aliasExpected()) {
		return res
	}
	res.Items = b.ranked()
	return res
}

// statementAround returns the text of the statement the cursor is in, up to
// its end or the cursor, whichever is further, and its offset. Between
// statements it returns the gap before the cursor.
func statementAround(text string, offset int) (string, int) {
	stmts := sqlparse.Split(text)
	last := -1 // the last statement starting at or before the cursor
	for i, s := range stmts {
		if s.Start > offset {
			break
		}
		last = i
	}
	if last < 0 {
		return text[:offset], 0
	}
	s := stmts[last]
	if offset <= s.End || !terminated(text[s.End:offset]) {
		return text[s.Start:max(s.End, offset)], s.Start
	}
	return text[s.End:offset], s.End
}

// terminated reports whether a semicolon ends the statement in the gap.
func terminated(gap string) bool {
	for _, t := range sqlparse.Lex(gap) {
		if t.Kind == sqlparse.Punct && t.Text == ";" {
			return true
		}
	}
	return false
}

// spaceContext lists contexts worth opening the list after a space.
func spaceContext(k ctxKind) bool {
	switch k {
	case ctxRelations, ctxTables, ctxViews, ctxProcedures, ctxFunctions, ctxPackages, ctxGenerators, ctxExceptions, ctxPhrase,
		ctxVariables, ctxTypes, ctxDomains:
		return true
	default:
		return false
	}
}

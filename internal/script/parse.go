// Package script splits and runs scripts of metadata changes: SET TERM,
// COMMIT, ROLLBACK and SET AUTODDL inside, isql commands reported.
package script

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Kind is what the runner does with an item.
type Kind int

// Item kinds.
const (
	Exec        Kind = iota // sent to the server
	Commit                  // commits the script transaction
	Rollback                // rolls it back
	SetTerm                 // changes the terminator while parsing
	AutoDDL                 // SET AUTODDL ON|OFF
	Ignored                 // isql display setting: skipped, with a note
	Unsupported             // isql command that cannot run here: an error
)

// Item is one statement of a script.
type Item struct {
	Kind Kind
	SQL  string // without the terminator
	// Start and End are byte offsets of SQL in the script.
	Start, End int
	DDL        bool
	On         bool   // SET AUTODDL ON
	Op, Object string // CREATE / TABLE, for the summary of DDL
	Note       string // why an item is ignored or unsupported
}

// Parse splits a script. With the default terminator ; statements end at
// semicolons outside strings, comments and BEGIN...END, as in the editor;
// after SET TERM they end at the new terminator only.
func Parse(src string) []Item {
	p := parser{src: src, term: ";", start: -1}
	toks := sqlparse.Lex(src)
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if t.Kind == sqlparse.Space || t.Kind == sqlparse.Comment {
			continue
		}
		if p.term == ";" {
			if p.split.Feed(t) {
				p.flush()
				continue
			}
		} else if n := matchTerm(toks[i:], p.term); n > 0 {
			p.flush()
			i += n - 1
			continue
		}
		if p.start < 0 {
			p.start = t.Start
		}
		p.last = t.End
	}
	p.flush()
	return p.items
}

type parser struct {
	src         string
	term        string
	split       sqlparse.Splitter
	start, last int // the statement being read, start -1 if none
	items       []Item
}

func (p *parser) flush() {
	defer func() {
		p.start = -1
		p.split.Reset()
	}()
	if p.start < 0 {
		return
	}
	it := classify(p.src[p.start:p.last])
	it.Start, it.End = p.start, p.last
	if it.Kind == SetTerm {
		p.term = it.Note
		it.Note = ""
	}
	p.items = append(p.items, it)
}

// matchTerm reports how many adjacent tokens spell the terminator, 0 if
// they do not. Strings, comments and quoted names never match.
func matchTerm(toks []sqlparse.Token, term string) int {
	got := ""
	for i, t := range toks {
		if t.Kind == sqlparse.String || t.Kind == sqlparse.Comment || t.Kind == sqlparse.QuotedIdent ||
			t.Kind == sqlparse.Space || i > 0 && t.Start != toks[i-1].End {
			return 0
		}
		got += t.Text
		switch {
		case got == term:
			return i + 1
		case !strings.HasPrefix(term, got):
			return 0
		}
	}
	return 0
}

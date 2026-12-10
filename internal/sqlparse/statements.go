package sqlparse

import (
	"strings"
)

// Statement is one statement of an editor text, without its terminator.
type Statement struct {
	Text  string
	Start int // byte offset of Text in the source
	End   int // byte offset just after Text
}

// psqlObjects follow CREATE / ALTER / RECREATE / CREATE OR ALTER in
// statements whose body is PSQL.
var psqlObjects = map[string]bool{"PROCEDURE": true, "FUNCTION": true, "TRIGGER": true, "PACKAGE": true}

// splitter tracks the state of the statement being scanned.
type splitter struct {
	words     []string // first meaningful words, upper case
	parens    int
	blocks    int // open BEGIN and CASE
	sawAS     bool
	sawBegin  bool
	candidate bool // header says PSQL: wait for AS
}

func (s *splitter) reset() { *s = splitter{} }

// feed updates the state with a meaningful token and reports whether a
// semicolon token ends the statement.
func (s *splitter) feed(t Token) (ends bool) {
	if len(s.words) < 4 {
		s.words = append(s.words, t.Upper())
		s.candidate = isPSQLHeader(s.words)
	}
	if t.Kind == Punct {
		return s.punct(t.Text)
	}

	switch {
	case t.Is("AS") && s.parens == 0 && s.blocks == 0:
		s.sawAS = true
	case t.Is("BEGIN") || t.Is("CASE"):
		s.blocks++
		s.sawBegin = s.sawBegin || t.Is("BEGIN")
	case t.Is("END"):
		s.blocks = max(0, s.blocks-1)
	}
	return false
}

func (s *splitter) punct(p string) (ends bool) {
	switch p {
	case "(":
		s.parens++
	case ")":
		s.parens = max(0, s.parens-1)
	case ";":
		// A PSQL body declares variables with ; before its BEGIN.
		inDeclarations := s.candidate && s.sawAS && !s.sawBegin
		return s.blocks == 0 && !inDeclarations
	}
	return false
}

// Splitter finds statement ends at semicolons token by token, the way
// Split does, for callers that scan a text themselves.
type Splitter struct{ s splitter }

// Feed takes the next meaningful token (no spaces or comments) and reports
// whether it is a semicolon that ends the statement.
func (sp *Splitter) Feed(t Token) bool { return sp.s.feed(t) }

// Reset starts a new statement.
func (sp *Splitter) Reset() { sp.s.reset() }

func isPSQLHeader(w []string) bool {
	first := func(i int) string {
		if i < len(w) {
			return w[i]
		}
		return ""
	}
	switch first(0) {
	case "EXECUTE":
		return first(1) == "BLOCK"
	case "CREATE":
		if first(1) == "OR" {
			return psqlObjects[first(3)]
		}
		return psqlObjects[first(1)]
	case "ALTER", "RECREATE":
		return psqlObjects[first(1)]
	default:
		return false
	}
}

// Split splits an editor text into statements at semicolons outside
// strings, comments and BEGIN...END blocks. Empty statements are skipped.
func Split(src string) []Statement {
	var (
		out   []Statement
		st    splitter
		start = -1 // first meaningful token of the current statement
		last  int  // end of its last meaningful token
	)
	flush := func() {
		if start >= 0 {
			out = append(out, Statement{Text: src[start:last], Start: start, End: last})
		}
		start = -1
		st.reset()
	}

	for _, t := range Lex(src) {
		if t.Kind == Space || t.Kind == Comment {
			continue
		}
		if st.feed(t) {
			flush()
			continue
		}
		if start < 0 {
			start = t.Start
		}
		last = t.End
	}
	flush()
	return out
}

// StatementAt returns the statement at a byte offset: the one containing it
// or ending right before it, else the nearest one before, else the first after.
func StatementAt(src string, offset int) (Statement, bool) {
	stmts := Split(src)
	if len(stmts) == 0 {
		return Statement{}, false
	}

	best := -1
	for i, s := range stmts {
		if offset < s.Start {
			break
		}
		best = i
		if offset <= s.End {
			return s, true
		}
		// After the end: still this statement if only its terminator,
		// spaces or comments lie between.
		if strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(src[s.End:offset]), ";")) == "" {
			return s, true
		}
	}
	if best < 0 {
		best = 0
	}
	return stmts[best], true
}

package psql

import (
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// maxDepth limits nesting, so that no text exhausts the stack. Firebird allows
// 512 nested blocks, but a chain of ELSE IF may be longer.
const maxDepth = 10000

// Error is a place the parser could not read.
type Error struct {
	Offset int // in bytes
	Msg    string
}

func (e *Error) Error() string { return e.Msg }

// parser walks the meaningful tokens: no spaces or comments.
type parser struct {
	src   string
	toks  []sqlparse.Token
	i     int
	depth int
}

func newParser(src string) *parser {
	p := &parser{src: src}
	for _, t := range sqlparse.Lex(src) {
		if t.Kind != sqlparse.Space && t.Kind != sqlparse.Comment {
			p.toks = append(p.toks, t)
		}
	}
	return p
}

// at returns the token n places ahead; past the end it is a zero Token,
// which matches nothing.
func (p *parser) at(n int) sqlparse.Token {
	if p.i+n < len(p.toks) {
		return p.toks[p.i+n]
	}
	return sqlparse.Token{Start: len(p.src), End: len(p.src)}
}

func (p *parser) eof() bool { return p.i >= len(p.toks) }

// start is where the next token starts.
func (p *parser) start() int { return p.at(0).Start }

// from is the span from start to the last token taken.
func (p *parser) from(start int) Span {
	return Span{Start: start, End: p.toks[p.i-1].End}
}

// is matches a keyword (upper case) or punctuation.
func is(t sqlparse.Token, text string) bool {
	return t.Is(text) || t.Kind == sqlparse.Punct && t.Text == text
}

func isAny(t sqlparse.Token, texts ...string) bool {
	return slices.ContainsFunc(texts, func(s string) bool { return is(t, s) })
}

// sees reports whether the next tokens are these.
func (p *parser) sees(texts ...string) bool {
	for n, s := range texts {
		if !is(p.at(n), s) {
			return false
		}
	}
	return true
}

// take takes the next tokens if they are these.
func (p *parser) take(texts ...string) bool {
	if !p.sees(texts...) {
		return false
	}
	p.i += len(texts)
	return true
}

// expect takes these tokens or fails.
func (p *parser) expect(texts ...string) error {
	for _, s := range texts {
		if !p.take(s) {
			return p.unexpected("ожидалось " + s)
		}
	}
	return nil
}

// unexpected is an error at the next token.
func (p *parser) unexpected(want string) error {
	t := p.at(0)
	found := "конец текста"
	if !p.eof() {
		found = "«" + shortened(t.Text) + "»"
	}
	return &Error{Offset: t.Start, Msg: fmt.Sprintf("%s, а здесь %s", want, found)}
}

func shortened(s string) string {
	const limit = 30
	if r := []rune(s); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}

// nest guards recursion; the caller defers the result.
func (p *parser) nest() (leave func(), err error) {
	if p.depth >= maxDepth {
		return nil, &Error{Offset: p.start(), Msg: "слишком глубокая вложенность"}
	}
	p.depth++
	return func() { p.depth-- }, nil
}

// ident takes one name, without a colon or a qualifier.
func (p *parser) ident(want string) (Name, error) {
	t := p.at(0)
	name, ok := t.Name()
	if !ok {
		return Name{}, p.unexpected("ожидалось " + want)
	}
	p.i++
	return Name{Span: Span{t.Start, t.End}, Name: name}, nil
}

// name takes name or qualifier.name.
func (p *parser) name(want string) (Name, error) {
	n, err := p.ident(want)
	if err != nil || !p.take(".") {
		return n, err
	}
	second, err := p.ident(want)
	if err != nil {
		return Name{}, err
	}
	return Name{Span: Span{n.Start, second.End}, Qualifier: n.Name, Name: second.Name}, nil
}

// variable takes a variable that receives a value: NAME, :NAME, NEW.NAME.
func (p *parser) variable() (Name, error) {
	const want = "имя переменной"
	t := p.at(0)
	if t.Kind != sqlparse.NamedParam {
		p.take(":") // before a quoted name
		n, err := p.name(want)
		n.Start = t.Start
		return n, err
	}
	p.i++
	n := Name{Span: Span{t.Start, t.End}, Name: strings.ToUpper(t.Text[1:])}
	if !p.take(".") {
		return n, nil
	}
	field, err := p.ident(want)
	return Name{Span: Span{t.Start, field.End}, Qualifier: n.Name, Name: field.Name}, err
}

// splitColon turns the token :NAME ahead into ":" and "NAME".
func (p *parser) splitColon() {
	t := p.at(0)
	if t.Kind != sqlparse.NamedParam {
		return
	}
	colon := sqlparse.Token{Kind: sqlparse.Punct, Text: ":", Start: t.Start, End: t.Start + 1}
	word := sqlparse.Token{Kind: sqlparse.Ident, Text: t.Text[1:], Start: t.Start + 1, End: t.End}
	p.toks = slices.Replace(p.toks, p.i, p.i+1, colon, word)
}

// variables takes a list of receiving variables.
func (p *parser) variables() ([]Name, error) {
	var out []Name
	for {
		n, err := p.variable()
		if err != nil {
			return nil, err
		}
		out = append(out, n)
		if !p.take(",") {
			return out, nil
		}
	}
}

// into takes INTO and its variables, if they are next.
func (p *parser) into() ([]Name, error) {
	if !p.take("INTO") {
		return nil, nil
	}
	return p.variables()
}

// stop tells scan that the next token is past the end of the span.
type stop func() bool

// before stops at any of these keywords or punctuation.
func (p *parser) before(texts ...string) stop {
	return func() bool { return isAny(p.at(0), texts...) }
}

// foreign are reserved words with no place in an expression or a query: the
// text has lost its end somewhere. END closes CASE and is checked apart.
var foreign = []string{"BEGIN", "DECLARE", "DO", "IF", "WHILE", ";"}

// scan takes an expression, a query or a type up to stop, which is asked
// outside parentheses and CASE only. What is inside is left to the server.
func (p *parser) scan(want string, stop stop) (Span, error) {
	start, first := p.start(), p.i
	var open []string // what closes the open parentheses and CASE
	for {
		t := p.at(0)
		if len(open) == 0 && stop() {
			break
		}
		if p.eof() || isAny(t, foreign...) {
			return Span{}, p.unexpected(want + ": не видно конца")
		}
		switch {
		case is(t, "("):
			open = append(open, ")")
		case is(t, "["):
			open = append(open, "]")
		case t.Is("CASE"):
			open = append(open, "END")
		case isAny(t, ")", "]", "END"):
			if len(open) == 0 || !is(t, open[len(open)-1]) {
				return Span{}, p.unexpected(want + ": скобки или CASE не сходятся")
			}
			open = open[:len(open)-1]
		}
		p.i++
	}
	if p.i == first {
		return Span{}, p.unexpected("ожидалось: " + want)
	}
	return p.from(start), nil
}

// list takes expressions separated by commas up to stop.
func (p *parser) list(stop stop) ([]Span, error) {
	var out []Span
	for {
		s, err := p.scan("выражение", func() bool { return is(p.at(0), ",") || stop() })
		if err != nil {
			return nil, err
		}
		out = append(out, s)
		if !p.take(",") {
			return out, nil
		}
	}
}

// parenthesized takes (a, b); the list may be empty.
func (p *parser) parenthesized() ([]Span, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	if p.take(")") {
		return nil, nil
	}
	out, err := p.list(p.before(")"))
	if err != nil {
		return nil, err
	}
	return out, p.expect(")")
}

// condition takes (cond) and returns what is inside.
func (p *parser) condition() (Span, error) {
	if err := p.expect("("); err != nil {
		return Span{}, err
	}
	s, err := p.scan("условие", p.before(")"))
	if err != nil {
		return Span{}, err
	}
	return s, p.expect(")")
}

// afterParens returns the token after the group that starts with the "("
// ahead; a zero Token if the group has no end.
func (p *parser) afterParens() sqlparse.Token {
	depth := 0
	for n := 0; p.i+n < len(p.toks); n++ {
		switch t := p.at(n); {
		case is(t, "("):
			depth++
		case is(t, ")"):
			depth--
			if depth == 0 {
				return p.at(n + 1)
			}
		}
	}
	return sqlparse.Token{}
}

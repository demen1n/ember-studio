package stepper

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// A query over the rows of one procedure is run row by row: the debugger goes
// through the procedure, and at every SUSPEND the server gets the query with
// the row in place of the procedure. The body of the loop runs then, and the
// procedure goes on. That is the order in which the server does it.

var errManyRows = errors.New("multiple rows in singleton select")

// rowSource is the procedure a query reads.
type rowSource struct {
	psql.Span // of the call with its alias
	name      psql.Name
	args      []psql.Span
	alias     string
	// plain tells that every row can be taken alone: nothing sorts, joins or
	// counts them.
	plain bool
	bare  bool // without parentheses: a table goes before a procedure
}

// whole are the words of a query that needs all the rows at once.
var whole = []string{
	"ORDER", "GROUP", "HAVING", "UNION", "ROWS", "OFFSET", "FETCH", "PLAN", "WINDOW", "WITH", "OPTIMIZE", "FOR",
	"JOIN", "INNER", "LEFT", "RIGHT", "FULL", "CROSS", "NATURAL",
}

// aggregates are the functions of many rows, OVER is for those of a window.
var aggregates = []string{
	"COUNT", "SUM", "MIN", "MAX", "AVG", "LIST", "OVER", "STDDEV_POP", "STDDEV_SAMP", "VAR_POP", "VAR_SAMP",
	"COVAR_POP", "COVAR_SAMP", "CORR", "ANY_VALUE",
}

// querySource finds what the first FROM of a query reads, nil if that is no name.
func querySource(src string, q psql.Span) *rowSource {
	toks := significant(q.Of(src))
	from := topLevel(toks, "FROM")
	if from < 0 || !toks[0].Is("SELECT") {
		return nil
	}
	s := &rowSource{}
	i := s.named(toks, from+1)
	if i < 0 {
		return nil
	}
	s.bare = i >= len(toks) || toks[i].Text != "("
	if !s.bare {
		i = matching(toks, i) + 1
	}
	s.Span = psql.Span{Start: q.Start + toks[from+1].Start, End: q.Start + toks[i-1].End}
	s.name.Span = s.Span
	if !s.bare {
		all := sites(src, s.Span)
		if len(all) == 0 {
			return nil
		}
		s.args = all[len(all)-1].args // the call itself is after those in it
	}
	if n := aliasAt(toks, i); n > i {
		s.alias, s.End = toks[n-1].Text, q.Start+toks[n-1].End
		i = n
	}
	s.plain = isPlain(toks, from) && (i >= len(toks) || toks[i].Is("WHERE"))
	return s
}

// named takes the name at i and returns what follows it, -1 without a name.
func (s *rowSource) named(toks []sqlparse.Token, i int) int {
	if i >= len(toks) {
		return -1
	}
	name, ok := toks[i].Name()
	if !ok {
		return -1
	}
	s.name.Name, s.alias = name, toks[i].Text
	if i+2 < len(toks) && toks[i+1].Text == "." {
		i += 2
		s.name.Qualifier, s.alias = name, toks[i].Text
		s.name.Name, _ = toks[i].Name()
	}
	return i + 1
}

// aliasAt returns what follows the alias at i, i itself if there is none.
func aliasAt(toks []sqlparse.Token, i int) int {
	n := i
	if n < len(toks) && toks[n].Is("AS") {
		n++
	}
	if n >= len(toks) || toks[n].Is("WHERE") || slices.ContainsFunc(whole, toks[n].Is) {
		return i
	}
	if _, ok := toks[n].Name(); !ok {
		return i
	}
	return n + 1
}

func isPlain(toks []sqlparse.Token, from int) bool {
	if toks[1].Is("DISTINCT") || toks[1].Is("FIRST") || toks[1].Is("SKIP") {
		return false
	}
	if slices.ContainsFunc(whole, func(w string) bool { return topLevel(toks[from:], w) >= 0 }) {
		return false
	}
	return !slices.ContainsFunc(toks[1:], func(t sqlparse.Token) bool {
		// A query within that does not depend on the row runs once for all.
		return t.Is("SELECT") || slices.ContainsFunc(aggregates, t.Is)
	})
}

// topLevel finds a word outside of parentheses, -1 if there is none.
func topLevel(toks []sqlparse.Token, word string) int {
	depth := 0
	for i, t := range toks {
		switch {
		case t.Text == "(":
			depth++
		case t.Text == ")":
			depth--
		case depth == 0 && t.Is(word):
			return i
		}
	}
	return -1
}

// matching is the parenthesis that closes the one at i.
func matching(toks []sqlparse.Token, i int) int {
	depth := 0
	for j := i; j < len(toks); j++ {
		switch toks[j].Text {
		case "(":
			depth++
		case ")":
			depth--
		}
		if depth == 0 {
			return j
		}
	}
	return len(toks) - 1
}

// query is the query of a statement whose rows the debugger may take one by
// one.
func queryOf(st psql.Statement) (psql.Span, bool) {
	switch st := st.(type) {
	case *psql.ForSelect:
		return st.Query, true
	case *psql.SQL:
		return st.Query, st.Verb == "SELECT" && len(st.Into) > 0
	}
	return psql.Span{}, false
}

// cursorCall finds the procedure the query of the current statement reads.
func (m *machine) cursorCall() (_ *call, why string) {
	q, ok := queryOf(m.cur)
	if !ok {
		return nil, ""
	}
	s := querySource(m.src, q)
	if s == nil || s.bare && s.name.Qualifier == "" && m.sources.isTable(s.name.Name) {
		return nil, ""
	}
	to, why := m.sources.resolve(m.scope, psql.Procedure, s.name)
	if to == nil {
		return nil, why
	}
	if !m.suspends(to.routine.Body) {
		return nil, "" // the server refuses such a query
	}
	if m.looping(m.cur) {
		if m.stack[len(m.stack)-1].reader != nil {
			return nil, "" // on with it
		}
		return nil, "Цикл уже читает строки на сервере. Зайти в процедуру можно только при входе в цикл."
	}
	if !s.plain {
		return nil, fmt.Sprintf("Запрос не просто перебирает строки %s: он их сортирует, соединяет, считает или содержит вложенный запрос. Такой целиком выполняет сервер.", to.name)
	}
	return &call{callee: to, args: s.args, rows: s}, ""
}

// readsProcedure tells that a loop takes rows of a procedure.
func (m *machine) readsProcedure(st psql.Statement) bool {
	q, ok := queryOf(st)
	if !ok {
		return false
	}
	s := querySource(m.src, q)
	if s == nil || s.bare && s.name.Qualifier == "" && m.sources.isTable(s.name.Name) {
		return false
	}
	to, why := m.sources.resolve(m.scope, psql.Procedure, s.name)
	return to != nil || why != ""
}

func (l *sources) isTable(name string) bool { return l.lib != nil && l.lib.HasRelation(name) }

// read starts to read a procedure for the current statement of the caller.
func (f *frame) read(reader *frame) {
	l := &level{loop: f.cur, reader: reader}
	if st, ok := f.cur.(*psql.ForSelect); ok {
		l.label = st.Label
	}
	f.stack = append(f.stack, l)
}

// resume goes on with the procedure whose rows the current loop reads.
func (m *machine) resume(reader *frame) {
	m.callers = append(m.callers, m.frame)
	m.frame = reader
}

// yield gives the row of a SUSPEND to the query. When the query has no use for
// it, the procedure goes on at once.
func (m *machine) yield(ctx context.Context) error {
	reader := m.frame
	m.leaveCall()
	found, err := m.filter(ctx, reader)
	if err != nil {
		m.resume(reader)
		return err
	}
	l := m.stack[len(m.stack)-1]
	_, loop := m.cur.(*psql.ForSelect)
	if found && !loop && l.found > 0 {
		m.resume(reader)
		return errManyRows
	}
	reader.advance()
	if found {
		l.found++
		m.fetched()
	}
	if st, ok := m.cur.(*psql.ForSelect); ok && found {
		m.enter(st.Body)
		return nil
	}
	m.resume(reader)
	return nil
}

// fetched counts a row of a query in ROW_COUNT. After an INSERT, UPDATE or
// DELETE that stays with the rows changed.
func (f *frame) fetched() {
	if !f.wrote {
		f.rowCount++
	}
}

// filter runs the query of the current statement for one row.
func (m *machine) filter(ctx context.Context, reader *frame) (found bool, err error) {
	q, _ := queryOf(m.cur)
	s := querySource(m.src, q)
	outs := reader.role(RoleOut)
	columns := make([]string, 0, len(outs))
	temps := make([]*variable, 0, len(outs))
	for i, v := range outs {
		t := v.copyAs(fmt.Sprintf("DBG$A%d", i))
		temps = append(temps, t)
		columns = append(columns, ":"+t.sql+" AS "+v.sql)
	}
	into := make([]string, 0, len(targets(m.cur)))
	for _, n := range targets(m.cur) {
		into = append(into, ":"+strings.TrimPrefix(n.Of(m.src), ":"))
	}
	code := "FOR " + m.src[q.Start:s.Start] +
		"(SELECT " + strings.Join(columns, ", ") + " FROM RDB$DATABASE) " + s.alias +
		m.src[s.End:q.End] + "\n"
	if len(into) > 0 {
		code += "INTO " + strings.Join(into, ", ")
	} else {
		code += "AS CURSOR DBG$CURSOR"
	}
	b, err := m.block(code+" DO", targets(m.cur))
	if err != nil {
		return false, err
	}
	b.loop, b.counts = true, true
	for _, t := range temps {
		b.read(t)
	}
	rs, err := m.open(ctx, b)
	if err != nil {
		return false, err
	}
	defer rs.close()
	row, err := rs.next(ctx)
	if err != nil || row == nil {
		return false, err
	}
	if _, err := rs.next(ctx); err != nil {
		return false, err
	}
	count := m.rowCount
	m.take(b, row, rs.types())
	m.rowCount = count
	return true, nil
}

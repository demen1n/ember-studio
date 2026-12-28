package stepper

import (
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Names of the block that no procedure should have.
const (
	inName    = "DBG$I" // the value a variable comes with
	outName   = "DBG$O" // the value it leaves with
	checkName = "DBG$C" // where that is checked against the type first
	rowCount  = "DBG$ROW_COUNT"
	condition = "DBG$TRUE"
	filler    = "DBG$FILLER" // of a row that only keeps the server back
	turnCount = "DBG$N"
)

// fillers is how many empty rows go between two rows of a live loop. The
// driver asks for 400 rows at a time and the server prepares as many more;
// with fewer fillers it would read the next row before the body has run.
const fillers = 800

// block is an EXECUTE BLOCK that runs a piece of the source.
type block struct {
	// code is the piece; empty to only check the values of assigns.
	code string
	// loop tells that code is the head of a FOR: every row of it comes back.
	loop bool
	// live keeps the server from reading the next row of a loop ahead: rows
	// with a filler of 1 follow each one.
	live bool
	// cond makes code a condition; its value comes back first, 1 or 0.
	cond bool
	// whole tells that code is many statements, with a ROW_COUNT of their own.
	whole bool
	// reads are the variables code may use, assigns those it assigns, and
	// touches those it might change on the way, such as a local subroutine.
	reads, assigns, touches []*variable
	// routines are the declarations of the local subroutines it may call.
	routines []string
	// headers declare some of them ahead: the server wants those before the
	// variables.
	headers []string
	rows    int64 // ROW_COUNT so far
	// counts tells that code changes ROW_COUNT, which comes back last.
	counts bool
	// keepsNull tells that an assigned variable may stay as it was: a SELECT
	// INTO that finds nothing. A NOT NULL one without a value yet is fine then.
	keepsNull bool
}

// returned are the variables that come back, in the order of the columns.
func (b *block) returned() []*variable {
	return append(slices.Clone(b.assigns), b.touches...)
}

// parts are what a block is put together from.
type parts struct {
	in, out, declare, load, store []string
	args                          []any
}

// text returns the statement and its parameters.
func (b *block) text() (string, []any) {
	p := &parts{}
	code := b.input(p)
	b.output(p)

	var s strings.Builder
	line := func(lines ...string) {
		for _, l := range lines {
			s.WriteString(l + "\n")
		}
	}
	s.WriteString("EXECUTE BLOCK ")
	if len(p.in) > 0 {
		line("(" + strings.Join(p.in, ", ") + ")")
	}
	line("RETURNS ("+strings.Join(p.out, ", ")+")", "AS")
	line(b.headers...)
	line(p.declare...)
	line(b.routines...)
	line("BEGIN")
	line(p.load...)
	line(code)
	if b.loop {
		line("BEGIN")
	}
	line(p.store...)
	line("SUSPEND;")
	if b.live {
		line(b.fill()...)
	}
	if b.loop {
		line("END")
	}
	s.WriteString("END")
	return s.String(), p.args
}

// input passes the variables in and returns the code that uses them.
func (b *block) input(p *parts) (code string) {
	code = b.code
	if !b.whole {
		var uses bool
		if code, uses = withRowCount(code); uses {
			p.in = append(p.in, rowCount+"_IN BIGINT = ?")
			p.args = append(p.args, b.rows)
		}
	}
	vars := slices.Clone(b.reads)
	for _, v := range b.returned() {
		if !slices.Contains(vars, v) {
			vars = append(vars, v)
		}
	}
	for i, v := range vars {
		p.in = append(p.in, fmt.Sprintf("%s%d %s = ?", inName, i, v.plain))
		p.args = append(p.args, v.value)
		p.declare = append(p.declare, fmt.Sprintf("DECLARE %s %s;", v.sql, v.plain))
		p.load = append(p.load, fmt.Sprintf("%s = :%s%d;", v.sql, inName, i))
	}
	if b.cond {
		return "IF (" + code + "\n) THEN " + condition + " = 1; ELSE " + condition + " = 0;"
	}
	return code
}

// output passes the variables back.
func (b *block) output(p *parts) {
	if b.cond {
		p.out = append(p.out, condition+" SMALLINT")
	}
	if b.counts { // first: what follows may change it
		p.store = append(p.store, rowCount+" = ROW_COUNT;")
	}
	for i, v := range b.returned() {
		p.out = append(p.out, fmt.Sprintf("%s%d %s", outName, i, v.plain))
		if i < len(b.assigns) {
			p.declare = append(p.declare, fmt.Sprintf("DECLARE %s%d %s;", checkName, i, v.full))
			check := fmt.Sprintf("%s%d = %s;", checkName, i, v.sql)
			if b.keepsNull && v.value == nil {
				check = fmt.Sprintf("IF (%s IS NOT NULL OR ROW_COUNT > 0) THEN %s", v.sql, check)
			}
			p.store = append(p.store, check)
		}
		p.store = append(p.store, fmt.Sprintf("%s%d = %s;", outName, i, v.sql))
	}
	if b.counts || len(p.out) == 0 { // a block without columns gives no rows
		p.out = append(p.out, rowCount+" BIGINT")
	}
	if b.live {
		p.out = append(p.out, filler+" SMALLINT")
		p.declare = append(p.declare, "DECLARE "+turnCount+" INTEGER;")
	}
}

// fill returns the code of the fillers after a row, empty but for their mark.
func (b *block) fill() []string {
	var out []string
	for i := range b.returned() {
		out = append(out, fmt.Sprintf("%s%d = NULL;", outName, i))
	}
	return append(out,
		filler+" = 1;",
		turnCount+" = 0;",
		fmt.Sprintf("WHILE (%[1]s < %[2]d) DO BEGIN %[1]s = %[1]s + 1; SUSPEND; END", turnCount, fillers),
		filler+" = NULL;")
}

// withRowCount puts the ROW_COUNT of the procedure in place of that of the
// block, which has run nothing yet.
func withRowCount(code string) (_ string, found bool) {
	var out strings.Builder
	for _, t := range sqlparse.Lex(code) {
		if t.Is("ROW_COUNT") {
			out.WriteString(":" + rowCount + "_IN")
			found = true
			continue
		}
		out.WriteString(t.Text)
	}
	return out.String(), found
}

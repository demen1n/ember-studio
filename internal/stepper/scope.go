package stepper

import (
	"slices"

	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// scope are the names a routine declares.
type scope struct {
	src         string
	vars        []*variable // parameters, then local variables
	cursors     []string
	subroutines []string
	// bodies are the declarations of the subroutines, forward ones included.
	bodies []string
}

func newScope(src string, r *psql.Routine) *scope {
	s := &scope{src: src}
	for _, v := range r.In {
		s.vars = append(s.vars, newVariable(src, RoleIn, v))
	}
	for _, v := range r.Out {
		s.vars = append(s.vars, newVariable(src, RoleOut, v))
	}
	for _, d := range r.Declarations {
		switch d := d.(type) {
		case *psql.Variable:
			s.vars = append(s.vars, newVariable(src, RoleLocal, d))
		case *psql.Cursor:
			s.cursors = append(s.cursors, d.Name.Name)
		case *psql.Routine:
			s.subroutines = append(s.subroutines, d.Name.Name)
			body := d.Of(src)
			if d.Body == nil && body[len(body)-1] != ';' {
				body += ";"
			}
			s.bodies = append(s.bodies, body)
		}
	}
	walk(r.Body, func(st psql.Statement) {
		if f, ok := st.(*psql.ForSelect); ok && f.Cursor.Name != "" {
			s.cursors = append(s.cursors, f.Cursor.Name)
		}
	})
	return s
}

// mentioned are the variables whose names stand in a text. Some of them may
// be columns there: that does no harm.
func (s *scope) mentioned(text string) []*variable {
	names := map[string]bool{}
	for _, t := range significant(text) {
		names[nameOf(t)] = true
	}
	var out []*variable
	for _, v := range s.vars {
		if names[v.name] {
			out = append(out, v)
		}
	}
	return out
}

// named are the variables that names stand for.
func (s *scope) named(names []psql.Name) []*variable {
	var out []*variable
	for _, n := range names {
		for _, v := range s.vars {
			if v.name == n.Name && n.Qualifier == "" && !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
	}
	return out
}

// block prepares a piece of the source to run; targets are what it assigns.
func (s *scope) block(code string, targets []psql.Name) *block {
	b := &block{code: code, reads: s.mentioned(code), assigns: s.named(targets)}
	if !s.callsSubroutine(code) {
		return b
	}
	// All of them: they may call each other, and since Firebird 5 use and
	// change the variables of the routine.
	b.routines = s.bodies
	for _, body := range s.bodies {
		for _, v := range s.mentioned(body) {
			if !slices.Contains(b.reads, v) {
				b.reads = append(b.reads, v)
			}
			b.touch(v)
		}
	}
	return b
}

// touch has a variable come back without the checks of an assignment.
func (b *block) touch(v *variable) {
	if !slices.Contains(b.assigns, v) && !slices.Contains(b.touches, v) {
		b.touches = append(b.touches, v)
	}
}

func (s *scope) callsSubroutine(text string) bool {
	return slices.ContainsFunc(significant(text), func(t sqlparse.Token) bool {
		return slices.Contains(s.subroutines, nameOf(t))
	})
}

// cursorIn returns the cursor that a text reads a column of, or whose row it
// changes: C.ID, WHERE CURRENT OF C. A table alias of the same name is none.
func (s *scope) cursorIn(text string) string {
	toks := significant(text)
	found := ""
	for i, t := range toks {
		name := nameOf(t)
		if name == "" || !slices.Contains(s.cursors, name) {
			continue
		}
		switch {
		case i > 0 && toks[i-1].Is("OF"):
			return name
		case i > 0 && toks[i-1].Text == ".": // a column
		case i+1 < len(toks) && toks[i+1].Text == ".":
			found = name
		default: // FROM T C
			return ""
		}
	}
	return found
}

// suspends finds a SUSPEND in the body of a loop.
func (s *scope) suspends(body psql.Statement) bool {
	found := false
	walk(body, func(st psql.Statement) {
		_, ok := st.(*psql.Suspend)
		found = found || ok
	})
	return found
}

// walk visits the statements of a tree but those of handlers.
func walk(st psql.Statement, visit func(psql.Statement)) {
	if st == nil {
		return
	}
	visit(st)
	switch st := st.(type) {
	case *psql.Block:
		for _, s := range st.Statements {
			walk(s, visit)
		}
	case *psql.If:
		walk(st.Then, visit)
		walk(st.Else, visit)
	case *psql.While:
		walk(st.Body, visit)
	case *psql.ForSelect:
		walk(st.Body, visit)
	case *psql.ForExecute:
		walk(st.Body, visit)
	case *psql.Autonomous:
		walk(st.Body, visit)
	}
}

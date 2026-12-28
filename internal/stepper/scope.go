package stepper

import (
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// scope are the names a routine declares.
type scope struct {
	src     string
	unit    *unit
	outer   *scope      // of a local subroutine: what is around it
	vars    []*variable // parameters, then local variables
	cursors []string
	// subs are the local subroutines, declarations without a body included.
	subs []*psql.Routine
}

func newScope(u *unit, r *psql.Routine, outer *scope) *scope {
	src := u.src
	s := &scope{src: src, unit: u, outer: outer}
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
			s.subs = append(s.subs, d)
		}
	}
	if r.Body == nil {
		return s
	}
	walk(r.Body, func(st psql.Statement) {
		if f, ok := st.(*psql.ForSelect); ok && f.Cursor.Name != "" {
			s.cursors = append(s.cursors, f.Cursor.Name)
		}
	})
	return s
}

// home is the scope that declares the local subroutines.
func (s *scope) home() *scope {
	if s.outer != nil {
		return s.outer
	}
	return s
}

// visible are the variables of the scope and those around it that it does not
// hide. Since Firebird 5 a subroutine may use them.
func (s *scope) visible() []*variable {
	out := slices.Clone(s.vars)
	if s.outer == nil {
		return out
	}
	for _, v := range s.outer.vars {
		if !slices.ContainsFunc(s.vars, func(own *variable) bool { return own.name == v.name }) {
			out = append(out, v)
		}
	}
	return out
}

// mentioned are the variables whose names stand in a text. Some of them may
// be columns there: that does no harm.
func (s *scope) mentioned(text string) []*variable {
	names := map[string]bool{}
	for _, t := range significant(text) {
		names[nameOf(t)] = true
	}
	var out []*variable
	for _, v := range s.visible() {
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
		for _, v := range s.visible() {
			if v.name == n.Name && n.Qualifier == "" && !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
	}
	return out
}

// block prepares a piece of the source to run; targets are what it assigns.
func (s *scope) block(code string, targets []psql.Name) (*block, error) {
	home := s.home()
	local := func(k psql.Kind, name string) bool { return home.local(k, name) != nil }
	code, need := s.unit.pack.adapt(code, local)
	b := &block{code: code, reads: s.mentioned(code), assigns: s.named(targets)}
	if home.callsSubroutine(code) {
		// All of them: they may call each other, and since Firebird 5 use and
		// change the variables of the routine.
		for _, r := range home.subs {
			for _, v := range home.reached(r) {
				b.read(v)
				b.touch(v)
			}
			body, more := s.unit.pack.adapt(r.Of(s.src), local)
			need = append(need, more...)
			if r.Body == nil {
				b.headers = append(b.headers, strings.TrimSuffix(body, ";")+";")
				continue
			}
			b.routines = append(b.routines, body)
		}
	}
	if len(need) > 0 {
		headers, bodies, err := s.unit.pack.embed(need)
		if err != nil {
			return nil, err
		}
		b.headers = append(b.headers, headers...)
		b.routines = append(b.routines, bodies...)
	}
	return b, b.clash()
}

// reached are the variables around a subroutine that its text may use.
func (s *scope) reached(r *psql.Routine) []*variable {
	inner := newScope(s.unit, r, nil)
	return slices.DeleteFunc(s.mentioned(r.Of(s.src)), func(v *variable) bool {
		return slices.ContainsFunc(inner.vars, func(own *variable) bool { return own.name == v.name })
	})
}

func (b *block) read(v *variable) {
	if !slices.Contains(b.reads, v) {
		b.reads = append(b.reads, v)
	}
}

// clash finds two variables of one name: a subroutine has one, and calls
// another that uses the one around them. A block has place for one only.
func (b *block) clash() error {
	seen := map[string]*variable{}
	for _, v := range slices.Concat(b.reads, b.returned()) {
		if old := seen[v.name]; old != nil && old != v {
			return &refused{fmt.Sprintf("Здесь нужны сразу две переменные %s, подпрограммы и внешняя: целиком отладчик оператор выполнить не может.", v.name)}
		}
		seen[v.name] = v
	}
	return nil
}

// touch has a variable come back without the checks of an assignment.
func (b *block) touch(v *variable) {
	if !slices.Contains(b.assigns, v) && !slices.Contains(b.touches, v) {
		b.touches = append(b.touches, v)
	}
}

func (s *scope) callsSubroutine(text string) bool {
	return slices.ContainsFunc(significant(text), func(t sqlparse.Token) bool {
		name := nameOf(t)
		return slices.ContainsFunc(s.subs, func(r *psql.Routine) bool { return r.Name.Name == name })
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

package stepper

import (
	"fmt"
	"slices"

	"github.com/demen1n/ember-studio/internal/psql"
)

// Library gives the sources of stored routines to step into. They are empty
// for one that does not exist.
type Library interface {
	// Routine returns the CREATE of a procedure or a function.
	Routine(kind psql.Kind, name string) (string, error)
	Package(name string) (header, body string, err error)
	// HasRelation tells that there is a table or a view of this name.
	HasRelation(name string) bool
}

// unit is one parsed source.
type unit struct {
	id       string // empty for the program itself
	src      string
	routines []*psql.Routine
	pack     *pack // of a package body
}

// pack is a package: what its body may call without naming the package.
type pack struct {
	name   string // in upper case unless quoted
	sql    string // as the source has it
	header *unit
	body   *unit
	// table tells that a name stands for a table or a view.
	table func(string) bool
	// ahead tells that the server takes declarations of subroutines without
	// a body.
	ahead bool
}

func parseUnit(id, src string) (*unit, *psql.Unit, error) {
	u, err := psql.Parse(src)
	if err != nil {
		return nil, nil, err
	}
	return &unit{id: id, src: src, routines: u.Routines}, u, nil
}

// find returns a routine: with its body, or only a declaration of it.
func (u *unit) find(kind psql.Kind, name string, body bool) *psql.Routine {
	for _, r := range u.routines {
		if r.Kind == kind && r.Name.Name == name && body == (r.Body != nil || !r.External.Empty()) {
			return r
		}
	}
	return nil
}

func (p *pack) has(kind psql.Kind, name string) bool {
	return p.public(kind, name) || p.private(kind, name)
}

func (p *pack) public(kind psql.Kind, name string) bool {
	return p.header.find(kind, name, false) != nil
}

func (p *pack) private(kind psql.Kind, name string) bool {
	return !p.public(kind, name) && (p.body.find(kind, name, true) != nil || p.body.find(kind, name, false) != nil)
}

// lines are where a breakpoint may stand in a unit.
func (u *unit) lines() []int {
	var out []int
	for _, r := range u.routines {
		if r.Body == nil {
			continue
		}
		s := newScope(u, r, nil)
		out = append(out, s.lines(r.Body)...)
		for _, sub := range s.subs {
			if sub.Body != nil {
				out = append(out, s.lines(sub.Body)...)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// callee is a routine to step into.
type callee struct {
	unit    *unit
	routine *psql.Routine
	outer   *scope // of a local subroutine
	name    string
	// defaults are those of a declaration apart from the body.
	defaults []string
}

// sources are the units read so far.
type sources struct {
	lib   Library // may be nil
	major int     // version of the server
	units map[string]*unit
	packs map[string]*pack
	fails map[string]string // why there is no unit; empty if no such routine
}

func newSources(lib Library, major int, p *Program) *sources {
	l := &sources{lib: lib, major: major, units: map[string]*unit{"": p.unit}, packs: map[string]*pack{}, fails: map[string]string{}}
	switch pk := p.unit.pack; {
	case pk != nil:
		l.complete(pk)
		l.units[unitID(psql.PackageBody, pk.name)] = p.unit
	case !p.IsBlock():
		l.units[unitID(p.routine.Kind, p.routine.Name.Name)] = p.unit
	}
	return l
}

func unitID(kind psql.Kind, name string) string {
	switch kind {
	case psql.Function:
		return "FUNCTION " + name
	case psql.PackageBody:
		return "PACKAGE BODY " + name
	default:
		return "PROCEDURE " + name
	}
}

// load reads a unit once. Without one, why tells the reason, or is empty when
// the database has nothing of this name.
func (l *sources) load(id string, read func() (*unit, error)) (u *unit, why string) {
	if u, ok := l.units[id]; ok {
		return u, ""
	}
	if why, ok := l.fails[id]; ok || l.lib == nil {
		return nil, why
	}
	u, err := read()
	switch {
	case err != nil:
		l.fails[id] = fmt.Sprintf("Зайти в %s нельзя: %v.", id, err)
	case u == nil:
		l.fails[id] = ""
	default:
		l.units[id] = u
	}
	return u, l.fails[id]
}

func (l *sources) standalone(kind psql.Kind, name string) (*callee, string) {
	id := unitID(kind, name)
	u, why := l.load(id, func() (*unit, error) {
		src, err := l.lib.Routine(kind, name)
		if err != nil || src == "" {
			return nil, err
		}
		u, _, err := parseUnit(id, src)
		return u, err
	})
	if u == nil {
		return nil, why
	}
	return bodyOf(&callee{unit: u, routine: u.routines[0], name: name})
}

func (l *sources) pack(name string) (*pack, string) {
	id := unitID(psql.PackageBody, name)
	u, why := l.load(id, func() (*unit, error) {
		header, body, err := l.lib.Package(name)
		if err != nil || header == "" {
			return nil, err
		}
		b, err := parsePack(id, header, body)
		if err == nil {
			l.complete(b.pack)
		}
		return b, err
	})
	if u == nil {
		return nil, why
	}
	return u.pack, ""
}

func parsePack(id, header, body string) (*unit, error) {
	h, parsed, err := parseUnit("", header)
	if err != nil {
		return nil, placed(header, err)
	}
	b, _, err := parseUnit(id, body)
	if err != nil {
		return nil, placed(body, err)
	}
	b.pack = &pack{name: parsed.Name.Name, sql: parsed.Name.Of(header), header: h, body: b}
	return b, nil
}

// complete tells a package about the database it is in.
func (l *sources) complete(p *pack) {
	p.table, p.ahead = l.isTable, l.major > 3
}

// member finds a routine of a package.
func (p *pack) member(kind psql.Kind, name string) (*callee, string) {
	if !p.has(kind, name) {
		return nil, ""
	}
	r := p.body.find(kind, name, true)
	if r == nil {
		return nil, fmt.Sprintf("Зайти в %s.%s нельзя: в базе нет текста тела пакета.", p.name, name)
	}
	c := &callee{unit: p.body, routine: r, name: p.name + "." + name}
	if d := p.header.find(kind, name, false); d != nil {
		c.defaults = defaultsOf(p.header.src, d)
	} else if d := p.body.find(kind, name, false); d != nil {
		c.defaults = defaultsOf(p.body.src, d)
	}
	return bodyOf(c)
}

func bodyOf(c *callee) (*callee, string) {
	if c.routine.Body == nil {
		return nil, fmt.Sprintf("Зайти в %s нельзя: тело не на PSQL.", c.name)
	}
	return c, ""
}

func defaultsOf(src string, r *psql.Routine) []string {
	out := make([]string, 0, len(r.In))
	for _, in := range r.In {
		out = append(out, in.Default.Of(src))
	}
	return out
}

// resolve finds the routine a name in s stands for, as the server does: a
// local subroutine, one of the same package, then a stored one. With none, why
// tells what keeps the debugger out; empty when it is no routine at all.
func (l *sources) resolve(s *scope, kind psql.Kind, n psql.Name) (c *callee, why string) {
	if n.Qualifier != "" {
		p := s.unit.pack
		if p == nil || p.name != n.Qualifier {
			if p, why = l.pack(n.Qualifier); p == nil {
				return nil, why
			}
		}
		return p.member(kind, n.Name)
	}
	if c := s.home().local(kind, n.Name); c != nil {
		return c, ""
	}
	if p := s.unit.pack; p != nil && p.has(kind, n.Name) {
		return p.member(kind, n.Name)
	}
	return l.standalone(kind, n.Name)
}

// local finds a subroutine of the scope.
func (s *scope) local(kind psql.Kind, name string) *callee {
	var c *callee
	var defaults []string
	for _, r := range s.subs {
		if r.Kind != kind || r.Name.Name != name {
			continue
		}
		if r.Body == nil {
			defaults = defaultsOf(s.src, r)
			continue
		}
		c = &callee{unit: s.unit, routine: r, outer: s, name: name}
	}
	if c != nil {
		c.defaults = defaults
	}
	return c
}

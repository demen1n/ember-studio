package stepper

import (
	"errors"
	"fmt"

	"github.com/demen1n/ember-studio/internal/psql"
)

// Program is a routine or an EXECUTE BLOCK ready to be debugged.
type Program struct {
	*callee
	src string
}

// resultName is what the value of a function is called.
const resultName = "RETURN"

// Load parses the source of a procedure, a function or an EXECUTE BLOCK.
func Load(src string) (*Program, error) {
	un, u, err := parseUnit("", src)
	if err != nil {
		return nil, placed(src, err)
	}
	switch u.Kind {
	case psql.Procedure, psql.Function, psql.ExecuteBlock:
	default:
		return nil, errKind
	}
	r := u.Routines[0]
	name := r.Name.Name
	if u.Kind == psql.ExecuteBlock {
		name = "EXECUTE BLOCK"
	}
	return program(&callee{unit: un, routine: r, name: name})
}

// LoadMember takes a routine of a package, given the sources of both parts.
func LoadMember(header, body string, kind psql.Kind, name string) (*Program, error) {
	un, err := parsePack("", header, body)
	if err != nil {
		return nil, err
	}
	c, why := un.pack.member(kind, name)
	if why != "" {
		return nil, errors.New(why)
	}
	if c == nil {
		return nil, fmt.Errorf("в пакете %s нет %s", un.pack.name, name)
	}
	return program(c)
}

func program(c *callee) (*Program, error) {
	if c.routine.Body == nil {
		return nil, errKind
	}
	p := &Program{callee: c, src: c.unit.src}
	_, err := p.frame()
	return p, err
}

// placed adds the place to an error of the parser.
func placed(src string, err error) error {
	pe, ok := errors.AsType[*psql.Error](err)
	if !ok {
		return err
	}
	at := position(src, pe.Offset)
	return fmt.Errorf("строка %d, столбец %d: %w", at.Line, at.Column, err)
}

// IsBlock tells an EXECUTE BLOCK from a stored routine.
func (p *Program) IsBlock() bool { return p.routine.Kind == psql.ExecuteBlock }

func (p *Program) frame() (*frame, error) {
	f := newFrame(p.callee)
	if p.IsBlock() {
		if err := bindInputs(f.vars); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// Param is a parameter to give a value to.
type Param struct {
	Arg  string // its key in the arguments of Start
	Name string
	Type string // as the source has it
}

// Params are the parameters in order.
func (p *Program) Params() []Param {
	f, err := p.frame()
	if err != nil { // Load has checked it
		return nil
	}
	var out []Param
	for _, v := range f.vars {
		if v.role == RoleIn {
			out = append(out, Param{Arg: v.arg, Name: v.name, Type: v.full})
		}
	}
	return out
}

// Text is the source: for a routine of a package that of the whole body.
func (p *Program) Text() string { return p.src }

// Lines are the lines where a breakpoint may stand.
func (p *Program) Lines() []int { return p.unit.lines() }

// Outputs are the names of the columns SUSPEND fills, for a function that of
// its value.
func (p *Program) Outputs() []string {
	if p.routine.Returns != nil {
		return []string{resultName}
	}
	out := make([]string, 0, len(p.routine.Out))
	for _, v := range p.routine.Out {
		out = append(out, v.Name.Name)
	}
	return out
}

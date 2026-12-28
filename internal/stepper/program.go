package stepper

import (
	"errors"
	"fmt"

	"github.com/demen1n/ember-studio/internal/psql"
)

// Program is a procedure or an EXECUTE BLOCK ready to be debugged.
type Program struct {
	src     string
	unit    *unit
	routine *psql.Routine
}

// Load parses the source of a procedure or an EXECUTE BLOCK.
func Load(src string) (*Program, error) {
	un, u, err := parseUnit("", src)
	if pe, ok := errors.AsType[*psql.Error](err); ok {
		at := position(src, pe.Offset)
		return nil, fmt.Errorf("строка %d, столбец %d: %w", at.Line, at.Column, err)
	}
	if err != nil {
		return nil, err
	}
	if u.Kind != psql.Procedure && u.Kind != psql.ExecuteBlock || u.Routines[0].Body == nil {
		return nil, errKind
	}
	p := &Program{src: src, unit: un, routine: u.Routines[0]}
	if _, err := p.scope(); err != nil {
		return nil, err
	}
	return p, nil
}

// IsBlock tells an EXECUTE BLOCK from a procedure.
func (p *Program) IsBlock() bool { return p.routine.Kind == psql.ExecuteBlock }

func (p *Program) scope() (*scope, error) {
	s := newScope(p.unit, p.routine, nil)
	if p.IsBlock() {
		if err := bindInputs(s.vars); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Param is a parameter to give a value to.
type Param struct {
	Arg  string // its key in the arguments of Start
	Name string
	Type string // as the source has it
}

// Params are the parameters in order.
func (p *Program) Params() []Param {
	s, err := p.scope()
	if err != nil { // Load has checked it
		return nil
	}
	var out []Param
	for _, v := range s.vars {
		if v.role == RoleIn {
			out = append(out, Param{Arg: v.arg, Name: v.name, Type: v.full})
		}
	}
	return out
}

// Lines are the lines where a breakpoint may stand.
func (p *Program) Lines() []int { return p.unit.lines() }

// Outputs are the names of the columns SUSPEND fills.
func (p *Program) Outputs() []string {
	out := make([]string, 0, len(p.routine.Out))
	for _, v := range p.routine.Out {
		out = append(out, v.Name.Name)
	}
	return out
}

func (p *Program) name() string {
	if p.IsBlock() {
		return "EXECUTE BLOCK"
	}
	return p.routine.Name.Name
}

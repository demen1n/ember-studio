package meta

import (
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// paramOpts selects how a parameter is rendered.
type paramOpts struct {
	name, def bool
	// stub replaces TYPE OF COLUMN by the column type: a routine stub is
	// created before the tables exist.
	stub bool
	// plain renders every parameter with its own type: no domains, no
	// TYPE OF.
	plain bool
}

// paramSQL renders a routine parameter: name, type and modifiers.
func (s *Schema) paramSQL(p *Param, o paramOpts) string {
	var b strings.Builder
	if o.name {
		b.WriteString(q(p.Name) + " ")
	}
	b.WriteString(s.paramType(p, o))

	if p.NotNull {
		b.WriteString(" NOT NULL")
	}
	if o.def && p.Default != "" {
		b.WriteString(" = " + p.Default)
	}
	return b.String()
}

// paramType renders the type part of a parameter with its collation.
func (s *Schema) paramType(p *Param, o paramOpts) string {
	typeOfColumn := p.TypeOf && p.TypeOfTable != ""
	switch {
	case o.plain:
		return s.typeSQL(p.Type) + collate(p.Type.Collation)
	case typeOfColumn && !o.stub:
		return "TYPE OF COLUMN " + q(p.TypeOfTable) + "." + q(p.TypeOfField)
	case p.TypeOf && p.Domain != "" && !typeOfColumn:
		return "TYPE OF " + q(p.Domain)
	case p.Domain != "" && !typeOfColumn:
		return q(p.Domain)
	default:
		return s.typeSQL(p.Type) + collate(p.Type.Collation)
	}
}

func (s *Schema) paramList(params []*Param, o paramOpts) string {
	parts := make([]string, len(params))
	for i, p := range params {
		parts[i] = s.paramSQL(p, o)
	}
	return strings.Join(parts, ", ")
}

// procedureHeader renders "NAME (inputs) RETURNS (outputs)".
func (s *Schema) procedureHeader(p *Procedure, stub bool) string {
	h := q(p.Name)
	if len(p.Inputs) > 0 {
		h += " (" + s.paramList(p.Inputs, paramOpts{name: true, def: true, stub: stub}) + ")"
	}
	if len(p.Outputs) > 0 {
		h += "\nRETURNS (" + s.paramList(p.Outputs, paramOpts{name: true, stub: stub}) + ")"
	}
	return h
}

func (s *Schema) procedureScript(p *Procedure) []Statement {
	return append([]Statement{psql("CREATE OR ALTER PROCEDURE %s\nAS\n%s", s.procedureHeader(p, false), p.Source)},
		procedureComments(p)...)
}

// procedureStub creates the procedure with an empty body, so that objects
// created later may reference it before its real body exists.
func (s *Schema) procedureStub(p *Procedure) Statement {
	body := "BEGIN EXIT; END"
	if p.Kind == ProcedureSelectable {
		body = "BEGIN SUSPEND; END"
	}
	return psql("CREATE PROCEDURE %s\nAS\n%s", s.procedureHeader(p, true), body)
}

func procedureComments(p *Procedure) []Statement {
	out := comment("PROCEDURE", q(p.Name), p.Description)
	for _, prm := range append(append([]*Param{}, p.Inputs...), p.Outputs...) {
		out = append(out, comment("PROCEDURE PARAMETER", q(p.Name)+"."+q(prm.Name), prm.Description)...)
	}
	return out
}

func (s *Schema) functionHeader(f *Function, stub bool) string {
	h := q(f.Name)
	if len(f.Inputs) > 0 {
		h += " (" + s.paramList(f.Inputs, paramOpts{name: true, def: true, stub: stub}) + ")"
	}
	if f.Returns != nil {
		h += "\nRETURNS " + s.paramSQL(f.Returns, paramOpts{stub: stub})
	}
	if f.Deterministic {
		h += " DETERMINISTIC"
	}
	return h
}

func (s *Schema) functionScript(f *Function) []Statement {
	if f.Module != "" {
		return []Statement{stmt("-- %s is a legacy UDF from %s: DDL extraction is not supported",
			q(f.Name), fbtypes.QuoteString(f.Module))}
	}
	return append([]Statement{psql("CREATE OR ALTER FUNCTION %s\nAS\n%s", s.functionHeader(f, false), f.Source)},
		functionComments(f)...)
}

func (s *Schema) functionStub(f *Function) Statement {
	return psql("CREATE FUNCTION %s\nAS\nBEGIN RETURN NULL; END", s.functionHeader(f, true))
}

func functionComments(f *Function) []Statement {
	out := comment("FUNCTION", q(f.Name), f.Description)
	for _, prm := range f.Inputs {
		out = append(out, comment("FUNCTION PARAMETER", q(f.Name)+"."+q(prm.Name), prm.Description)...)
	}
	return out
}

func (s *Schema) packageScript(p *Package) []Statement {
	out := []Statement{psql("CREATE OR ALTER PACKAGE %s\nAS\n%s", q(p.Name), p.Header)}
	if p.Body != "" {
		out = append(out, psql("RECREATE PACKAGE BODY %s\nAS\n%s", q(p.Name), p.Body))
	}
	return append(out, comment("PACKAGE", q(p.Name), p.Description)...)
}

func (s *Schema) createTrigger(t *Trigger) Statement {
	var b strings.Builder
	b.WriteString("CREATE TRIGGER " + q(t.Name))
	if t.Table != "" {
		b.WriteString(" FOR " + q(t.Table))
	}
	if t.Inactive {
		b.WriteString(" INACTIVE ")
	} else {
		b.WriteString(" ACTIVE ")
	}
	b.WriteString(t.Type.SQL())
	b.WriteString(" POSITION " + strconv.Itoa(t.Position))
	b.WriteString("\n" + t.Source)
	return psql("%s", b.String())
}

func (s *Schema) triggerScript(t *Trigger) []Statement {
	if len(t.Type.Events) == 0 && !t.Type.Any {
		return []Statement{stmt("-- %s has an unknown trigger type %d", q(t.Name), t.RawType)}
	}
	return append([]Statement{s.createTrigger(t)}, comment("TRIGGER", q(t.Name), t.Description)...)
}

func (s *Schema) generatorScript(g *Generator) []Statement {
	return append([]Statement{stmt("CREATE SEQUENCE %s START WITH %d INCREMENT BY %d", q(g.Name), g.Start, g.Increment)},
		comment("SEQUENCE", q(g.Name), g.Description)...)
}

func (s *Schema) exceptionScript(e *Exception) []Statement {
	return append([]Statement{stmt("CREATE EXCEPTION %s %s", q(e.Name), fbtypes.QuoteString(e.Message))},
		comment("EXCEPTION", q(e.Name), e.Description)...)
}

func (s *Schema) roleScript(r *Role) []Statement {
	return append([]Statement{stmt("CREATE ROLE %s", q(r.Name))}, comment("ROLE", q(r.Name), r.Description)...)
}

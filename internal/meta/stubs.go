package meta

import (
	"fmt"
	"strings"
)

// Stub returns a CREATE OR ALTER statement that gives a procedure,
// function or view its header, columns or parameters, and nothing more:
// the object stops depending on tables, views and other routines, while
// the objects using it keep working. A detached stub also drops what its
// header uses, domains and TYPE OF: it lets those change or go.
func (s *Schema) Stub(kind Kind, name string, detached bool) (Statement, error) {
	if !s.Has(kind, name) {
		return Statement{}, fmt.Errorf("%w: %s %s", ErrNotFound, kind, name)
	}
	switch kind {
	case KindProcedure:
		p := s.procedure(name)
		body := "BEGIN EXIT; END"
		if p.Kind == ProcedureSelectable {
			body = "BEGIN SUSPEND; END"
		}
		return psql("CREATE OR ALTER PROCEDURE %s\nAS\n%s", s.routineHeader(p, nil, detached), body), nil
	case KindFunction:
		f := s.function(name)
		if f.IsUDF() {
			return Statement{}, fmt.Errorf("%w: stub of the legacy UDF %s", ErrNotEditable, name)
		}
		return psql("CREATE OR ALTER FUNCTION %s\nAS\nBEGIN RETURN NULL; END", s.routineHeader(nil, f, detached)), nil
	case KindView:
		return s.viewStub(s.view(name)), nil
	default:
		return Statement{}, fmt.Errorf("%w: stub of %s", ErrNotEditable, kind)
	}
}

// routineHeader renders the header of a stub: TYPE OF COLUMN always gives
// way to the column type, the tables may not exist yet; detached, domains
// do too.
func (s *Schema) routineHeader(p *Procedure, f *Function, detached bool) string {
	if !detached {
		if p != nil {
			return s.procedureHeader(p, true)
		}
		return s.functionHeader(f, true)
	}
	o := paramOpts{name: true, def: true, stub: true, plain: true}
	if p != nil {
		h := q(p.Name)
		if len(p.Inputs) > 0 {
			h += " (" + s.paramList(p.Inputs, o) + ")"
		}
		if len(p.Outputs) > 0 {
			o.def = false
			h += "\nRETURNS (" + s.paramList(p.Outputs, o) + ")"
		}
		return h + p.Security.line()
	}
	h := q(f.Name)
	if len(f.Inputs) > 0 {
		h += " (" + s.paramList(f.Inputs, o) + ")"
	}
	if f.Returns != nil {
		h += "\nRETURNS " + s.paramSQL(f.Returns, paramOpts{stub: true, plain: true})
	}
	if f.Deterministic {
		h += " DETERMINISTIC"
	}
	return h + f.Security.line()
}

// viewStub keeps the columns of a view and their types, reading nothing.
func (s *Schema) viewStub(v *View) Statement {
	names := make([]string, len(v.Fields))
	values := make([]string, len(v.Fields))
	for i, f := range v.Fields {
		names[i] = f.Name
		values[i] = "CAST(NULL AS " + s.typeSQL(f.Type) + ")"
	}
	return stmt("CREATE OR ALTER VIEW %s (%s) AS\nSELECT %s FROM RDB$DATABASE", q(v.Name), quoteList(names),
		strings.Join(values, ", "))
}

// PackageScript returns the header of a package with its comment, and the
// body, empty when the package has none.
func (s *Schema) PackageScript(name string) (header, body []Statement, err error) {
	if !s.Has(KindPackage, name) {
		return nil, nil, fmt.Errorf("%w: %s %s", ErrNotFound, KindPackage, name)
	}
	if err := s.hasBodies(KindPackage, name); err != nil {
		return nil, nil, err
	}
	all := s.packageScript(s.pkg(name))
	for _, st := range all {
		if strings.HasPrefix(st.SQL, "RECREATE PACKAGE BODY ") {
			body = append(body, st)
		} else {
			header = append(header, st)
		}
	}
	return header, body, nil
}

// ViewOrder lists the user views so that every view follows the views it
// reads.
func (s *Schema) ViewOrder() []string {
	views := s.orderedViews()
	out := make([]string, len(views))
	for i, v := range views {
		out[i] = v.Name
	}
	return out
}

package meta

import (
	"slices"
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// Mechanism is how a legacy UDF passes a value, from RDB$MECHANISM.
type Mechanism int

// Passing mechanisms. A negative one marks a result the server frees
// (FREE_IT).
const (
	ByValue       Mechanism = 0
	ByReference   Mechanism = 1
	ByDescriptor  Mechanism = 2
	ByBlob        Mechanism = 3 // BLOB descriptor, implied by the type
	ByScalarArray Mechanism = 4
	ByRefNull     Mechanism = 5 // by reference, NULL as a null pointer
)

// IsUDF says whether the function is a legacy UDF, declared in a library.
func (f *Function) IsUDF() bool { return f.Module != "" }

// udfScript declares a legacy UDF with its comment.
func (s *Schema) udfScript(f *Function) []Statement {
	var b strings.Builder
	b.WriteString("DECLARE EXTERNAL FUNCTION " + q(f.Name))

	args := slices.Clone(f.Inputs)
	byParam := f.ReturnArg > 0 && f.ReturnArg <= len(args)+1 && f.Returns != nil
	if byParam { // the result is written to one of the arguments
		args = slices.Insert(args, f.ReturnArg-1, f.Returns)
	}
	for i, p := range args {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n  " + s.udfType(p))
		switch p.Mechanism {
		case ByDescriptor:
			b.WriteString(" BY DESCRIPTOR")
		case ByScalarArray:
			b.WriteString(" BY SCALAR_ARRAY")
		case ByRefNull:
			b.WriteString(" NULL")
		case ByValue, ByReference, ByBlob: // the default of an argument
		}
	}

	switch {
	case byParam:
		b.WriteString("\nRETURNS PARAMETER " + strconv.Itoa(f.ReturnArg))
	case f.Returns != nil:
		b.WriteString("\nRETURNS " + s.udfResult(f.Returns))
	}
	b.WriteString("\n" + udfLibrary(f))
	return append([]Statement{stmt("%s", b.String())}, functionComments(f)...)
}

func (s *Schema) udfResult(p *Param) string {
	out, m := s.udfType(p), p.Mechanism
	free := m < 0
	if free {
		m = -m
	}
	switch m {
	case ByValue:
		out += " BY VALUE"
	case ByDescriptor:
		out += " BY DESCRIPTOR"
	case ByReference, ByBlob, ByScalarArray, ByRefNull:
	}
	if free {
		out += " FREE_IT"
	}
	return out
}

// udfType renders the type of an argument: a declaration takes a bare BLOB.
func (s *Schema) udfType(p *Param) string {
	if p.Type.Code == fbtypes.CodeBlob {
		return "BLOB"
	}
	return s.typeSQL(p.Type)
}

func udfLibrary(f *Function) string {
	return "ENTRY_POINT " + fbtypes.QuoteString(f.Entrypoint) + " MODULE_NAME " + fbtypes.QuoteString(f.Module)
}

// AlterUDF points the legacy UDF name at the library of the declaration in
// from. ok is false when the arguments or the result differ as well: the
// server changes them only by dropping the function.
func (s *Schema) AlterUDF(from *Schema, name string) (st Statement, ok bool) {
	old, f := s.function(name), from.function(name)
	if old == nil || f == nil || !old.IsUDF() || !f.IsUDF() {
		return Statement{}, false
	}
	moved := *old
	moved.Module, moved.Entrypoint = f.Module, f.Entrypoint
	if s.udfScript(&moved)[0].SQL != from.udfScript(f)[0].SQL {
		return Statement{}, false
	}
	return stmt("ALTER EXTERNAL FUNCTION %s %s", q(name), udfLibrary(f)), true
}

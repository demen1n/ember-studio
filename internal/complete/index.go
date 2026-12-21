// Package complete answers SQL editor completion, hover and go-to-object
// requests from cached metadata only, without queries to the server.
package complete

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// Object kinds of items and definitions.
const (
	KindTable     = "table"
	KindView      = "view"
	KindProcedure = "procedure"
	KindFunction  = "function"
	KindPackage   = "package"
	KindGenerator = "generator"
	KindException = "exception"
	KindField     = "field"
	KindAlias     = "alias"
	KindKeyword   = "keyword"
	KindBuiltin   = "builtin"
	KindJoin      = "join" // a condition or a table to join by a foreign key
	KindDomain    = "domain"
	KindVariable  = "variable" // a parameter or variable of PSQL
)

// field is a column or an output parameter, as completion shows it.
type field struct {
	name, typ, desc string
	notNull         bool
}

// relation is anything with fields that can follow FROM: a table, a view
// or a selectable procedure.
type relation struct {
	name, kind, desc string
	fields           []field
	proc             *meta.Procedure // for procedures
	system           bool
}

// Index is the metadata of one database prepared for completion. It is
// immutable and safe for concurrent use.
type Index struct {
	major      int
	relations  []*relation // tables and views, sorted
	procs      []*meta.Procedure
	funcs      []*meta.Function
	packages   []*meta.Package
	generators []string
	exceptions []*meta.Exception
	domains    []*meta.Domain // without system ones
	domByName  map[string]*meta.Domain
	byName     map[string]*relation // tables, views and procedures
	procByName map[string]*meta.Procedure
	funcByName map[string]*meta.Function
	pkgByName  map[string]*meta.Package
	genByName  map[string]bool
	excByName  map[string]*meta.Exception
	links      map[string][]link // foreign keys of a table, both ways
}

// NewIndex prepares s for completion; major is the server major version.
func NewIndex(s *meta.Schema, major int) *Index {
	x := &Index{
		major:      major,
		procs:      s.Procedures,
		funcs:      s.Functions,
		packages:   s.Packages,
		exceptions: s.Exceptions,
		byName:     map[string]*relation{},
		procByName: map[string]*meta.Procedure{},
		funcByName: map[string]*meta.Function{},
		pkgByName:  map[string]*meta.Package{},
		genByName:  map[string]bool{},
		excByName:  map[string]*meta.Exception{},
		domByName:  map[string]*meta.Domain{},
		links:      map[string][]link{},
	}
	for _, t := range s.Tables {
		x.addRelation(&relation{name: t.Name, kind: KindTable, desc: t.Description, fields: fields(t.Fields), system: t.System})
		x.addLinks(t)
	}
	for _, v := range s.Views {
		x.addRelation(&relation{name: v.Name, kind: KindView, desc: v.Description, fields: fields(v.Fields), system: v.System})
	}
	for _, p := range s.Procedures {
		x.procByName[p.Name] = p
		x.byName[p.Name] = procRelation(p)
	}
	for _, f := range s.Functions {
		x.funcByName[f.Name] = f
	}
	for _, p := range s.Packages {
		x.pkgByName[p.Name] = p
	}
	for _, g := range s.Generators {
		if !g.System {
			x.generators = append(x.generators, g.Name)
			x.genByName[g.Name] = true
		}
	}
	for _, e := range s.Exceptions {
		x.excByName[e.Name] = e
	}
	for _, d := range s.Domains {
		if !d.System {
			x.domains = append(x.domains, d)
			x.domByName[d.Name] = d
		}
	}
	return x
}

func (x *Index) addRelation(r *relation) {
	x.relations = append(x.relations, r)
	x.byName[r.name] = r
}

func procRelation(p *meta.Procedure) *relation {
	r := &relation{name: p.Name, kind: KindProcedure, desc: p.Description, proc: p, system: p.System}
	for _, o := range p.Outputs {
		r.fields = append(r.fields, field{name: o.Name, typ: paramType(o), desc: o.Description})
	}
	return r
}

func fields(list []*meta.Field) []field {
	out := make([]field, len(list))
	for i, f := range list {
		typ := f.Type.SQL()
		if f.Domain != "" {
			typ = f.Domain + " (" + typ + ")"
		}
		if f.Computed != "" {
			typ += " COMPUTED"
		}
		out[i] = field{name: f.Name, typ: typ, desc: f.Description, notNull: f.NotNull}
	}
	return out
}

func paramType(p *meta.Param) string {
	if p.Domain != "" && !p.TypeOf {
		return p.Domain
	}
	return p.Type.SQL()
}

// lookupRelation finds a table, view or procedure; packaged procedures as
// PACKAGE.NAME are not relations of FROM in this index.
func (x *Index) lookupRelation(name string) (*relation, bool) {
	r, ok := x.byName[name]
	return r, ok
}

// procedure finds a standalone or packaged (pkg != "") procedure.
func (x *Index) procedure(pkg, name string) (*meta.Procedure, bool) {
	if pkg == "" {
		p, ok := x.procByName[name]
		return p, ok
	}
	if pk, ok := x.pkgByName[pkg]; ok {
		for _, p := range pk.Procedures {
			if p.Name == name {
				return p, true
			}
		}
	}
	return nil, false
}

func (x *Index) function(pkg, name string) (*meta.Function, bool) {
	if pkg == "" {
		f, ok := x.funcByName[name]
		return f, ok
	}
	if pk, ok := x.pkgByName[pkg]; ok {
		for _, f := range pk.Functions {
			if f.Name == name {
				return f, true
			}
		}
	}
	return nil, false
}

// signature prints a routine header for details and hover.
func signature(inputs []*meta.Param) string {
	parts := make([]string, len(inputs))
	for i, p := range inputs {
		parts[i] = strings.TrimSpace(p.Name + " " + paramType(p)) // UDF arguments have no names
	}
	return "(" + strings.Join(parts, ", ") + ")"
}

func procSignature(p *meta.Procedure) string {
	s := signature(p.Inputs)
	if len(p.Outputs) > 0 {
		s += " RETURNS " + signature(p.Outputs)
	}
	return s
}

func funcSignature(f *meta.Function) string {
	s := signature(f.Inputs)
	if f.Returns != nil {
		s += " RETURNS " + paramType(f.Returns)
	}
	return s
}

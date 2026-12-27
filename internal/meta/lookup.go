package meta

import (
	"slices"
	"strings"
)

// find looks name up in a slice sorted by name.
func find[T any](list []*T, name string, key func(*T) string) *T {
	i, ok := slices.BinarySearchFunc(list, name, func(x *T, n string) int { return strings.Compare(key(x), n) })
	if !ok {
		return nil
	}
	return list[i]
}

func (s *Schema) table(n string) *Table {
	return find(s.Tables, n, func(x *Table) string { return x.Name })
}

func (s *Schema) view(n string) *View {
	return find(s.Views, n, func(x *View) string { return x.Name })
}

func (s *Schema) procedure(n string) *Procedure {
	return find(s.Procedures, n, func(x *Procedure) string { return x.Name })
}

func (s *Schema) function(n string) *Function {
	return find(s.Functions, n, func(x *Function) string { return x.Name })
}

func (s *Schema) pkg(n string) *Package {
	return find(s.Packages, n, func(x *Package) string { return x.Name })
}

func (s *Schema) trigger(n string) *Trigger {
	return find(s.Triggers, n, func(x *Trigger) string { return x.Name })
}

func (s *Schema) generator(n string) *Generator {
	return find(s.Generators, n, func(x *Generator) string { return x.Name })
}

func (s *Schema) exception(n string) *Exception {
	return find(s.Exceptions, n, func(x *Exception) string { return x.Name })
}

func (s *Schema) domain(n string) *Domain {
	return find(s.Domains, n, func(x *Domain) string { return x.Name })
}

func (s *Schema) role(n string) *Role {
	return find(s.Roles, n, func(x *Role) string { return x.Name })
}

func (s *Schema) index(n string) *Index {
	return find(s.Indices, n, func(x *Index) string { return x.Name })
}

// Has reports whether the schema holds the object.
func (s *Schema) Has(kind Kind, name string) bool {
	switch kind {
	case KindTable:
		return s.table(name) != nil
	case KindView:
		return s.view(name) != nil
	case KindProcedure:
		return s.procedure(name) != nil
	case KindFunction:
		return s.function(name) != nil
	case KindPackage:
		return s.pkg(name) != nil
	case KindTrigger:
		return s.trigger(name) != nil
	case KindGenerator:
		return s.generator(name) != nil
	case KindException:
		return s.exception(name) != nil
	case KindDomain:
		return s.domain(name) != nil
	case KindRole:
		return s.role(name) != nil
	case KindIndex:
		return s.index(name) != nil
	default:
		return false
	}
}

// TableIndices returns the indices of a table, by name.
func (s *Schema) TableIndices(table string) []*Index {
	var out []*Index
	for _, ix := range s.Indices {
		if ix.Table == table {
			out = append(out, ix)
		}
	}
	return out
}

// TableTriggers returns the triggers of a table or view, by position and name.
func (s *Schema) TableTriggers(table string) []*Trigger {
	var out []*Trigger
	for _, t := range s.Triggers {
		if t.Table == table {
			out = append(out, t)
		}
	}
	slices.SortStableFunc(out, func(a, b *Trigger) int { return a.Position - b.Position })
	return out
}

// Table returns a table by name.
func (s *Schema) Table(name string) (*Table, bool) {
	t := s.table(name)
	return t, t != nil
}

// Domain returns a user domain by name.
func (s *Schema) Domain(name string) (*Domain, bool) {
	d := s.domain(name)
	return d, d != nil
}

// View returns a view by name.
func (s *Schema) View(name string) (*View, bool) {
	v := s.view(name)
	return v, v != nil
}

// Trigger returns a trigger by name.
func (s *Schema) Trigger(name string) (*Trigger, bool) {
	x := s.trigger(name)
	return x, x != nil
}

// Index returns an index by name.
func (s *Schema) Index(name string) (*Index, bool) {
	x := s.index(name)
	return x, x != nil
}

// Procedure returns a procedure by name, not one of a package.
func (s *Schema) Procedure(name string) (*Procedure, bool) {
	p := s.procedure(name)
	return p, p != nil
}

// Function returns a function, PSQL or a legacy UDF, by name.
func (s *Schema) Function(name string) (*Function, bool) {
	f := s.function(name)
	return f, f != nil
}

// Package returns a package by name.
func (s *Schema) Package(name string) (*Package, bool) {
	p := s.pkg(name)
	return p, p != nil
}

// Generator returns a sequence by name.
func (s *Schema) Generator(name string) (*Generator, bool) {
	g := s.generator(name)
	return g, g != nil
}

// Exception returns an exception by name.
func (s *Schema) Exception(name string) (*Exception, bool) {
	e := s.exception(name)
	return e, e != nil
}

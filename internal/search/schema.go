package search

import (
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// Parts of results found in the schema.
const (
	PartDescription = "description"
	PartCheck       = "check"
	PartMessage     = "message"
	PartDefault     = "default"
	partField       = "field "
)

type addFunc func(kind meta.Kind, name, part, text string)

// schemaTexts passes the texts of user objects that the cached schema
// holds: column names, DEFAULT, CHECK and COMPUTED BY of domains and columns,
// exception messages and, with descriptions, every description. Object
// names are left to the filter of the object tree.
func schemaTexts(s *meta.Schema, kinds []meta.Kind, descriptions bool, add addFunc) {
	desc := func(kind meta.Kind, name, d string) {
		if descriptions && d != "" {
			add(kind, name, PartDescription, d)
		}
	}
	if slices.Contains(kinds, meta.KindDomain) {
		for _, d := range s.Domains {
			if d.System {
				continue
			}
			add(meta.KindDomain, d.Name, PartDefault, d.Default)
			add(meta.KindDomain, d.Name, PartCheck, d.Check)
			desc(meta.KindDomain, d.Name, d.Description)
		}
	}
	if slices.Contains(kinds, meta.KindTable) {
		for _, t := range s.Tables {
			if !t.System {
				tableTexts(t, add, desc)
			}
		}
	}
	if slices.Contains(kinds, meta.KindException) {
		for _, e := range s.Exceptions {
			if e.System {
				continue
			}
			add(meta.KindException, e.Name, PartMessage, e.Message)
			desc(meta.KindException, e.Name, e.Description)
		}
	}
	routineDescriptions(s, kinds, desc)
}

func tableTexts(t *meta.Table, add addFunc, desc func(meta.Kind, string, string)) {
	desc(meta.KindTable, t.Name, t.Description)
	for _, f := range t.Fields {
		part := partField + f.Name
		var b strings.Builder
		b.WriteString(f.Name)
		for _, x := range []string{f.Default, f.Computed} {
			if x != "" {
				b.WriteString("\n")
				b.WriteString(x)
			}
		}
		add(meta.KindTable, t.Name, part, b.String())
		desc(meta.KindTable, t.Name, f.Description)
	}
	for _, c := range t.Constraints {
		if c.Check != "" {
			add(meta.KindTable, t.Name, PartCheck+" "+c.Name, c.Check)
		}
	}
}

// routineDescriptions passes descriptions of objects whose sources come
// from the server.
func routineDescriptions(s *meta.Schema, kinds []meta.Kind, desc func(meta.Kind, string, string)) {
	type item struct {
		name, desc string
		system     bool
	}
	each := func(kind meta.Kind, n int, at func(int) item) {
		if !slices.Contains(kinds, kind) {
			return
		}
		for i := range n {
			if x := at(i); !x.system {
				desc(kind, x.name, x.desc)
			}
		}
	}
	each(meta.KindView, len(s.Views), func(i int) item {
		v := s.Views[i]
		return item{v.Name, v.Description, v.System}
	})
	each(meta.KindProcedure, len(s.Procedures), func(i int) item {
		p := s.Procedures[i]
		return item{p.Name, p.Description, p.System}
	})
	each(meta.KindFunction, len(s.Functions), func(i int) item {
		f := s.Functions[i]
		return item{f.Name, f.Description, f.System}
	})
	each(meta.KindPackage, len(s.Packages), func(i int) item {
		p := s.Packages[i]
		return item{p.Name, p.Description, p.System}
	})
	each(meta.KindTrigger, len(s.Triggers), func(i int) item {
		t := s.Triggers[i]
		return item{t.Name, t.Description, t.System}
	})
}

var kindOrder = func() map[string]int {
	m := map[string]int{}
	for i, k := range Kinds {
		m[string(k)] = i
	}
	return m
}()

// sortResults orders results by kind, name, then part, body before header
// so that the source comes first.
func sortResults(rs []Result) {
	slices.SortStableFunc(rs, func(a, b Result) int {
		if d := kindOrder[a.Kind] - kindOrder[b.Kind]; d != 0 {
			return d
		}
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return strings.Compare(a.Part, b.Part)
	})
}

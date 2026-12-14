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
	if slices.Contains(kinds, meta.KindView) {
		for _, v := range s.Views {
			if !v.System {
				desc(meta.KindView, v.Name, v.Description)
			}
		}
	}
	if slices.Contains(kinds, meta.KindProcedure) {
		for _, p := range s.Procedures {
			if !p.System {
				desc(meta.KindProcedure, p.Name, p.Description)
			}
		}
	}
	if slices.Contains(kinds, meta.KindFunction) {
		for _, f := range s.Functions {
			if !f.System {
				desc(meta.KindFunction, f.Name, f.Description)
			}
		}
	}
	if slices.Contains(kinds, meta.KindPackage) {
		for _, p := range s.Packages {
			if !p.System {
				desc(meta.KindPackage, p.Name, p.Description)
			}
		}
	}
	if slices.Contains(kinds, meta.KindTrigger) {
		for _, t := range s.Triggers {
			if !t.System {
				desc(meta.KindTrigger, t.Name, t.Description)
			}
		}
	}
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

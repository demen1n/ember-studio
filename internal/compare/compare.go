// Package compare compares the structure of two databases: the source is
// the model, the target the database to bring in line with it.
package compare

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// Status of an object in a report.
type Status string

// Statuses, from the point of view of the target.
const (
	OnlySource Status = "source"  // missing in the target: to create
	OnlyTarget Status = "target"  // missing in the source: to drop
	Differs    Status = "differs" // to alter
	Same       Status = "same"
)

// Kinds are the object kinds compared, in the order of a report.
var Kinds = []meta.Kind{
	meta.KindDomain, meta.KindTable, meta.KindIndex, meta.KindView, meta.KindProcedure,
	meta.KindFunction, meta.KindPackage, meta.KindTrigger, meta.KindGenerator,
	meta.KindException, meta.KindRole, KindGrant,
}

// Options of a comparison.
type Options struct {
	Kinds           []meta.Kind `json:"kinds"`           // empty: all of Kinds
	IgnorePositions bool        `json:"ignorePositions"` // the order of table columns
	Descriptions    bool        `json:"descriptions"`    // compare COMMENT ON
	SafeTypes       bool        `json:"safeTypes"`       // the script leaves out type changes that may lose data
}

// Item is an object of a report with its DDL in both databases: "" where
// it is missing, and for objects that are the same, to keep a report of a
// large database small.
type Item struct {
	Kind    meta.Kind `json:"kind"`
	Name    string    `json:"name"`
	Status  Status    `json:"status"`
	Source  string    `json:"source"`
	Target  string    `json:"target"`
	Details []string  `json:"details"` // what differs in a table
}

// Report lists the objects of both databases by kind and name.
type Report struct {
	Items []Item `json:"items"`
}

// Run compares two schemas loaded with their bodies (meta.Load).
func Run(ctx context.Context, src, dst *meta.Schema, o Options) (Report, error) {
	kinds := o.Kinds
	if len(kinds) == 0 {
		kinds = Kinds
	}
	def := meta.DefinitionOptions{SortFields: o.IgnorePositions, Comments: o.Descriptions}
	out := Report{Items: []Item{}}
	for _, k := range Kinds {
		if !slices.Contains(kinds, k) {
			continue
		}
		if k == KindGrant {
			out.Items = append(out.Items, compareGrants(src, dst)...)
			continue
		}
		for _, name := range union(names(src, k), names(dst, k)) {
			if err := ctx.Err(); err != nil {
				return Report{}, err
			}
			it, err := compareObject(src, dst, k, name, def)
			if err != nil {
				return Report{}, err
			}
			out.Items = append(out.Items, it)
		}
	}
	return out, nil
}

func compareObject(src, dst *meta.Schema, k meta.Kind, name string, def meta.DefinitionOptions) (Item, error) {
	it := Item{Kind: k, Name: name, Details: []string{}}
	var err error
	if it.Source, err = ddlOf(src, k, name, def); err != nil {
		return it, fmt.Errorf("source %s %s: %w", k, name, err)
	}
	if it.Target, err = ddlOf(dst, k, name, def); err != nil {
		return it, fmt.Errorf("target %s %s: %w", k, name, err)
	}
	switch {
	case it.Target == "":
		it.Status = OnlySource
	case it.Source == "":
		it.Status = OnlyTarget
	case it.Source == it.Target:
		it.Status, it.Source, it.Target = Same, "", ""
	default:
		it.Status = Differs
		if k == meta.KindTable {
			it.Details = tableDetails(src, dst, name, def.Comments)
		}
	}
	return it, nil
}

// ddlOf renders the normalized DDL of an object, "" when it is missing.
func ddlOf(s *meta.Schema, k meta.Kind, name string, def meta.DefinitionOptions) (string, error) {
	if !s.Has(k, name) {
		return "", nil
	}
	stmts, err := s.Definition(k, name, def)
	if err != nil {
		return "", err
	}
	return normalize(meta.Render(stmts)), nil
}

// normalize drops what does not change an object: CR, trailing spaces,
// blank lines at the end.
func normalize(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t\r")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
}

// names lists the user objects of a kind. Indices of constraints are part
// of their table.
func names(s *meta.Schema, k meta.Kind) []string {
	switch k {
	case meta.KindDomain:
		return user(s.Domains, func(d *meta.Domain) (string, bool) { return d.Name, d.System })
	case meta.KindTable:
		return user(s.Tables, func(t *meta.Table) (string, bool) { return t.Name, t.System })
	case meta.KindIndex:
		return user(s.Indices, func(ix *meta.Index) (string, bool) { return ix.Name, ix.System || ix.Constraint != "" })
	case meta.KindView:
		return user(s.Views, func(v *meta.View) (string, bool) { return v.Name, v.System })
	case meta.KindProcedure:
		return user(s.Procedures, func(p *meta.Procedure) (string, bool) { return p.Name, p.System })
	case meta.KindFunction:
		return user(s.Functions, func(f *meta.Function) (string, bool) { return f.Name, f.System })
	case meta.KindPackage:
		return user(s.Packages, func(p *meta.Package) (string, bool) { return p.Name, p.System })
	case meta.KindTrigger:
		return user(s.Triggers, func(t *meta.Trigger) (string, bool) { return t.Name, t.System })
	case meta.KindGenerator:
		return user(s.Generators, func(g *meta.Generator) (string, bool) { return g.Name, g.System })
	case meta.KindException:
		return user(s.Exceptions, func(e *meta.Exception) (string, bool) { return e.Name, e.System })
	case meta.KindRole:
		return user(s.Roles, func(r *meta.Role) (string, bool) { return r.Name, r.System })
	default:
		return nil
	}
}

func user[T any](list []*T, key func(*T) (string, bool)) []string {
	out := make([]string, 0, len(list))
	for _, x := range list {
		if name, system := key(x); !system {
			out = append(out, name)
		}
	}
	return out
}

// union merges two name lists, sorted and without repeats.
func union(a, b []string) []string {
	out := slices.Concat(a, b)
	slices.SortFunc(out, cmp.Compare)
	return slices.Compact(out)
}

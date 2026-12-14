package search

import (
	"context"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// Kinds that can be searched, in the order results come.
var Kinds = []meta.Kind{
	meta.KindDomain, meta.KindTable, meta.KindView, meta.KindProcedure, meta.KindFunction,
	meta.KindPackage, meta.KindTrigger, meta.KindException,
}

// Result is an object with matches.
type Result struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Part  string `json:"part"`  // package header or body; "field NAME", "check", "description"
	Hits  []Hit  `json:"hits"`
	Total int    `json:"total"` // matches, Hits may be cut to MaxHits
	// Lines of the searched text. A source ends the statement the editor
	// shows, so its line n is line n + editor lines - Lines there.
	Lines int `json:"lines"`
}

// MaxHits bounds the hits kept for one object part.
const MaxHits = 100

// Sources reads object sources from the server.
type Sources interface {
	SearchSources(ctx context.Context, kinds []meta.Kind, needle string, fn func(meta.Source) error) error
}

// Run searches a database: texts of the cached schema (columns, CHECK,
// exceptions, descriptions) in memory, sources on the server. Only sources
// containing the text are read, unless it is a regular expression.
func Run(ctx context.Context, s *meta.Schema, src Sources, o Options) ([]Result, error) {
	m, err := NewMatcher(o)
	if err != nil {
		return nil, err
	}
	kinds := selected(o.Kinds)
	var out []Result
	add := func(kind meta.Kind, name, part, text string) {
		if hits := m.Find(text); len(hits) > 0 {
			r := result(kind, name, part, hits)
			r.Lines = strings.Count(text, "\n") + 1
			out = append(out, r)
		}
	}
	schemaTexts(s, kinds, o.Descriptions, add)

	needle := o.Text
	if o.Regex {
		needle = ""
	}
	err = src.SearchSources(ctx, kinds, needle, func(x meta.Source) error {
		add(x.Kind, x.Name, x.Part, x.Text)
		return ctx.Err()
	})
	if err != nil {
		return nil, err
	}
	sortResults(out)
	return out, nil
}

func result(kind meta.Kind, name, part string, hits []Hit) Result {
	r := Result{Kind: string(kind), Name: name, Part: part, Total: len(hits)}
	if len(hits) > MaxHits {
		hits = hits[:MaxHits]
	}
	r.Hits = hits
	return r
}

// selected returns the known kinds among names, all of them for none.
func selected(names []string) []meta.Kind {
	if len(names) == 0 {
		return Kinds
	}
	var out []meta.Kind
	for _, k := range Kinds {
		for _, n := range names {
			if string(k) == n {
				out = append(out, k)
			}
		}
	}
	return out
}

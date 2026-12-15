package compare

import (
	"maps"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// KindGrant is the kind of the privileges in options and reports: an item
// holds all the grants of one grantee.
const KindGrant meta.Kind = "grant"

// right names a privilege, whoever granted it and with whatever options.
type right struct {
	granteeKind, objectKind            meta.Kind
	grantee, object, privilege, column string
}

func rightOf(g meta.Grant) right {
	return right{g.GranteeKind, g.ObjectKind, g.Grantee, g.Object, g.Privilege, g.Field}
}

// rights maps the privileges of a schema to one grant each: grantors do
// not matter for comparing, the strongest options of several grants win.
func rights(s *meta.Schema) map[right]meta.Grant {
	out := map[right]meta.Grant{}
	for _, g := range s.Grants {
		k := rightOf(g)
		old := out[k]
		g.Option = g.Option || old.Option
		g.Default = g.Default || old.Default
		g.Grantor = ""
		out[k] = g
	}
	return out
}

func sortedGrants(m map[right]meta.Grant) []meta.Grant {
	return slices.SortedFunc(maps.Values(m), meta.CompareGrants)
}

// compareGrants reports the privileges by grantee.
func compareGrants(src, dst *meta.Schema) []Item {
	s, d := grantsByGrantee(src), grantsByGrantee(dst)
	grantees := union(sortedKeys(s), sortedKeys(d))
	out := make([]Item, 0, len(grantees))
	for _, name := range grantees {
		it := Item{Kind: KindGrant, Name: name, Source: s[name], Target: d[name], Details: []string{}}
		switch {
		case it.Target == "":
			it.Status = OnlySource
		case it.Source == "":
			it.Status = OnlyTarget
		case it.Source == it.Target:
			it.Status, it.Source, it.Target = Same, "", ""
		default:
			it.Status = Differs
		}
		out = append(out, it)
	}
	return out
}

// grantsByGrantee renders the GRANT statements of every grantee.
func grantsByGrantee(s *meta.Schema) map[string]string {
	lists := map[string][]meta.Grant{}
	for _, g := range sortedGrants(rights(s)) {
		lists[g.GranteeSQL()] = append(lists[g.GranteeSQL()], g)
	}
	out := make(map[string]string, len(lists))
	for name, list := range lists {
		out[name] = strings.Join(meta.GrantScript(list), ";\n") + ";\n"
	}
	return out
}

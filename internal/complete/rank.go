package complete

import (
	"cmp"
	"slices"
	"strings"
)

// Match tiers: prefix, start of a word inside the name, substring.
const (
	tierPrefix = iota
	tierWord
	tierSubstring
	tierNone
)

func tier(name, prefix string) int {
	if prefix == "" || strings.HasPrefix(name, prefix) {
		return tierPrefix
	}
	for i := 1; i < len(name); i++ {
		if (name[i-1] == '_' || name[i-1] == '$' || name[i-1] == ' ') && strings.HasPrefix(name[i:], prefix) {
			return tierWord
		}
	}
	if strings.Contains(name, prefix) {
		return tierSubstring
	}
	return tierNone
}

// ranked filters candidates by the typed prefix and orders them: match
// tier, then group, then the given order, then name. Duplicates (same label and detail) go.
func (b *builder) ranked() []Item {
	prefix := strings.ToUpper(b.c.prefix)
	type scored struct {
		cand
		tier int
	}
	list := make([]scored, 0, len(b.cands))
	for _, c := range b.cands {
		if t := tier(strings.ToUpper(c.name), prefix); t != tierNone {
			list = append(list, scored{c, t})
		}
	}
	slices.SortStableFunc(list, func(a, b scored) int {
		return cmp.Or(cmp.Compare(a.tier, b.tier), cmp.Compare(a.group, b.group), cmp.Compare(a.order, b.order), strings.Compare(a.name, b.name))
	})

	out := make([]Item, 0, min(len(list), maxItems))
	seen := map[[2]string]bool{}
	for _, s := range list {
		key := [2]string{s.Label, s.Detail}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, s.Item)
		if len(out) == maxItems {
			break
		}
	}
	return out
}

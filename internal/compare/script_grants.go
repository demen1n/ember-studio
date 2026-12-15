package compare

import (
	"maps"
	"slices"

	"github.com/demen1n/ember-studio/internal/meta"
)

// revokes takes away the privileges that the source lacks or grants with
// other options. It goes first: while the objects still exist, and because
// FB 5.0 crashes (bad ACL) on a table with both column privileges and
// privileges of a package, which the target could get on the way.
func (b *builder) revokes() {
	b.granted = map[right][]meta.Grant{}
	for _, g := range b.dst.Grants {
		b.granted[rightOf(g)] = append(b.granted[rightOf(g)], g)
	}
	want := rights(b.src)
	var gone, changed []meta.Grant
	flush := func() {
		for _, sql := range meta.RevokeScript(gone) {
			b.danger(sql, "отзывается право, которого нет в источнике")
		}
		for _, sql := range meta.RevokeScript(changed) {
			b.sql(sql)
		}
		gone, changed = nil, nil
	}
	for _, g := range sortedGrants(rights(b.dst)) {
		k := rightOf(g)
		w, wanted := want[k]
		if _, still := b.granted[k]; !still || wanted && w == g || !b.survives(g) {
			continue
		}
		// One list at a time, to keep the order of statements.
		if wanted && len(gone) > 0 || !wanted && len(changed) > 0 {
			flush()
		}
		if wanted {
			changed = append(changed, g)
		} else {
			gone = append(gone, g)
		}
		b.revoke(g)
	}
	flush()
}

// revoke forgets a privilege and what the server revokes with it: those
// on single columns, and those that the grantee granted further.
func (b *builder) revoke(g meta.Grant) {
	delete(b.granted, rightOf(g))
	for k, list := range b.granted {
		if k.objectKind != g.ObjectKind || k.object != g.Object || k.privilege != g.Privilege ||
			g.Field != "" && g.Field != k.column {
			continue
		}
		left := list
		switch {
		case k.granteeKind == g.GranteeKind && k.grantee == g.Grantee:
			left = nil // a column of the privilege
		case cascades(g):
			left = slices.DeleteFunc(slices.Clone(list), func(x meta.Grant) bool { return x.Grantor == g.Grantee })
		}
		if len(left) > 0 {
			b.granted[k] = left
			continue
		}
		further := list[0]
		further.Option = slices.ContainsFunc(list, func(x meta.Grant) bool { return x.Option })
		b.revoke(further)
	}
}

// cascades says whether the server revokes with a privilege what its
// grantee granted further; roles granted further stay.
func cascades(g meta.Grant) bool {
	return g.Option && g.GranteeKind == meta.KindUser && g.ObjectKind != meta.KindRole
}

// grants gives the privileges of the source that the target lacks, once
// all objects are in place.
func (b *builder) grants() {
	want := rights(b.src)
	var list []meta.Grant
	blocked := map[string][]meta.Grant{}
	for _, g := range sortedGrants(want) {
		if _, ok := b.granted[rightOf(g)]; ok && b.survives(g) {
			continue
		}
		if why := b.grantBlocked(g, want); why != "" {
			blocked[why] = append(blocked[why], g)
			continue
		}
		list = append(list, g)
	}
	for _, sql := range meta.GrantScript(list) {
		b.sql(sql)
	}
	for _, why := range slices.Sorted(maps.Keys(blocked)) {
		for _, sql := range meta.GrantScript(blocked[why]) {
			b.out.Blocked = append(b.out.Blocked, sql+": "+why)
		}
	}
}

// grantBlocked says why the target cannot take a grant, "" if it can.
func (b *builder) grantBlocked(g meta.Grant, want map[right]meta.Grant) string {
	if b.major < 4 && sinceFB4(g) {
		return "доступно с Firebird 4"
	}
	if !b.present(g.GranteeKind, g.Grantee) || !b.present(g.ObjectKind, g.Object) || !b.columnPresent(g) {
		return "объекта нет в цели, и скрипт его не создаёт"
	}
	if (g.Field != "" || g.GranteeKind == meta.KindPackage) && crashes(g, want) {
		return "права на столбцы вместе с правами пакета на ту же таблицу роняют Firebird 5.0 (bad ACL)"
	}
	return ""
}

func sinceFB4(g meta.Grant) bool {
	return g.Default || g.GranteeKind == meta.KindSystemPrivilege ||
		g.ObjectKind == meta.KindRole && g.GranteeKind == meta.KindRole
}

// crashes says whether the object of a grant is to have both column
// privileges and privileges of a package.
func crashes(g meta.Grant, want map[right]meta.Grant) bool {
	columns, packages := false, false
	for k := range want {
		if k.objectKind == g.ObjectKind && k.object == g.Object {
			columns = columns || k.column != ""
			packages = packages || k.granteeKind == meta.KindPackage
		}
	}
	return columns && packages
}

// survives says whether a privilege of the target outlives the script by
// itself: its object, column and grantee are not dropped, not even to be
// re-created, as changed triggers are.
func (b *builder) survives(g meta.Grant) bool {
	if g.GranteeKind == meta.KindTrigger && b.changes[meta.KindTrigger][g.Grantee] == alter {
		return false
	}
	return b.present(g.GranteeKind, g.Grantee) && b.present(g.ObjectKind, g.Object) && b.columnPresent(g)
}

// present says whether the target has an object once the script has run.
func (b *builder) present(k meta.Kind, name string) bool {
	switch k {
	case meta.KindUser, meta.KindSystemPrivilege, meta.KindDDL:
		return true
	}
	if !b.on(k) || systemObject(b.dst, k, name) {
		return b.dst.Has(k, name)
	}
	if f, ok := b.src.Function(name); k == meta.KindFunction && ok && f.Module != "" {
		return b.dst.Has(k, name) // legacy UDFs are not created
	}
	return b.src.Has(k, name)
}

func systemObject(s *meta.Schema, k meta.Kind, name string) bool {
	return s.Has(k, name) && !slices.Contains(names(s, k), name)
}

// columnPresent says the same of the column of a grant.
func (b *builder) columnPresent(g meta.Grant) bool {
	if g.Field == "" {
		return true
	}
	s := b.dst
	if b.on(g.ObjectKind) && !systemObject(b.dst, g.ObjectKind, g.Object) {
		s = b.src
	}
	var fields []*meta.Field
	if t, ok := s.Table(g.Object); ok {
		fields = t.Fields
	} else if v, ok := s.View(g.Object); ok {
		fields = v.Fields
	}
	return slices.ContainsFunc(fields, func(f *meta.Field) bool { return f.Name == g.Field })
}

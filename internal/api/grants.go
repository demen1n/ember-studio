package api

import (
	"context"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// GrantRow is what one grantee may do with an object.
type GrantRow struct {
	Kind       string   `json:"kind"` // user, role, procedure...
	Grantee    string   `json:"grantee"`
	Privileges []string `json:"privileges"` // SELECT, UPDATE (A, B)...
	Option     bool     `json:"option"`     // may grant them further
	Grantors   []string `json:"grantors"`
}

// ObjectGrants are the privileges on an object, as rows and as SQL.
type ObjectGrants struct {
	Rows   []GrantRow `json:"rows"`
	Script string     `json:"script"`
}

// Grants reads who may do what with an object. The privileges of its owner
// are not listed: the server gives them by itself.
func (a *App) Grants(connID, kind, name string) (_ ObjectGrants, err error) {
	sp := a.op("meta.grants", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return ObjectGrants{}, err
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return ObjectGrants{}, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, metaTimeout)
	defer cancel()
	tx, err := sess.conn.BeginReadOnly(ctx)
	if err != nil {
		return ObjectGrants{}, err
	}
	defer func() { _ = tx.Rollback() }()
	grants, err := s.GrantsOn(ctx, tx, meta.Kind(kind), name)
	if err != nil {
		return ObjectGrants{}, err
	}
	return objectGrants(grants), nil
}

func objectGrants(grants []meta.Grant) ObjectGrants {
	out := ObjectGrants{Rows: []GrantRow{}}
	for _, group := range meta.GrantGroups(grants) {
		g := group[0]
		out.Rows = append(out.Rows, GrantRow{
			Kind: string(g.GranteeKind), Grantee: g.Grantee, Option: g.Option,
			Privileges: meta.PrivilegeList(group), Grantors: grantors(group),
		})
	}
	if script := meta.GrantScript(grants); len(script) > 0 {
		out.Script = strings.Join(script, ";\n") + ";\n"
	}
	return out
}

// grantors lists who granted a group, each once, in the order met.
func grantors(group []meta.Grant) []string {
	var out []string
	seen := map[string]bool{}
	for _, g := range group {
		if !seen[g.Grantor] {
			seen[g.Grantor] = true
			out = append(out, g.Grantor)
		}
	}
	return out
}

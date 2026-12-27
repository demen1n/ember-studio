package meta

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Kinds that only grants have: grantees that are not objects, and the
// right to create, alter and drop objects of a type.
const (
	KindUser            Kind = "user"
	KindSystemPrivilege Kind = "system privilege" // FB4+
	KindDDL             Kind = "ddl"              // Object is the type: TABLE, DATABASE...
)

// Grant is one privilege of one grantee, as in RDB$USER_PRIVILEGES.
type Grant struct {
	GranteeKind Kind
	Grantee     string
	ObjectKind  Kind
	Object      string
	Privilege   string // SELECT, UPDATE, EXECUTE, USAGE...; MEMBER of a role
	Field       string // column, for UPDATE and REFERENCES
	Option      bool   // WITH GRANT OPTION, for a role WITH ADMIN OPTION
	Default     bool   // a role granted as DEFAULT (FB4+)
	Grantor     string
}

// Member is the privilege of a role grant.
const Member = "MEMBER"

// RDB$USER_TYPE and RDB$OBJECT_TYPE codes. Views are stored as relations
// when they are objects and under their own code when they are grantees.
var (
	granteeKinds = map[int64]Kind{
		1: KindView, 2: KindTrigger, 5: KindProcedure, 8: KindUser, 13: KindRole,
		15: KindFunction, 18: KindPackage, 20: KindSystemPrivilege,
	}
	grantObjectKinds = map[int64]Kind{
		0: KindTable, 5: KindProcedure, 7: KindException, 13: KindRole, 14: KindGenerator,
		15: KindFunction, 18: KindPackage,
	}
	privileges = map[string]string{
		"S": "SELECT", "I": "INSERT", "U": "UPDATE", "D": "DELETE", "R": "REFERENCES",
		"X": "EXECUTE", "G": "USAGE", "M": Member,
	}
	ddlPrivileges = map[string]string{"C": "CREATE", "L": "ALTER", "O": "DROP"}
	// ddlObjects are the pseudo-objects of the DDL privileges.
	ddlObjects = map[string]string{
		"SQL$DATABASE": "DATABASE", "SQL$TABLES": "TABLE", "SQL$VIEWS": "VIEW",
		"SQL$PROCEDURES": "PROCEDURE", "SQL$FUNCTIONS": "FUNCTION", "SQL$PACKAGES": "PACKAGE",
		"SQL$GENERATORS": "SEQUENCE", "SQL$DOMAINS": "DOMAIN", "SQL$EXCEPTIONS": "EXCEPTION",
		"SQL$ROLES": "ROLE", "SQL$CHARSETS": "CHARACTER SET", "SQL$COLLATIONS": "COLLATION",
		"SQL$FILTERS": "FILTER",
	}
)

// loadGrants reads the privileges that somebody granted: without those
// the server gives to the owner of an object (granted by the owner to
// itself) and to PUBLIC on system objects (no grantor). Only comparing
// databases needs them, so they come with the bodies.
func (l *loader) loadGrants(ctx context.Context, s *Schema) error {
	if !l.bodies {
		return nil
	}
	r := grantReader{schema: s}
	if err := l.each(ctx, systemPrivilegesSQL, r.readSystem); err != nil {
		return err
	}
	if err := l.each(ctx, grantsSQL, r.read); err != nil {
		return err
	}
	s.Grants = append(s.Grants, r.grants...)
	return nil
}

const (
	systemPrivilegesSQL = `select rdb$type, trim(rdb$type_name) from rdb$types
 where rdb$field_name = 'RDB$SYSTEM_PRIVILEGES'`
	grantsSQL = `select trim(rdb$user), rdb$user_type, trim(rdb$grantor), trim(rdb$privilege),
       coalesce(rdb$grant_option, 0), trim(rdb$relation_name), rdb$object_type, trim(rdb$field_name)
  from rdb$user_privileges
 where rdb$grantor is not null and not (rdb$user_type = 8 and rdb$user = rdb$grantor)`
)

// GrantsOn reads the privileges on one object from the server, in the order
// of CompareGrants.
func (s *Schema) GrantsOn(ctx context.Context, q Querier, kind Kind, name string) ([]Grant, error) {
	var types []any
	for code, k := range grantObjectKinds {
		if k == kind || k == KindTable && kind == KindView {
			types = append(types, code)
		}
	}
	if len(types) == 0 {
		return nil, fmt.Errorf("%w: privileges on %s", ErrNotEditable, kind)
	}
	l := loader{q: q}
	r := grantReader{schema: s}
	if err := l.each(ctx, systemPrivilegesSQL, r.readSystem); err != nil {
		return nil, fmt.Errorf("system privileges: %w", err)
	}
	in := strings.Repeat(",?", len(types))[1:]
	err := l.each(ctx, grantsSQL+" and rdb$relation_name = ? and rdb$object_type in ("+in+")", r.read,
		append([]any{name}, types...)...)
	if err != nil {
		return nil, fmt.Errorf("privileges: %w", err)
	}
	slices.SortFunc(r.grants, CompareGrants)
	return r.grants, nil
}

// grantReader turns the rows of systemPrivilegesSQL and grantsSQL into
// grants.
type grantReader struct {
	schema *Schema
	system map[string]string // system privileges by code
	grants []Grant
}

func (gr *grantReader) readSystem(r *sql.Rows) error {
	var (
		code int64
		name string
	)
	if err := r.Scan(&code, &name); err != nil {
		return err
	}
	if gr.system == nil {
		gr.system = map[string]string{}
	}
	gr.system[strconv.FormatInt(code, 10)] = name
	return nil
}

func (gr *grantReader) read(r *sql.Rows) error {
	var (
		g                       Grant
		granteeType, objectType int64
		option                  int64
		privilege               string
		field                   sql.NullString
	)
	err := r.Scan(&g.Grantee, &granteeType, &g.Grantor, &privilege, &option, &g.Object, &objectType, &field)
	if err != nil {
		return err
	}
	g.Option = option != 0
	g.GranteeKind = granteeKinds[granteeType]
	if g.GranteeKind == KindSystemPrivilege {
		g.Grantee = gr.system[g.Grantee]
	}
	if !g.setObject(gr.schema, objectType, privilege, field.String) || g.GranteeKind == "" || g.Grantee == "" {
		return nil // UNIX groups, usage of domains and the like
	}
	gr.grants = append(gr.grants, g)
	return nil
}

// setObject decodes what is granted; false for what is not supported.
func (g *Grant) setObject(s *Schema, objectType int64, privilege, field string) bool {
	if word, ok := ddlObjects[g.Object]; ok {
		g.ObjectKind, g.Object, g.Privilege = KindDDL, word, ddlPrivileges[privilege]
		return g.Privilege != ""
	}
	g.ObjectKind, g.Privilege = grantObjectKinds[objectType], privileges[privilege]
	switch {
	case g.ObjectKind == KindTable && s.Has(KindView, g.Object):
		g.ObjectKind = KindView
	case g.ObjectKind == KindRole:
		g.Default = field == "D"
		return g.Privilege == Member
	}
	g.Field = field
	return g.ObjectKind != "" && g.Privilege != ""
}

// PrivilegesOn lists the privileges that may be granted on an object of a
// kind, nil when there are none.
func PrivilegesOn(kind Kind) []string {
	switch kind {
	case KindTable, KindView:
		return []string{"SELECT", "INSERT", "UPDATE", "DELETE", "REFERENCES"}
	case KindProcedure, KindFunction, KindPackage:
		return []string{"EXECUTE"}
	case KindGenerator, KindException:
		return []string{"USAGE"}
	case KindRole:
		return []string{Member}
	default:
		return nil
	}
}

// CompareGrants orders grants by grantee, object and privilege, so that
// those of one statement are adjacent.
func CompareGrants(a, b Grant) int {
	return cmp.Or(
		cmp.Compare(a.GranteeKind, b.GranteeKind), cmp.Compare(a.Grantee, b.Grantee),
		cmp.Compare(a.ObjectKind, b.ObjectKind), cmp.Compare(a.Object, b.Object),
		compareBool(a.Option, b.Option), cmp.Compare(a.Privilege, b.Privilege),
		cmp.Compare(a.Field, b.Field), compareBool(a.Default, b.Default), cmp.Compare(a.Grantor, b.Grantor),
	)
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	default:
		return 1
	}
}

// GranteeSQL renders the grantee as after TO and FROM.
func (g *Grant) GranteeSQL() string {
	switch {
	case g.GranteeKind == KindUser && g.Grantee == "PUBLIC":
		return "PUBLIC"
	case g.GranteeKind == KindSystemPrivilege:
		return "SYSTEM PRIVILEGE " + g.Grantee // a keyword of the server
	default:
		return strings.ToUpper(string(g.GranteeKind)) + " " + q(g.Grantee)
	}
}

// GrantScript renders GRANT statements; grants must be in the order of
// CompareGrants for those of one object to share a statement.
func GrantScript(grants []Grant) []string {
	groups := GrantGroups(grants)
	out := make([]string, 0, len(groups))
	for _, group := range groups {
		g := group[0]
		sql := "GRANT " + grantedSQL(group, true) + " TO " + g.GranteeSQL()
		switch {
		case g.Option && g.ObjectKind == KindRole:
			sql += " WITH ADMIN OPTION"
		case g.Option:
			sql += " WITH GRANT OPTION"
		}
		out = append(out, sql)
	}
	return out
}

// RevokeScript renders REVOKE statements for grants in the order of
// CompareGrants.
func RevokeScript(grants []Grant) []string {
	groups := GrantGroups(grants)
	out := make([]string, 0, len(groups))
	for _, group := range groups {
		out = append(out, "REVOKE "+grantedSQL(group, false)+" FROM "+group[0].GranteeSQL())
	}
	return out
}

// GrantGroups splits grants into those that fit one statement: the
// privileges of a grantee on an object. Roles and DDL go one by one.
func GrantGroups(grants []Grant) [][]Grant {
	var out [][]Grant
	for i, g := range grants {
		if i > 0 && g.ObjectKind != KindRole && g.ObjectKind != KindDDL {
			p := grants[i-1]
			if p.GranteeKind == g.GranteeKind && p.Grantee == g.Grantee &&
				p.ObjectKind == g.ObjectKind && p.Object == g.Object && p.Option == g.Option {
				out[len(out)-1] = append(out[len(out)-1], g)
				continue
			}
		}
		out = append(out, []Grant{g})
	}
	return out
}

// grantedSQL renders what a group grants, up to TO or FROM.
func grantedSQL(group []Grant, grant bool) string {
	g := group[0]
	switch {
	case g.ObjectKind == KindRole && g.Default && grant:
		return "DEFAULT " + q(g.Object)
	case g.ObjectKind == KindRole:
		return q(g.Object)
	case g.ObjectKind == KindDDL && (g.Privilege == "CREATE" || g.Object == "DATABASE"):
		return g.Privilege + " " + g.Object
	case g.ObjectKind == KindDDL:
		return g.Privilege + " ANY " + g.Object
	}
	on := ""
	if g.ObjectKind != KindTable && g.ObjectKind != KindView {
		on = dropWords[g.ObjectKind] + " "
	}
	return strings.Join(PrivilegeList(group), ", ") + " ON " + on + q(g.Object)
}

// PrivilegeList renders the privileges of a group: SELECT, UPDATE (A, B).
// One granted by several people is listed once.
func PrivilegeList(group []Grant) []string {
	var out []string
	for i := 0; i < len(group); {
		p := group[i].Privilege
		if group[i].Field == "" {
			out = append(out, p)
			i++
			continue
		}
		var fields []string
		for ; i < len(group) && group[i].Privilege == p && group[i].Field != ""; i++ {
			fields = append(fields, q(group[i].Field))
		}
		out = append(out, p+" ("+strings.Join(slices.Compact(fields), ", ")+")")
	}
	return slices.Compact(out)
}

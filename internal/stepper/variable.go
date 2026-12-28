package stepper

import (
	"reflect"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Roles of variables.
const (
	RoleIn    = "in"
	RoleOut   = "out"
	RoleLocal = "local"
)

// variable is a variable or a parameter with its present value.
type variable struct {
	role string
	name string // as Name gives it
	sql  string // the name as the source has it
	typ  string // the type as the source has it
	// plain is the type without the constraints and the default of its
	// domain: a variable may hold a value they reject until it is assigned.
	plain string
	full  string // with them, to check an assigned value
	deflt string
	// domain tells that the type is a domain, which may have a default.
	domain bool

	value   any    // of the driver
	dbType  string // what the driver calls its type
	changed bool   // by the last run
}

func newVariable(src, role string, d *psql.Variable) *variable {
	typ := d.Type.Of(src)
	v := &variable{
		role: role, name: d.Name.Name, sql: d.Name.Of(src), typ: typ,
		plain: typ, full: typ, deflt: d.Default.Of(src), domain: isDomain(typ),
	}
	if v.domain {
		v.plain = "TYPE OF " + typ
	}
	if d.NotNull {
		v.full += " NOT NULL"
	}
	if d.Collate.Name != "" {
		collate := " COLLATE " + d.Collate.Of(src)
		v.plain += collate
		v.full += collate
	}
	return v
}

// set stores a value from the server.
func (v *variable) set(value any, dbType string) {
	if !reflect.DeepEqual(v.value, value) {
		v.changed = true
	}
	v.value, v.dbType = value, dbType
}

// builtin are the types of one word.
var builtin = []string{
	"SMALLINT", "INT", "INTEGER", "BIGINT", "INT128", "FLOAT", "REAL", "DECFLOAT", "NUMERIC", "DECIMAL", "DEC",
	"DATE", "TIME", "TIMESTAMP", "BOOLEAN", "CHAR", "CHARACTER", "VARCHAR", "NCHAR", "BINARY", "VARBINARY", "BLOB",
}

func isDomain(typ string) bool {
	toks := significant(typ)
	if len(toks) != 1 {
		return false
	}
	return toks[0].Kind == sqlparse.QuotedIdent || !slices.Contains(builtin, toks[0].Upper())
}

// significant are the tokens without spaces and comments.
func significant(src string) []sqlparse.Token {
	return slices.DeleteFunc(sqlparse.Lex(src), func(t sqlparse.Token) bool {
		return t.Kind == sqlparse.Space || t.Kind == sqlparse.Comment
	})
}

// nameOf is the name a token may refer to: X, "X" or :X.
func nameOf(t sqlparse.Token) string {
	if t.Kind == sqlparse.NamedParam {
		return strings.ToUpper(t.Text[1:])
	}
	name, _ := t.Name()
	return name
}

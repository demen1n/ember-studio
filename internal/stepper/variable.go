package stepper

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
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
	arg  string // of a parameter: what its value is called in the arguments of Start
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
		role: role, name: d.Name.Name, arg: d.Name.Name, sql: d.Name.Of(src), typ: typ,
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

// bindInputs tells the parameters of an EXECUTE BLOCK what they are given:
// NAME for :name, "1", "2"... for ?, as sqlparse.Prepare calls them. Two of
// them may share a :name.
func bindInputs(vars []*variable) error {
	marks := 0
	for _, v := range vars {
		if v.role != RoleIn {
			continue
		}
		toks := significant(v.deflt)
		switch {
		case len(toks) == 1 && toks[0].Kind == sqlparse.Placeholder:
			marks++
			v.arg = strconv.Itoa(marks)
		case len(toks) == 1 && toks[0].Kind == sqlparse.NamedParam:
			v.arg = strings.ToUpper(toks[0].Text[1:])
		default:
			return fmt.Errorf("параметру %s блока нужно значение: = ? или = :имя", v.name)
		}
		v.deflt = "" // it is no expression of the server
	}
	return nil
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

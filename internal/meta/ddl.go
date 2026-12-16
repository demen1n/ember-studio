package meta

import (
	"errors"
	"fmt"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// Kind names an object type, as used by the explorer and the API.
type Kind string

// Object kinds.
const (
	KindTable     Kind = "table"
	KindView      Kind = "view"
	KindProcedure Kind = "procedure"
	KindFunction  Kind = "function"
	KindPackage   Kind = "package"
	KindTrigger   Kind = "trigger"
	KindGenerator Kind = "generator"
	KindException Kind = "exception"
	KindDomain    Kind = "domain"
	KindRole      Kind = "role"
	KindIndex     Kind = "index"
)

// ErrNotFound is returned for an object that is not in the schema.
var ErrNotFound = errors.New("object not found")

// Statement is one DDL statement without its terminator.
type Statement struct {
	SQL  string
	PSQL bool // contains PSQL: a script needs SET TERM around it
}

// Render joins statements into a script runnable by isql: PSQL statements
// are wrapped in SET TERM ^ ;.
func Render(stmts []Statement) string {
	var b strings.Builder
	inTerm := false
	for _, st := range stmts {
		if st.PSQL != inTerm {
			if st.PSQL {
				b.WriteString("SET TERM ^ ;\n\n")
			} else {
				b.WriteString("SET TERM ; ^\n\n")
			}
			inTerm = st.PSQL
		}
		b.WriteString(st.SQL)
		if st.PSQL {
			b.WriteString("^\n\n")
		} else {
			b.WriteString(";\n\n")
		}
	}
	if inTerm {
		b.WriteString("SET TERM ; ^\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func stmt(format string, args ...any) Statement {
	return Statement{SQL: fmt.Sprintf(format, args...)}
}

func psql(format string, args ...any) Statement {
	return Statement{SQL: fmt.Sprintf(format, args...), PSQL: true}
}

// q is a short alias: every identifier in DDL is quoted through it.
func q(name string) string { return fbtypes.QuoteIdent(name) }

func quoteList(names []string) string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = q(n)
	}
	return strings.Join(out, ", ")
}

// parens wraps an expression in parentheses unless the catalog kept them.
func parens(expr string) string {
	expr = strings.TrimSpace(expr)
	if strings.HasPrefix(expr, "(") && strings.HasSuffix(expr, ")") && balanced(expr[1:len(expr)-1]) {
		return expr
	}
	return "(" + expr + ")"
}

// balanced reports whether parentheses in s never close more than they open.
func balanced(s string) bool {
	depth := 0
	for _, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

// TypeSQL renders a data type for display, with its character set when it
// differs from the database default.
func (s *Schema) TypeSQL(t DataType) string {
	return s.typeSQL(t)
}

// typeSQL renders a data type with its character set when it differs from
// the database default.
func (s *Schema) typeSQL(t DataType) string {
	out := t.SQL()
	if t.Charset != "" && t.Charset != s.Charset {
		out += " CHARACTER SET " + q(t.Charset)
	}
	return out
}

func collate(c string) string {
	if c == "" {
		return ""
	}
	return " COLLATE " + q(c)
}

// CreateScript returns the DDL of one object. Tables come with their
// constraints, indices, triggers and comments; routines as CREATE OR ALTER.
func (s *Schema) CreateScript(kind Kind, name string) ([]Statement, error) {
	if !s.Has(kind, name) {
		return nil, fmt.Errorf("%w: %s %s", ErrNotFound, kind, name)
	}
	if err := s.hasBodies(kind, name); err != nil {
		return nil, err
	}

	switch kind {
	case KindTable:
		return s.tableScript(s.table(name)), nil
	case KindView:
		return s.viewScript(s.view(name)), nil
	case KindProcedure:
		return s.procedureScript(s.procedure(name)), nil
	case KindFunction:
		return s.functionScript(s.function(name)), nil
	case KindPackage:
		return s.packageScript(s.pkg(name)), nil
	case KindTrigger:
		return s.triggerScript(s.trigger(name)), nil
	case KindGenerator:
		return s.generatorScript(s.generator(name)), nil
	case KindException:
		return s.exceptionScript(s.exception(name)), nil
	case KindDomain:
		return s.domainScript(s.domain(name)), nil
	case KindRole:
		return s.roleScript(s.role(name)), nil
	default: // KindIndex
		return s.indexScript(s.index(name)), nil
	}
}

// dropWords are the DROP keywords of each kind.
var dropWords = map[Kind]string{
	KindTable: "TABLE", KindView: "VIEW", KindProcedure: "PROCEDURE", KindFunction: "FUNCTION",
	KindPackage: "PACKAGE", KindTrigger: "TRIGGER", KindGenerator: "SEQUENCE",
	KindException: "EXCEPTION", KindDomain: "DOMAIN", KindRole: "ROLE", KindIndex: "INDEX",
}

// DropScript returns the DROP statement of one object.
func (s *Schema) DropScript(kind Kind, name string) ([]Statement, error) {
	if !s.Has(kind, name) {
		return nil, fmt.Errorf("%w: %s %s", ErrNotFound, kind, name)
	}
	word := dropWords[kind]
	if kind == KindFunction && s.function(name).IsUDF() {
		word = "EXTERNAL FUNCTION"
	}
	return []Statement{stmt("DROP %s %s", word, q(name))}, nil
}

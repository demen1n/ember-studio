package sqlparse

import "slices"

// Action is what the editor does with a statement.
type Action int

// Actions.
const (
	Exec     Action = iota // run, report affected rows
	Query                  // run, show a result set
	Commit                 // commit the editor transaction
	Rollback               // roll back the editor transaction
	Rejected               // isql command or SET TERM: not for the SQL editor
)

// Class describes a statement.
type Class struct {
	Action Action
	// DDL marks statements that change metadata.
	DDL bool
	// PSQL marks statements with a PSQL body, where :name is a variable.
	PSQL bool
	// Verb is the first keyword, upper case, for messages and history.
	Verb string
}

var ddlVerbs = map[string]bool{
	"CREATE": true, "ALTER": true, "DROP": true, "RECREATE": true, "COMMENT": true,
	"GRANT": true, "REVOKE": true, "DECLARE": true,
}

// isqlCommands are client-side commands of isql, not SQL.
var isqlCommands = map[string]bool{
	"SHOW": true, "INPUT": true, "OUTPUT": true, "QUIT": true, "EXIT": true,
	"CONNECT": true, "EDIT": true, "HELP": true, "SHELL": true,
}

// Classify tells what kind of statement stmt is.
func Classify(stmt string) Class {
	words := keywords(stmt, 3)
	w := func(i int) string {
		if i < len(words) {
			return words[i]
		}
		return ""
	}

	c := Class{Verb: w(0), PSQL: isPSQLHeader(words)}
	switch c.Verb {
	case "SELECT", "WITH":
		c.Action = Query
	case "EXECUTE":
		if w(1) == "PROCEDURE" || w(1) == "BLOCK" && hasTopLevel(stmt, "RETURNS") {
			c.Action = Query
		}
	case "COMMIT":
		c.Action = transactionEnd(stmt, Commit)
	case "ROLLBACK":
		c.Action = transactionEnd(stmt, Rollback)
	case "SET":
		c.Action, c.DDL = setStatement(w(1), w(2))
	default:
		c.DDL = ddlVerbs[c.Verb]
		if isqlCommands[c.Verb] {
			c.Action = Rejected
		}
	}
	if c.Action == Exec && !c.PSQL && hasTopLevel(stmt, "RETURNING") {
		c.Action = Query
	}
	return c
}

// transactionEnd accepts COMMIT [WORK] and ROLLBACK [WORK]; RETAINING and
// savepoints go to the server as they are.
func transactionEnd(stmt string, a Action) Action {
	words := keywords(stmt, 3)
	if len(words) == 1 || len(words) == 2 && words[1] == "WORK" {
		return a
	}
	return Exec
}

// EndsTransaction tells whether stmt makes the changes of the transaction
// final, Commit, or drops them, Rollback; Exec for the others. RETAINING does
// so too, a rollback to a savepoint does not.
func EndsTransaction(stmt string) Action {
	words := keywords(stmt, 3)
	switch {
	case len(words) == 0:
		return Exec
	case words[0] == "COMMIT":
		return Commit
	case words[0] == "ROLLBACK" && !slices.Contains(words, "TO"):
		return Rollback
	}
	return Exec
}

func setStatement(second, third string) (Action, bool) {
	if second == "TIME" && third == "ZONE" {
		return Exec, false // SET TIME ZONE is SQL, SET TIME is isql
	}
	switch second {
	case "GENERATOR", "STATISTICS":
		return Exec, true
	case "TERM", "TRANSACTION", "SQL", "AUTODDL", "NAMES", "LIST", "COUNT", "STATS", "PLAN", "PLANONLY", "ECHO", "HEADING", "BAIL", "TIME", "WARNINGS", "BLOBDISPLAY", "ROWCOUNT", "EXPLAIN":
		return Rejected, false
	default:
		return Exec, false // SET ROLE, SET BIND, SET TIME ZONE...
	}
}

// keywords returns up to n leading identifiers of stmt in upper case.
func keywords(stmt string, n int) []string {
	var out []string
	for _, t := range Lex(stmt) {
		if t.Kind == Space || t.Kind == Comment {
			continue
		}
		if t.Kind != Ident || len(out) == n {
			break
		}
		out = append(out, t.Upper())
	}
	return out
}

// hasTopLevel reports whether keyword kw appears outside parentheses.
func hasTopLevel(stmt, kw string) bool {
	depth := 0
	for _, t := range Lex(stmt) {
		switch {
		case t.Kind == Punct && t.Text == "(":
			depth++
		case t.Kind == Punct && t.Text == ")":
			depth--
		case depth == 0 && t.Is(kw):
			return true
		}
	}
	return false
}

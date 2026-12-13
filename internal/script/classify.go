package script

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// isqlSettings are isql display settings: they do not change what the
// script does and are skipped.
var isqlSettings = map[string]bool{
	"ECHO": true, "LIST": true, "STATS": true, "COUNT": true, "HEADING": true, "PLAN": true,
	"PLANONLY": true, "BAIL": true, "WARNINGS": true, "WNG": true, "BLOB": true, "BLOBDISPLAY": true,
	"WIDTH": true, "TIME": true, "ROWCOUNT": true, "SQLDA_DISPLAY": true, "EXPLAIN": true,
	"PER_TABLE_STATS": true, "KEEP_TRAN_PARAMS": true, "MAXROWS": true, "EXEC_PATH_DISPLAY": true,
}

// objectWords name the object of a DDL statement.
var objectWords = map[string]bool{
	"TABLE": true, "VIEW": true, "PROCEDURE": true, "FUNCTION": true, "TRIGGER": true, "PACKAGE": true,
	"INDEX": true, "DOMAIN": true, "EXCEPTION": true, "SEQUENCE": true, "GENERATOR": true, "ROLE": true,
	"COLLATION": true, "MAPPING": true, "USER": true, "SHADOW": true, "FILTER": true, "DATABASE": true,
	"CHARACTER": true, "CONSTRAINT": true, "COLUMN": true, "PARAMETER": true,
}

// classify tells what a statement of a script is.
func classify(sql string) Item {
	it := Item{Kind: Exec, SQL: sql}
	w := words(sql, 6)
	word := func(i int) string {
		if i < len(w) {
			return w[i]
		}
		return ""
	}

	if word(0) == "SET" {
		if set, ok := setCommand(it, word(1), word(2)); ok {
			return set
		}
	}
	if (word(0) == "CREATE" || word(0) == "DROP") && word(1) == "DATABASE" || word(0) == "CONNECT" {
		return unsupported(it, "база выбирается подключением, а не скриптом")
	}

	if k, ok := txEnd(w); ok {
		it.Kind = k
		return it
	}

	c := sqlparse.Classify(sql)
	switch c.Action {
	case sqlparse.Commit:
		it.Kind = Commit
	case sqlparse.Rollback:
		it.Kind = Rollback
	case sqlparse.Rejected:
		return unsupported(it, "команда isql "+word(0)+" не поддерживается")
	default:
		it.DDL = c.DDL
		if it.DDL {
			it.Op, it.Object = ddlOp(w)
		}
	}
	return it
}

// setCommand handles the SET commands of isql; ok is false for SQL ones
// such as SET GENERATOR or SET TIME ZONE.
func setCommand(it Item, second, third string) (Item, bool) {
	switch {
	case second == "TERM":
		return setTerm(it), true
	case second == "AUTODDL" || second == "AUTO":
		it.Kind, it.On = AutoDDL, third != "OFF"
		return it, true
	case second == "NAMES":
		return ignored(it, "кодировка соединения задаётся в профиле подключения"), true
	case second == "SQL" && third == "DIALECT":
		return sqlDialect(it, it.SQL), true
	case second == "TRANSACTION":
		return unsupported(it, "транзакцией управляет исполнитель скрипта: COMMIT, ROLLBACK, SET AUTODDL"), true
	case isqlSettings[second] && (second != "TIME" || third != "ZONE"):
		return ignored(it, "настройка вывода isql"), true
	default:
		return it, false
	}
}

func setTerm(it Item) Item {
	toks := sqlparse.Lex(it.SQL)
	seen := 0
	for _, t := range toks {
		if t.Kind == sqlparse.Space || t.Kind == sqlparse.Comment {
			continue
		}
		seen++
		if seen == 2 { // TERM
			term := strings.TrimSpace(it.SQL[t.End:])
			if term == "" || strings.ContainsAny(term, " \t\r\n'\"") {
				return unsupported(it, "SET TERM без терминатора")
			}
			it.Kind, it.Note = SetTerm, term
			return it
		}
	}
	return unsupported(it, "SET TERM без терминатора")
}

func sqlDialect(it Item, sql string) Item {
	if strings.HasSuffix(strings.TrimSpace(sql), "3") {
		return ignored(it, "диалект 3 — единственный поддерживаемый")
	}
	return unsupported(it, "поддерживается только диалект 3")
}

func ignored(it Item, note string) Item {
	it.Kind, it.Note = Ignored, note
	return it
}

func unsupported(it Item, note string) Item {
	it.Kind, it.Note = Unsupported, note
	return it
}

// txEnd recognizes COMMIT and ROLLBACK [WORK] [RETAIN[ING]]: in a script
// both end the script transaction; ROLLBACK TO SAVEPOINT is a statement.
func txEnd(w []string) (Kind, bool) {
	if len(w) == 0 || len(w) > 3 {
		return 0, false
	}
	for _, x := range w[1:] {
		if x != "WORK" && x != "RETAIN" && x != "RETAINING" {
			return 0, false
		}
	}
	switch w[0] {
	case "COMMIT":
		return Commit, true
	case "ROLLBACK":
		return Rollback, true
	default:
		return 0, false
	}
}

// ddlOp finds the operation and the object of a DDL statement:
// CREATE OR ALTER / PROCEDURE, ALTER / TABLE, CREATE / INDEX for CREATE
// UNIQUE DESC INDEX.
func ddlOp(w []string) (op, object string) {
	if len(w) == 0 {
		return "", ""
	}
	op = w[0]
	rest := w[1:]
	if op == "CREATE" && len(w) > 2 && w[1] == "OR" && w[2] == "ALTER" {
		op, rest = "CREATE OR ALTER", w[3:]
	}
	if op == "COMMENT" && len(rest) > 0 && rest[0] == "ON" {
		rest = rest[1:]
	}
	for _, x := range rest {
		if objectWords[x] {
			return op, x
		}
	}
	return op, ""
}

// words returns up to n leading identifiers of sql, upper case.
func words(sql string, n int) []string {
	var out []string
	for _, t := range sqlparse.Lex(sql) {
		if t.Kind == sqlparse.Space || t.Kind == sqlparse.Comment {
			continue
		}
		if t.Kind != sqlparse.Ident || len(out) == n {
			break
		}
		out = append(out, t.Upper())
	}
	return out
}

package complete

import (
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// phrases are the words that can only follow a word.
var phrases = map[string][]string{
	"GROUP":     {"BY"},
	"ORDER":     {"BY"},
	"PARTITION": {"BY"},
	"STARTING":  {"WITH"},
	"IS":        {"NULL", "NOT NULL", "DISTINCT FROM", "NOT DISTINCT FROM", "TRUE", "FALSE"},
}

// joinPhrases are those inside FROM: elsewhere LEFT and RIGHT are functions.
var joinPhrases = map[string][]string{
	"LEFT":    {"JOIN", "OUTER JOIN"},
	"RIGHT":   {"JOIN", "OUTER JOIN"},
	"FULL":    {"JOIN", "OUTER JOIN"},
	"INNER":   {"JOIN"},
	"CROSS":   {"JOIN"},
	"NATURAL": {"JOIN"},
	"OUTER":   {"JOIN"},
}

// startPhrases are those at the start of a statement.
var startPhrases = map[string][]string{
	"INSERT":  {"INTO"},
	"MERGE":   {"INTO"},
	"DELETE":  {"FROM"},
	"EXECUTE": {"PROCEDURE", "BLOCK", "STATEMENT"},
}

// phrase returns the words that can only follow the ones typed: BY after
// GROUP, JOIN after LEFT. nil if the last word leaves a choice.
func phrase(before []sqlparse.Token) []string {
	n := len(before)
	if n == 0 || before[n-1].Kind != sqlparse.Ident {
		return nil
	}
	p, pp := upper(before, n-1), upper(before, n-2)
	if pp == "." || p == "IS" && before[0].Is("COMMENT") { // COMMENT ON ... IS 'text'
		return nil
	}
	if words, ok := phrases[p]; ok {
		return words
	}
	if words, ok := joinPhrases[p]; ok {
		switch clause, _ := clauseAt(before); clause {
		case "FROM", "JOIN", "ON", "USING":
			return words
		}
		return nil
	}
	if n == 1 || startsStatement[pp] {
		return startPhrases[p]
	}
	return nil
}

// startsStatement are the words a PSQL statement may follow.
var startsStatement = map[string]bool{";": true, "BEGIN": true, "THEN": true, "DO": true, "ELSE": true}

// Words after a complete relation, value or condition, the likely first.
var (
	expressionStart = []string{
		"CASE", "NOT", "EXISTS", "DISTINCT", "NULL", "SELECT", "FIRST", "CURRENT_DATE", "CURRENT_TIMESTAMP", "TRUE", "FALSE",
	}
	afterRelation = []string{
		"JOIN", "LEFT JOIN", "INNER JOIN", "WHERE", "GROUP BY", "ORDER BY", "AS", "RIGHT JOIN", "FULL JOIN",
		"CROSS JOIN", "UNION ALL", "UNION", "ROWS", "WITH LOCK", "PLAN", "FOR UPDATE", "RETURNING", "SET",
	}
	predicates = []string{
		"IS NULL", "IS NOT NULL", "IN", "LIKE", "BETWEEN", "CONTAINING", "STARTING WITH", "NOT", "SIMILAR TO",
		"IS DISTINCT FROM",
	}
	afterWhere  = []string{"AND", "OR", "GROUP BY", "ORDER BY", "UNION ALL", "UNION", "ROWS", "WITH LOCK", "RETURNING", "PLAN"}
	afterOn     = []string{"AND", "JOIN", "LEFT JOIN", "INNER JOIN", "WHERE", "OR", "GROUP BY", "ORDER BY", "RIGHT JOIN", "FULL JOIN", "CROSS JOIN"}
	afterHaving = []string{"AND", "OR", "ORDER BY", "UNION ALL", "UNION", "ROWS"}
	afterGroup  = []string{"HAVING", "ORDER BY", "UNION ALL", "UNION", "ROWS"}
	afterOrder  = []string{"DESC", "ASC", "NULLS LAST", "NULLS FIRST", "ROWS", "OFFSET", "FETCH FIRST", "WITH LOCK"}
	afterSelect = []string{"FROM", "AS", "OVER", "WHEN", "THEN", "ELSE", "END", "INTO"}
	afterOther  = []string{
		"AND", "OR", "AS", "FROM", "WHERE", "JOIN", "LEFT JOIN", "INNER JOIN", "ON", "ORDER BY", "GROUP BY", "HAVING",
		"IS NULL", "IS NOT NULL", "IN", "NOT", "LIKE", "BETWEEN", "CONTAINING", "STARTING WITH", "THEN", "ELSE", "END",
		"UNION", "UNION ALL", "ASC", "DESC", "ROWS", "SET", "VALUES", "RETURNING",
	}
)

// follow lists the words that go on after the end of before in clause.
func follow(before []sqlparse.Token, clause string) []string {
	conditions := func(after []string) []string {
		if comparisonDone(before) {
			return append(append([]string{}, after...), predicates...)
		}
		return append(append([]string{}, predicates...), after...)
	}
	switch clause {
	case "FROM":
		return afterRelation
	case "JOIN":
		if unconditionalJoin(before) {
			return afterRelation
		}
		return []string{"ON", "AS", "USING"}
	case "ON":
		return conditions(afterOn)
	case "WHERE":
		return conditions(afterWhere)
	case "HAVING":
		return conditions(afterHaving)
	case "BY":
		if groupBy(before) {
			return afterGroup
		}
		return afterOrder
	case "SELECT":
		return afterSelect
	case "UPDATE":
		return []string{"SET", "AS"}
	case "SET":
		return []string{"WHERE", "RETURNING", "ROWS", "ORDER BY"}
	case "INTO":
		return []string{"VALUES", "SELECT", "DEFAULT VALUES", "USING", "AS"}
	default:
		return afterOther
	}
}

func groupBy(before []sqlparse.Token) bool {
	depth := 0
	for i := len(before) - 1; i > 0; i-- {
		switch {
		case isPunct(before[i], ")"):
			depth++
		case isPunct(before[i], "("):
			depth--
		case depth <= 0 && before[i].Is("BY"):
			return before[i-1].Is("GROUP")
		}
	}
	return false
}

// comparisonDone tells "a.id = 5" from "a.id", which still needs an
// operator. It is a guess for the order of the list only.
func comparisonDone(before []sqlparse.Token) bool {
	i := len(before) - 1
	if i < 0 || isPunct(before[i], ")") || before[i].Is("NULL") {
		return true
	}
	for i >= 2 && isPunct(before[i-1], ".") {
		i -= 2
	}
	switch upper(before, i-1) {
	case "=", "<", ">", "<=", ">=", "<>", "!=", "^=", "~=", "+", "-", "*", "/", "||",
		"LIKE", "CONTAINING", "WITH", "TO", "FROM", "ESCAPE":
		return true
	case "AND":
		return between(before[:i-1])
	}
	return false
}

// between reports whether the AND after before belongs to BETWEEN.
func between(before []sqlparse.Token) bool {
	for i := len(before) - 1; i >= 0 && i >= len(before)-5; i-- {
		switch upper(before, i) {
		case "BETWEEN":
			return true
		case "AND", "OR", "WHERE", "ON":
			return false
		}
	}
	return false
}

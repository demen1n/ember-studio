package meta

import "database/sql"

// Security says whose rights a routine, a trigger or the triggers of a
// table run with (FB 4+). Empty is what the server does by itself: the
// default of the database or, for a trigger, of its table.
type Security string

// Values of Security.
const (
	Definer Security = "DEFINER"
	Invoker Security = "INVOKER"
)

// line renders the clause on a line of its own, after a header.
func (sec Security) line() string {
	if sec == "" {
		return ""
	}
	return "\n" + sec.SQL()
}

// SQL renders the clause, empty for no choice.
func (sec Security) SQL() string {
	if sec == "" {
		return ""
	}
	return "SQL SECURITY " + string(sec)
}

// security is the column of a system table that securityOf reads.
func (l *loader) security() string {
	if l.version.AtLeast(4, 0) {
		return "rdb$sql_security"
	}
	return "cast(null as smallint)"
}

func securityOf(definer sql.NullBool) Security {
	switch {
	case !definer.Valid:
		return ""
	case definer.Bool:
		return Definer
	default:
		return Invoker
	}
}

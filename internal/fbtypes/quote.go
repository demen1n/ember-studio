package fbtypes

import "strings"

// QuoteIdent returns name as it must appear in SQL: bare when it is a
// regular upper-case identifier and not a reserved word, otherwise in double
// quotes with inner quotes doubled. Every identifier in generated SQL goes
// through this function.
func QuoteIdent(name string) string {
	if isRegular(name) {
		if _, ok := reserved[name]; !ok {
			return name
		}
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// isRegular reports whether name matches [A-Z][A-Z0-9_$]*.
func isRegular(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
		case i > 0 && (r >= '0' && r <= '9' || r == '_' || r == '$'):
		default:
			return false
		}
	}
	return true
}

// QuoteString returns s as an SQL string literal.
func QuoteString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// IsReserved reports whether word (any case) is a reserved word of Firebird.
func IsReserved(word string) bool {
	_, ok := reserved[strings.ToUpper(word)]
	return ok
}

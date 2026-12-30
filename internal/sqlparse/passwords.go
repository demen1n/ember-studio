package sqlparse

import (
	"strings"
	"unicode/utf8"
)

// passwordMask stands for a password in a text that is kept.
const passwordMask = "'***'"

// MaskPasswords replaces the literals after PASSWORD, as in CREATE USER and
// EXECUTE STATEMENT ... AS USER, also inside of a literal with dynamic SQL.
// It returns the masked text and what was replaced, without the quotes.
func MaskPasswords(sql string) (masked string, secrets []string) {
	if !strings.Contains(strings.ToUpper(sql), "PASSWORD") {
		return sql, nil
	}
	user := aboutUser(sql)
	var b strings.Builder
	after := false // PASSWORD goes right before
	for _, t := range Lex(sql) {
		text := t.Text
		switch {
		case t.Kind == Space || t.Kind == Comment:
			b.WriteString(text)
			continue
		case after && (t.Kind == String || user && t.Kind == QuotedIdent):
			// An empty one is no secret: "... password ''' || :p".
			if secret := literalText(text); secret != "" {
				secrets = append(secrets, secret)
				text = passwordMask
			}
		case t.Kind == String:
			var found []string
			text, found = maskInside(text)
			secrets = append(secrets, found...)
		}
		b.WriteString(text)
		after = t.Is("PASSWORD")
	}
	return b.String(), secrets
}

// maskInside masks the dynamic SQL in a string, 'text' or q'{text}'.
func maskInside(text string) (masked string, secrets []string) {
	if open, inner, end, ok := splitAlt(text); ok {
		m, found := MaskPasswords(inner)
		return open + m + end, found
	}
	if !strings.HasPrefix(text, "'") {
		return text, nil // x'ABCD'
	}
	m, found := MaskPasswords(strings.ReplaceAll(strings.TrimSuffix(text[1:], "'"), "''", "'"))
	if len(found) == 0 {
		return text, nil
	}
	return "'" + strings.ReplaceAll(m, "'", "''") + "'", found
}

// literalText is what stands between the quotes of a string or a quoted name.
func literalText(text string) string {
	if _, inner, _, ok := splitAlt(text); ok {
		return inner
	}
	return strings.ReplaceAll(strings.Trim(text, `'"`), "''", "'")
}

// splitAlt splits q'{text}'; end is empty when the string is not closed.
func splitAlt(s string) (open, inner, end string, ok bool) {
	if len(s) < 3 || s[1] != '\'' || s[0] != 'q' && s[0] != 'Q' {
		return "", "", "", false
	}
	delim, size := utf8.DecodeRuneInString(s[2:])
	from := 2 + size
	inner, closed := strings.CutSuffix(s[from:], altEnd(delim))
	if closed {
		end = altEnd(delim)
	}
	return s[:from], inner, end, true
}

// aboutUser recognizes CREATE, ALTER, CREATE OR ALTER and RECREATE USER, and
// ALTER CURRENT USER.
func aboutUser(sql string) bool {
	for i, w := range keywords(sql, 4) {
		if i > 0 && w == "USER" {
			return true
		}
	}
	return false
}

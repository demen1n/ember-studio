package sqlparse

import "strings"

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
			if secret := strings.ReplaceAll(strings.Trim(text, `'"`), "''", "'"); secret != "" {
				secrets = append(secrets, secret)
				text = passwordMask
			}
		case t.Kind == String && strings.HasPrefix(text, "'"):
			inner := strings.ReplaceAll(strings.TrimSuffix(text[1:], "'"), "''", "'")
			if m, found := MaskPasswords(inner); len(found) > 0 {
				text = "'" + strings.ReplaceAll(m, "'", "''") + "'"
				secrets = append(secrets, found...)
			}
		}
		b.WriteString(text)
		after = t.Is("PASSWORD")
	}
	return b.String(), secrets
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

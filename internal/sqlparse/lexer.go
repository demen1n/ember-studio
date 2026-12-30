// Package sqlparse is a lexer for Firebird SQL and PSQL with the helpers the
// editor needs: statement boundaries, parameters and statement kinds.
package sqlparse

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind is the kind of a token.
type Kind int

// Token kinds.
const (
	Space       Kind = iota
	Comment          // -- line or /* block */
	Ident            // regular identifier or keyword
	QuotedIdent      // "Name"
	String           // 'text', q'{text}', x'ABCD'
	Number           // 12, 1.5, 1e3, 0xFF
	NamedParam       // :name
	Placeholder      // ?
	Punct            // operators and punctuation
)

// Token is a lexeme with its byte offsets in the source.
type Token struct {
	Kind  Kind
	Text  string
	Start int
	End   int
}

// Upper returns the text of an identifier in upper case, for keyword checks.
func (t Token) Upper() string {
	if t.Kind != Ident {
		return ""
	}
	return strings.ToUpper(t.Text)
}

// Is reports whether the token is the keyword kw (upper case).
func (t Token) Is(kw string) bool {
	return t.Kind == Ident && strings.EqualFold(t.Text, kw)
}

// Name returns the object name a token stands for: upper case for a
// regular identifier, as written for a quoted one.
func (t Token) Name() (string, bool) {
	switch t.Kind {
	case Ident:
		return strings.ToUpper(t.Text), true
	case QuotedIdent:
		s := strings.TrimSuffix(strings.TrimPrefix(t.Text, `"`), `"`)
		return strings.ReplaceAll(s, `""`, `"`), true
	default:
		return "", false
	}
}

// Lex splits src into tokens. It never fails: an unterminated string or
// comment runs to the end of the source.
func Lex(src string) []Token {
	var out []Token
	for i := 0; i < len(src); {
		kind, n := scan(src[i:])
		out = append(out, Token{Kind: kind, Text: src[i : i+n], Start: i, End: i + n})
		i += n
	}
	return out
}

// scan returns the kind and byte length of the token at the start of s.
func scan(s string) (Kind, int) {
	if k, n, ok := scanQuoted(s); ok {
		return k, n
	}
	r, size := utf8.DecodeRuneInString(s)
	switch {
	case unicode.IsSpace(r):
		return Space, spanFunc(s, unicode.IsSpace)
	case strings.HasPrefix(s, "--"):
		return Comment, lineEnd(s)
	case strings.HasPrefix(s, "/*"):
		return Comment, blockCommentEnd(s)
	case r == ':' && len(s) > 1 && isIdentStart(rune(s[1])):
		return NamedParam, 1 + identEnd(s[1:])
	case r == '?':
		return Placeholder, 1
	case isIdentStart(r):
		return Ident, identEnd(s)
	case isNumberStart(s):
		return Number, numberEnd(s)
	default:
		return Punct, punctEnd(s, size)
	}
}

// scanQuoted handles strings and quoted identifiers.
func scanQuoted(s string) (Kind, int, bool) {
	switch {
	case s[0] == '\'':
		return String, quotedEnd(s, '\''), true
	case s[0] == '"':
		return QuotedIdent, quotedEnd(s, '"'), true
	case len(s) < 3 || s[1] != '\'':
		return 0, 0, false
	case s[0] == 'q' || s[0] == 'Q':
		return String, altStringEnd(s), true
	case s[0] == 'x' || s[0] == 'X':
		return String, 1 + quotedEnd(s[1:], '\''), true
	default:
		return 0, 0, false
	}
}

func isNumberStart(s string) bool {
	isDigit := func(b byte) bool { return b >= '0' && b <= '9' }
	return isDigit(s[0]) || s[0] == '.' && len(s) > 1 && isDigit(s[1])
}

func spanFunc(s string, f func(rune) bool) int {
	for i, r := range s {
		if !f(r) {
			return i
		}
	}
	return len(s)
}

func lineEnd(s string) int {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return i
	}
	return len(s)
}

func blockCommentEnd(s string) int {
	if i := strings.Index(s[2:], "*/"); i >= 0 {
		return i + 4
	}
	return len(s)
}

// quotedEnd returns the length of a quoted token; a doubled quote stays inside.
func quotedEnd(s string, quote byte) int {
	for i := 1; i < len(s); i++ {
		if s[i] != quote {
			continue
		}
		if i+1 < len(s) && s[i+1] == quote {
			i++
			continue
		}
		return i + 1
	}
	return len(s)
}

// altStringEnd handles q'<delim>text<delim>' literals (FB3+). Brackets pair
// up: q'{...}', q'(...)', q'[...]', q'<...>'.
func altStringEnd(s string) int {
	if len(s) < 3 {
		return len(s)
	}
	open, size := utf8.DecodeRuneInString(s[2:])
	end := altEnd(open)
	if i := strings.Index(s[2+size:], end); i >= 0 {
		return 2 + size + i + len(end)
	}
	return len(s)
}

// altEnd is what closes a q'...' literal opened with a delimiter.
func altEnd(open rune) string {
	switch open {
	case '(':
		return ")'"
	case '{':
		return "}'"
	case '[':
		return "]'"
	case '<':
		return ">'"
	}
	return string(open) + "'"
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func identEnd(s string) int {
	return spanFunc(s, func(r rune) bool {
		return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
	})
}

func numberEnd(s string) int {
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		return 2 + spanFunc(s[2:], func(r rune) bool { return unicode.Is(unicode.ASCII_Hex_Digit, r) })
	}
	i := spanFunc(s, func(r rune) bool { return r >= '0' && r <= '9' || r == '.' })
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if k := spanFunc(s[j:], func(r rune) bool { return r >= '0' && r <= '9' }); k > 0 {
			return j + k
		}
	}
	return i
}

// twoCharOps are the operators lexed as one token.
var twoCharOps = []string{"||", "<=", ">=", "<>", "!=", "^=", "~=", "!<", "!>", "^<", "^>", "~<", "~>"}

func punctEnd(s string, size int) int {
	for _, op := range twoCharOps {
		if strings.HasPrefix(s, op) {
			return len(op)
		}
	}
	return size
}

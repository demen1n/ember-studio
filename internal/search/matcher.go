// Package search finds text in database metadata: object sources, column
// expressions, exception messages and descriptions.
package search

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// ErrEmpty is returned for an empty search text.
var ErrEmpty = errors.New("empty search text")

// Options say what to look for and how.
type Options struct {
	Text          string   `json:"text"`
	CaseSensitive bool     `json:"caseSensitive"`
	WholeWords    bool     `json:"wholeWords"`
	Regex         bool     `json:"regex"`
	SkipComments  bool     `json:"skipComments"`
	Descriptions  bool     `json:"descriptions"` // also search object descriptions
	Kinds         []string `json:"kinds"`        // object kinds, see Kinds
}

// Hit is a match on one line of a text.
type Hit struct {
	Line   int    `json:"line"`   // from 1
	Column int    `json:"column"` // from 1, in UTF-16 code units, as Monaco counts
	Length int    `json:"length"` // in UTF-16 code units
	Text   string `json:"text"`   // the line, trimmed on the right
}

// Matcher finds the matches of Options in texts.
type Matcher struct {
	re           *regexp.Regexp
	skipComments bool
}

// identifier characters: Firebird names also take $.
const wordChars = `\p{L}\p{N}_$`

// NewMatcher compiles the options.
func NewMatcher(o Options) (*Matcher, error) {
	if o.Text == "" {
		return nil, ErrEmpty
	}
	p := o.Text
	if !o.Regex {
		p = regexp.QuoteMeta(p)
	}
	if o.WholeWords {
		// Go has no look-around: the word is the first group.
		p = `(?:^|[^` + wordChars + `])(` + p + `)(?:[^` + wordChars + `]|$)`
	} else {
		p = `(` + p + `)`
	}
	if !o.CaseSensitive {
		p = `(?i)` + p
	}
	re, err := regexp.Compile(p)
	if err != nil {
		return nil, fmt.Errorf("regular expression: %w", err)
	}
	return &Matcher{re: re, skipComments: o.SkipComments}, nil
}

// Find returns the matches in text, line by line.
func (m *Matcher) Find(text string) []Hit {
	scan := text
	if m.skipComments {
		scan = maskComments(text)
	}
	var hits []Hit
	start := 0
	for n := 1; start <= len(scan); n++ {
		end := strings.IndexByte(scan[start:], '\n')
		if end < 0 {
			end = len(scan)
		} else {
			end += start
		}
		hits = m.findLine(hits, n, text[start:end], scan[start:end])
		start = end + 1
	}
	return hits
}

// findLine adds the matches in one line; scan is the line with comments
// masked, orig the line as written.
func (m *Matcher) findLine(hits []Hit, n int, orig, scan string) []Hit {
	from := 0
	for from <= len(scan) {
		loc := m.re.FindStringSubmatchIndex(scan[from:])
		if loc == nil || loc[2] < 0 {
			break
		}
		s, e := from+loc[2], from+loc[3]
		if e == s { // an empty match finds nothing and would loop
			from += max(loc[1], 1)
			continue
		}
		hits = append(hits, Hit{
			Line:   n,
			Column: sqlparse.UTF16Offset(orig, s) + 1,
			Length: sqlparse.UTF16Offset(orig, e) - sqlparse.UTF16Offset(orig, s),
			Text:   strings.TrimRight(orig, " \t\r"),
		})
		// A whole word may share its delimiter with the next one.
		from = e
	}
	return hits
}

// maskComments replaces comments with spaces, keeping line breaks, so that
// offsets stay those of the text.
func maskComments(text string) string {
	var b []byte
	for _, t := range sqlparse.Lex(text) {
		if t.Kind != sqlparse.Comment {
			continue
		}
		if b == nil {
			b = []byte(text)
		}
		for i := t.Start; i < t.End; i++ {
			if b[i] != '\n' && b[i] != '\r' {
				b[i] = ' '
			}
		}
	}
	if b == nil {
		return text
	}
	return string(b)
}

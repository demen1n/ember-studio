package importer

import (
	"strings"
	"unicode"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// Field is a column of the target table.
type Field struct {
	Name      string       `json:"name"`
	Type      fbtypes.Type `json:"-"`
	TypeSQL   string       `json:"type"`
	NotNull   bool         `json:"notNull"`
	Generated bool         `json:"generated"` // identity or a default: may stay unmapped
	Triggered bool         `json:"triggered"` // a BEFORE INSERT trigger of the table may fill it
	ReadOnly  bool         `json:"readOnly"`  // computed or GENERATED ALWAYS: cannot be loaded
}

// Sources of a target field.
const (
	FromSkip      = "skip"
	FromColumn    = "column"
	FromConst     = "const"
	FromGenerator = "generator"
)

// FieldMap says where a target field takes its value.
type FieldMap struct {
	Field     string `json:"field"`
	Source    string `json:"source"`    // skip, column, const, generator
	Column    int    `json:"column"`    // index of the source column
	Value     string `json:"value"`     // constant text
	Generator string `json:"generator"` // sequence for NEXT VALUE FOR
}

// AutoMap maps fields to source columns of the same name, ignoring case,
// spaces and underscores; the others are skipped.
func AutoMap(columns []string, fields []Field) []FieldMap {
	byName := map[string]int{}
	for i, c := range columns {
		if _, dup := byName[key(c)]; !dup {
			byName[key(c)] = i
		}
	}
	out := make([]FieldMap, len(fields))
	for i, f := range fields {
		out[i] = FieldMap{Field: f.Name, Source: FromSkip}
		if col, ok := byName[key(f.Name)]; ok && !f.ReadOnly {
			out[i] = FieldMap{Field: f.Name, Source: FromColumn, Column: col}
		}
	}
	return out
}

func key(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '_' || r == '-' {
			return -1
		}
		return unicode.ToUpper(r)
	}, s)
}

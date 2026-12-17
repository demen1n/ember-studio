package api

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// FilterCond is a condition on a result column. Or joins it to the one
// before with OR; AND binds stronger, as in SQL.
type FilterCond struct {
	Or     bool   `json:"or"`
	Column string `json:"column"`
	Kind   string `json:"kind"` // number, date, time, timestamp, text, boolean, other
	Op     string `json:"op"`   // a key of filterOps or a test without a value
	Value  string `json:"value"`
}

// ErrBadFilter is returned for a condition that cannot be turned into SQL.
var ErrBadFilter = errors.New("bad filter condition")

var filterOps = map[string]string{
	"eq": "=", "ne": "<>", "gt": ">", "ge": ">=", "lt": "<", "le": "<=",
	"contains": "CONTAINING", "starts": "STARTING WITH",
}

var filterTests = map[string]string{
	"null": "IS NULL", "notNull": "IS NOT NULL", "true": "= TRUE", "false": "= FALSE",
}

var numberText = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// FilterSQL returns the conditions as the text of a WHERE clause, without
// the keyword, for showing and copying.
func (a *App) FilterSQL(conds []FilterCond) (string, error) {
	return filterSQL(conds)
}

func filterSQL(conds []FilterCond) (string, error) {
	var groups [][]string // joined with OR; the conditions of one with AND
	for i, c := range conds {
		s, err := c.sql()
		if err != nil {
			return "", fmt.Errorf("condition %d: %w", i, err)
		}
		if c.Or || len(groups) == 0 {
			groups = append(groups, nil)
		}
		last := len(groups) - 1
		groups[last] = append(groups[last], s)
	}
	parts := make([]string, len(groups))
	for i, g := range groups {
		parts[i] = strings.Join(g, " AND ")
		if len(g) > 1 && len(groups) > 1 {
			parts[i] = "(" + parts[i] + ")"
		}
	}
	return strings.Join(parts, " OR "), nil
}

func (c FilterCond) sql() (string, error) {
	col := fbtypes.QuoteIdent(c.Column)
	if test, ok := filterTests[c.Op]; ok {
		return col + " " + test, nil
	}
	op, ok := filterOps[c.Op]
	if !ok {
		return "", fmt.Errorf("op %q: %w", c.Op, ErrBadFilter)
	}
	switch c.Kind {
	case "number":
		if !numberText.MatchString(c.Value) {
			return "", fmt.Errorf("not a number: %w", ErrBadFilter)
		}
		return col + " " + op + " " + c.Value, nil
	case "date", "time", "timestamp":
		return col + " " + op + " " + strings.ToUpper(c.Kind) + " " + fbtypes.QuoteString(c.Value), nil
	case "text":
		return col + " " + op + " " + fbtypes.QuoteString(c.Value), nil
	default:
		return "", fmt.Errorf("kind %q: %w", c.Kind, ErrBadFilter)
	}
}

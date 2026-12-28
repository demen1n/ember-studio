package stepper

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/psql"
)

func TestQuerySource(t *testing.T) {
	t.Parallel()
	tests := []struct {
		query string
		span  string // empty for none
		name  string
		alias string
		args  int
		plain bool
	}{
		{"select i from rows_of(1, f(2)) r where r.i > 1", "rows_of(1, f(2)) r", "ROWS_OF", "r", 2, true},
		{"select i from rows_of", "rows_of", "ROWS_OF", "rows_of", 0, true},
		{"select x.i from pk.goods as x", "pk.goods as x", "GOODS", "x", 0, true},
		{"select i from pk.goods(3) where i = 1", "pk.goods(3)", "GOODS", "goods", 1, true},
		{`select "a" from "Rows"(:n) "R"`, `"Rows"(:n) "R"`, "Rows", `"R"`, 1, true},
		{"select left(s, 1) from p(1)", "p(1)", "P", "p", 1, true},
		{"select i from p(1) order by i", "p(1)", "P", "p", 1, false},
		{"select first 1 i from p(1)", "p(1)", "P", "p", 1, false},
		{"select distinct i from p(1)", "p(1)", "P", "p", 1, false},
		{"select coalesce(max(i), 0) from p(1)", "p(1)", "P", "p", 1, false},
		{"select i from p(1) a join t on t.id = a.i", "p(1) a", "P", "a", 1, false},
		{"select i from p(1), t", "p(1)", "P", "p", 1, false},
		{"select i from p(1) union all select 1 from t", "p(1)", "P", "p", 1, false},
		{"select (select 1 from t) from p(1)", "p(1)", "P", "p", 1, false},
		{"select i from p(1) rows 2", "", "", "", 0, false},
		{"select i from (select 1 i from t) a", "", "", "", 0, false},
		{"with a as (select 1 i from t) select i from a", "", "", "", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			t.Parallel()
			src := "for " + tt.query
			got := querySource(src, psql.Span{Start: 4, End: len(src)})
			if tt.span == "" {
				assert.True(t, got == nil || !got.plain)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tt.span, got.Of(src))
			assert.Equal(t, tt.name, got.name.Name)
			assert.Equal(t, tt.alias, got.alias)
			assert.Len(t, got.args, tt.args)
			assert.Equal(t, tt.plain, got.plain)
		})
	}
}

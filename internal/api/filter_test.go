package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilterSQL(t *testing.T) {
	t.Parallel()
	null := FilterCond{Column: "MODEL_NAME", Kind: "text", Op: "null"}
	count := FilterCond{Column: "COUNT", Kind: "number", Op: "ge", Value: "4"}
	or := func(c FilterCond) FilterCond { c.Or = true; return c }
	for _, tt := range []struct {
		name  string
		conds []FilterCond
		want  string
	}{
		{"none", nil, ""},
		{"and", []FilterCond{null, count}, `MODEL_NAME IS NULL AND "COUNT" >= 4`},
		{"or", []FilterCond{null, or(count)}, `MODEL_NAME IS NULL OR "COUNT" >= 4`},
		{"and binds stronger", []FilterCond{null, count, or(null)}, `(MODEL_NAME IS NULL AND "COUNT" >= 4) OR MODEL_NAME IS NULL`},
		{"the first or is dropped", []FilterCond{or(null)}, `MODEL_NAME IS NULL`},
		{"text", []FilterCond{{Column: "a b", Kind: "text", Op: "contains", Value: "it's"}}, `"a b" CONTAINING 'it''s'`},
		{"date", []FilterCond{{Column: "D", Kind: "date", Op: "lt", Value: "2024-01-02"}}, `D < DATE '2024-01-02'`},
		{"boolean", []FilterCond{{Column: "B", Kind: "boolean", Op: "false"}}, `B = FALSE`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := (&App{}).FilterSQL(tt.conds)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
	for _, c := range []FilterCond{
		{Column: "N", Kind: "number", Op: "eq", Value: "1 OR 1=1"},
		{Column: "N", Kind: "number", Op: "or", Value: "1"},
		{Column: "N", Kind: "other", Op: "eq", Value: "1"},
	} {
		_, err := (&App{}).FilterSQL([]FilterCond{c})
		require.ErrorIs(t, err, ErrBadFilter)
	}
}

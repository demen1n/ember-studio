package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlanDebug(t *testing.T) {
	t.Parallel()
	const before = "select 'я' from t;\n"
	tests := []struct {
		name, stmt string
		start      int // in stmt
		err        string
	}{
		{"a block", "execute block (a integer = :a) as begin a = 1; end", 0, ""},
		{"a query", "select 1 from t", -1, errDebugOnlyBlock.Error()},
		{"a call", "execute procedure p", -1, errDebugOnlyBlock.Error()},
		{"a procedure", "create procedure p as begin end", -1, errDebugOnlyBlock.Error()},
		{"an unknown statement", "execute block as\nbegin\n  frobnicate;\nend", 25, "Строка 4: "},
		{"no value", "execute block (a integer) as begin end", 0, "параметру A блока"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			at := len([]rune(before)) + 3
			p := (&App{}).PlanDebug(before+tt.stmt, at, at, at)
			if tt.start < 0 {
				assert.Equal(t, RunPlan{Error: tt.err}, p)
				return
			}
			assert.Equal(t, tt.stmt, p.SQL)
			assert.Equal(t, len([]rune(before))+tt.start, p.Start)
			if tt.err == "" {
				assert.Empty(t, p.Error)
			} else {
				assert.Contains(t, p.Error, tt.err)
			}
		})
	}
}

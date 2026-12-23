package ddl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestActions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		plan     Plan
		script   string
		danger   bool
		warnings int
	}{
		{"triggers off", SwitchTriggers([]string{"A", "b c"}, false), "ALTER TRIGGER A INACTIVE;\nALTER TRIGGER \"b c\" INACTIVE;\n", false, 0},
		{"triggers on", SwitchTriggers([]string{"A"}, true), "ALTER TRIGGER A ACTIVE;\n", false, 0},
		{"indices off", SwitchIndices([]string{"I"}, false), "ALTER INDEX I INACTIVE;\n", false, 0},
		{"nothing to switch", SwitchIndices(nil, true), "", false, 0},
		{"clear", ClearTable("T", nil, nil), "DELETE FROM T;\n", true, 0},
		{"clear with a trigger and a reference", ClearTable("T", []string{"TR"}, []string{"X (CASCADE)"}), "DELETE FROM T;\n", true, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.script, tt.plan.Script())
			assert.Equal(t, tt.danger, tt.plan.Dangerous())
			assert.Len(t, tt.plan.Warnings, tt.warnings)
		})
	}
}

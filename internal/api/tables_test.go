package api

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/ddl"
)

// The review dialog reads the length of every list: null broke the tab.
func TestListedPlanHasNoNull(t *testing.T) {
	t.Parallel()
	for name, p := range map[string]ddl.Plan{"empty": {}, "drop": ddl.DropTable("T")} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, err := json.Marshal(TablePlan{Plan: listed(p)}.Plan)
			require.NoError(t, err)
			assert.NotContains(t, string(b), "null")
		})
	}
}

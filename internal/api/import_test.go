package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

func TestImportTargetTriggered(t *testing.T) {
	t.Parallel()
	const beforeInsert, afterInsert, beforeUpdate, beforeInsertOrUpdate = 1, 2, 3, 17
	tests := []struct {
		name     string
		table    string
		rawType  int64
		inactive bool
		want     bool
	}{
		{name: "before insert", table: "T", rawType: beforeInsert, want: true},
		{name: "before insert or update", table: "T", rawType: beforeInsertOrUpdate, want: true},
		{name: "inactive", table: "T", rawType: beforeInsert, inactive: true},
		{name: "after insert", table: "T", rawType: afterInsert},
		{name: "before update", table: "T", rawType: beforeUpdate},
		{name: "of another table", table: "T2", rawType: beforeInsert},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			typ, ok := meta.DecodeTriggerType(tt.rawType)
			require.True(t, ok)
			s := &meta.Schema{
				Tables: []*meta.Table{{Name: "T", Fields: []*meta.Field{
					{Name: "POS", NotNull: true},
					{Name: "TOTAL", Computed: "(POS + 1)"},
				}}},
				Triggers: []*meta.Trigger{{Name: "TR", Table: tt.table, Type: typ, Inactive: tt.inactive}},
			}
			target, err := importTarget(s, "T")
			require.NoError(t, err)
			require.Len(t, target.Fields, 2)
			assert.True(t, target.Fields[0].NotNull)
			assert.Equal(t, tt.want, target.Fields[0].Triggered)
			assert.False(t, target.Fields[1].Triggered, "computed")
		})
	}
}

package meta

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTriggerHeader(t *testing.T) {
	t.Parallel()
	dml := TriggerType{Kind: TriggerDML, Phase: "BEFORE", Events: []string{"INSERT", "UPDATE"}}
	tests := []struct {
		name string
		f    TriggerForm
		want string
		err  bool
	}{
		{
			"table",
			TriggerForm{Name: "T_BI", Table: "Orders", Active: true, Type: dml, Position: 3},
			"CREATE OR ALTER TRIGGER T_BI FOR \"Orders\"\nACTIVE BEFORE INSERT OR UPDATE POSITION 3\n", false,
		},
		{
			"inactive",
			TriggerForm{Name: "T_BI", Table: "T", Type: dml},
			"CREATE OR ALTER TRIGGER T_BI FOR T\nINACTIVE BEFORE INSERT OR UPDATE POSITION 0\n", false,
		},
		{
			"database",
			TriggerForm{Name: "ON_C", Active: true, Type: TriggerType{Kind: TriggerDB, Events: []string{"CONNECT"}}},
			"CREATE OR ALTER TRIGGER ON_C\nACTIVE ON CONNECT POSITION 0\n", false,
		},
		{
			"ddl any",
			TriggerForm{Name: "D", Active: true, Type: TriggerType{Kind: TriggerDDL, Phase: "AFTER", Any: true}},
			"CREATE OR ALTER TRIGGER D\nACTIVE AFTER ANY DDL STATEMENT POSITION 0\n", false,
		},
		{"no name", TriggerForm{Table: "T", Type: dml}, "", true},
		{"no table", TriggerForm{Name: "X", Type: dml}, "", true},
		{"no phase", TriggerForm{Name: "X", Table: "T", Type: TriggerType{Events: []string{"INSERT"}}}, "", true},
		{"two db events", TriggerForm{Name: "X", Type: TriggerType{Kind: TriggerDB, Events: []string{"CONNECT", "DISCONNECT"}}}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := TriggerHeader(tt.f)
			if tt.err {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTemplates(t *testing.T) {
	t.Parallel()
	for _, k := range []Kind{KindProcedure, KindFunction, KindPackage, KindTrigger, KindView} {
		r, err := Template(k)
		require.NoError(t, err, k)
		assert.NotEmpty(t, r.Parts, k)
		assert.Empty(t, r.Name, k)
	}
	_, err := Template(KindTable)
	require.ErrorIs(t, err, ErrNotEditable)
}

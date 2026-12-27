package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

func actionSchema() *meta.Schema {
	return &meta.Schema{
		Tables:     []*meta.Table{{Name: "T"}},
		Triggers:   []*meta.Trigger{{Name: "TR", Table: "T"}},
		Generators: []*meta.Generator{{Name: "G"}},
		Exceptions: []*meta.Exception{{Name: "E"}},
		Roles:      []*meta.Role{{Name: "reader"}},
		Indices: []*meta.Index{
			{Name: "IX_OFF", Table: "T", Inactive: true},
			{Name: "IX_T", Table: "T"},
			{Name: "IX_U", Table: "U"},
			{Name: "PK_T", Table: "T", Constraint: "PK_T"},
			{Name: "RDB$INDEX_1", Table: "RDB$X", System: true},
		},
	}
}

func TestObjectPlan(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		kind                meta.Kind
		name, action, value string
		want                string // empty: an error
	}{
		{meta.KindGenerator, "G", actionValue, " -9223372036854775808 ", "SET GENERATOR G TO -9223372036854775808;\n"},
		{meta.KindGenerator, "G", actionValue, "1; drop table t", ""},
		{meta.KindGenerator, "NOPE", actionValue, "1", ""},
		{meta.KindException, "E", actionMessage, "it's", "ALTER EXCEPTION E 'it''s';\n"},
		{meta.KindTrigger, "TR", actionOff, "", "ALTER TRIGGER TR INACTIVE;\n"},
		{meta.KindIndex, "IX_OFF", actionOn, "", "ALTER INDEX IX_OFF ACTIVE;\n"},
		{meta.KindIndex, "IX_T", actionStatistics, "", "SET STATISTICS INDEX IX_T;\n"},
		{meta.KindTable, "T", actionStatistics, "", "SET STATISTICS INDEX IX_T;\nSET STATISTICS INDEX PK_T;\n"},
		{meta.KindIndex, "", actionStatistics, "", "SET STATISTICS INDEX IX_T;\nSET STATISTICS INDEX IX_U;\nSET STATISTICS INDEX PK_T;\n"},
		{meta.KindIndex, "", actionOff, "", ""},
		{meta.KindTable, "T", actionOff, "", ""},
	} {
		p, err := objectPlan(actionSchema(), tt.kind, tt.name, tt.action, tt.value)
		if tt.want == "" {
			require.Error(t, err, "%s %s %s", tt.kind, tt.name, tt.action)
			continue
		}
		require.NoError(t, err)
		assert.Equal(t, tt.want, p.Script())
	}
	p, err := objectPlan(actionSchema(), meta.KindIndex, "PK_T", actionOff, "")
	require.NoError(t, err)
	assert.NotEmpty(t, p.Blocked)
}

func TestNewGrants(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		kind meta.Kind
		in   GrantInput
		want string // empty: an error
	}{
		{meta.KindTable, GrantInput{"user", "ivan", []string{"UPDATE", "SELECT"}, false}, "GRANT SELECT, UPDATE ON T TO USER IVAN"},
		{meta.KindTable, GrantInput{"user", `"ivan"`, []string{"SELECT"}, true}, `GRANT SELECT ON T TO USER "ivan" WITH GRANT OPTION`},
		{meta.KindTable, GrantInput{"role", "reader", []string{"SELECT"}, false}, `GRANT SELECT ON T TO ROLE "reader"`},
		{meta.KindTable, GrantInput{"user", "public", []string{"SELECT"}, false}, "GRANT SELECT ON T TO PUBLIC"},
		{meta.KindTable, GrantInput{"user", `DOM\ivan`, []string{"SELECT"}, false}, `GRANT SELECT ON T TO USER "DOM\ivan"`},
		{meta.KindRole, GrantInput{"user", "IVAN", []string{meta.Member}, true}, "GRANT T TO USER IVAN WITH ADMIN OPTION"},
		{meta.KindGenerator, GrantInput{"user", "IVAN", []string{"USAGE"}, false}, "GRANT USAGE ON SEQUENCE T TO USER IVAN"},
		{meta.KindTable, GrantInput{"user", " ", []string{"SELECT"}, false}, ""},
		{meta.KindTable, GrantInput{"user", "IVAN", nil, false}, ""},
		{meta.KindTable, GrantInput{"user", "IVAN", []string{"EXECUTE"}, false}, ""},
	} {
		got, err := newGrants(actionSchema(), tt.kind, "T", tt.in)
		if tt.want == "" {
			require.Error(t, err, tt.in)
			continue
		}
		require.NoError(t, err)
		assert.Equal(t, []string{tt.want}, meta.GrantScript(got))
	}
}

func TestRevokes(t *testing.T) {
	t.Parallel()
	g := func(p, by string) meta.Grant {
		return meta.Grant{GranteeKind: meta.KindRole, Grantee: "R", ObjectKind: meta.KindTable, Object: "T", Privilege: p, Grantor: by}
	}
	assert.Equal(t, []string{
		"REVOKE DELETE, SELECT ON T FROM ROLE R",
		`REVOKE SELECT ON T FROM ROLE R GRANTED BY "boss"`,
	}, revokes([]meta.Grant{g("DELETE", "ME"), g("SELECT", "ME"), g("SELECT", "boss")}, "ME"))
	assert.Empty(t, revokes(nil, "ME"))
}

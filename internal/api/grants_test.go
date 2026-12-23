package api

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/demen1n/ember-studio/internal/meta"
)

func TestObjectGrants(t *testing.T) {
	t.Parallel()
	on := func(kind meta.Kind, who, what, field, by string, option bool) meta.Grant {
		return meta.Grant{
			GranteeKind: kind, Grantee: who, ObjectKind: meta.KindTable, Object: "DOC",
			Privilege: what, Field: field, Option: option, Grantor: by,
		}
	}
	got := objectGrants([]meta.Grant{
		on(meta.KindRole, "R_READ", "SELECT", "", "SYSDBA", false),
		on(meta.KindUser, "ANN", "SELECT", "", "BOSS", false),
		on(meta.KindUser, "ANN", "SELECT", "", "SYSDBA", false),
		on(meta.KindUser, "ANN", "UPDATE", "NOTE", "BOSS", false),
		on(meta.KindUser, "ANN", "UPDATE", "NOTE", "SYSDBA", false),
		on(meta.KindUser, "ANN", "UPDATE", "NUM", "SYSDBA", false),
		on(meta.KindUser, "ANN", "DELETE", "", "SYSDBA", true),
	})
	assert.Equal(t, []GrantRow{
		{Kind: "role", Grantee: "R_READ", Privileges: []string{"SELECT"}, Grantors: []string{"SYSDBA"}},
		{Kind: "user", Grantee: "ANN", Privileges: []string{"SELECT", "UPDATE (NOTE, NUM)"}, Grantors: []string{"BOSS", "SYSDBA"}},
		{Kind: "user", Grantee: "ANN", Privileges: []string{"DELETE"}, Option: true, Grantors: []string{"SYSDBA"}},
	}, got.Rows)
	assert.Equal(t, "GRANT SELECT ON DOC TO ROLE R_READ;\nGRANT SELECT, UPDATE (NOTE, NUM) ON DOC TO USER ANN;\n"+
		"GRANT DELETE ON DOC TO USER ANN WITH GRANT OPTION;\n", got.Script)

	none := objectGrants(nil)
	assert.Equal(t, ObjectGrants{Rows: []GrantRow{}}, none)
}

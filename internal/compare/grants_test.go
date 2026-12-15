package compare_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/demen1n/ember-studio/internal/compare"
	"github.com/demen1n/ember-studio/internal/meta"
)

func TestGrantScript(t *testing.T) {
	t.Parallel()
	// sel is SELECT on table T for a user.
	sel := func(user, grantor string, option bool) meta.Grant {
		return meta.Grant{
			GranteeKind: meta.KindUser, Grantee: user, ObjectKind: meta.KindTable, Object: "T",
			Privilege: "SELECT", Grantor: grantor, Option: option,
		}
	}
	column := meta.Grant{
		GranteeKind: meta.KindUser, Grantee: "ANN", ObjectKind: meta.KindTable, Object: "T",
		Privilege: "UPDATE", Field: "A", Grantor: "SYSDBA",
	}
	pkg := meta.Grant{
		GranteeKind: meta.KindPackage, Grantee: "PKG", ObjectKind: meta.KindTable, Object: "T",
		Privilege: "SELECT", Grantor: "SYSDBA",
	}
	const crash = ": права на столбцы вместе с правами пакета на ту же таблицу роняют Firebird 5.0 (bad ACL)"

	tests := []struct {
		name       string
		major      int
		src, dst   []meta.Grant
		statements []string
		blocked    []string
	}{
		{
			name: "grantors do not matter", major: 5,
			src: []meta.Grant{sel("BEN", "SYSDBA", false)},
			dst: []meta.Grant{sel("BEN", "ANN", false), sel("BEN", "CID", false)},
		},
		{
			name: "lost with the grantor's option and given back", major: 5,
			src:        []meta.Grant{sel("BEN", "SYSDBA", false)},
			dst:        []meta.Grant{sel("ANN", "SYSDBA", true), sel("BEN", "ANN", false)},
			statements: []string{"REVOKE SELECT ON T FROM USER ANN", "GRANT SELECT ON T TO USER BEN"},
		},
		{
			name: "kept thanks to another grantor", major: 5,
			src:        []meta.Grant{sel("BEN", "SYSDBA", false)},
			dst:        []meta.Grant{sel("ANN", "SYSDBA", true), sel("BEN", "ANN", false), sel("BEN", "SYSDBA", false)},
			statements: []string{"REVOKE SELECT ON T FROM USER ANN"},
		},
		{
			name: "columns and a package crash the server", major: 5,
			src:     []meta.Grant{pkg, column},
			blocked: []string{"GRANT SELECT ON T TO PACKAGE PKG" + crash, "GRANT UPDATE (A) ON T TO USER ANN" + crash},
		},
		{
			name: "default roles need FB 4", major: 3,
			src: []meta.Grant{{
				GranteeKind: meta.KindUser, Grantee: "ANN", ObjectKind: meta.KindRole, Object: "R",
				Privilege: meta.Member, Default: true, Grantor: "SYSDBA",
			}},
			blocked: []string{"GRANT DEFAULT R TO USER ANN: доступно с Firebird 4"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			schema := func(grants []meta.Grant) *meta.Schema {
				return &meta.Schema{
					Tables:   []*meta.Table{{Name: "T", Fields: []*meta.Field{{Name: "A"}}}},
					Packages: []*meta.Package{{Name: "PKG"}},
					Roles:    []*meta.Role{{Name: "R"}},
					Grants:   grants,
				}
			}
			sc := compare.BuildScript(schema(tt.src), schema(tt.dst), compare.Options{Kinds: []meta.Kind{compare.KindGrant}}, tt.major)
			var got []string
			for _, st := range sc.Statements {
				got = append(got, st.SQL)
			}
			assert.Equal(t, tt.statements, got)
			assert.Equal(t, tt.blocked, sc.Blocked)
		})
	}
}

package sqlparse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaskPasswords(t *testing.T) {
	t.Parallel()
	tests := []struct {
		sql, want string
		secrets   []string
	}{
		{"create user bob password 'p1' firstname 'Bob'", "create user bob password '***' firstname 'Bob'", []string{"p1"}},
		{"CREATE OR ALTER USER bob SET PASSWORD /* new */ 'it''s'", "CREATE OR ALTER USER bob SET PASSWORD /* new */ '***'", []string{"it's"}},
		{"alter current user password\n'p'", "alter current user password\n'***'", []string{"p"}},
		{`create user bob password "p"`, "create user bob password '***'", []string{"p"}},
		{"create user bob password 'unfinished", "create user bob password '***'", []string{"unfinished"}},
		{
			"execute block as begin execute statement 'select 1 from t' as user 'u' password 'p' role 'r'; end",
			"execute block as begin execute statement 'select 1 from t' as user 'u' password '***' role 'r'; end",
			[]string{"p"},
		},
		{
			"execute block as begin execute statement 'create user b password ''p'''; end",
			"execute block as begin execute statement 'create user b password ''***'''; end",
			[]string{"p"},
		},
		{"execute statement q'{create user b password 'p'}'", "execute statement q'{create user b password '***'}'", []string{"p"}},
		{"execute statement q'(create user b password 'p')'", "execute statement q'(create user b password '***')'", []string{"p"}},
		{"execute statement q'[create user b password 'p']'", "execute statement q'[create user b password '***']'", []string{"p"}},
		{"execute statement q'<create user b password 'p'>'", "execute statement q'<create user b password '***'>'", []string{"p"}},
		{"execute statement q'!create user b password 'p'!'", "execute statement q'!create user b password '***'!'", []string{"p"}},
		{"execute statement Q'[create user b password 'p' ", "execute statement Q'[create user b password '***' ", []string{"p"}},
		{"execute statement q'{create user b password 'p", "execute statement q'{create user b password '***'", []string{"p"}},
		{
			"execute statement q'{execute statement 'create user b password ''p'''}'",
			"execute statement q'{execute statement 'create user b password ''***'''}'",
			[]string{"p"},
		},
		{"alter user b password q'{it's}'", "alter user b password '***'", []string{"it's"}},
		{"alter user b password q'{it's", "alter user b password '***'", []string{"it's"}},
		{"alter user b password q'{}'", "alter user b password q'{}'", nil},
		{"select q'{no password here}' from t", "select q'{no password here}' from t", nil},
		{"select x'0aff', 'password' from t where q'", "select x'0aff', 'password' from t where q'", nil},
		{"select password from users where password = 'p'", "select password from users where password = 'p'", nil},
		{`select password "Пароль" from users`, `select password "Пароль" from users`, nil},
		{"select 'password ''' from t", "select 'password ''' from t", nil},
		{"select 1 from t", "select 1 from t", nil},
	}
	for _, tt := range tests {
		got, secrets := MaskPasswords(tt.sql)
		assert.Equal(t, tt.want, got)
		assert.Equal(t, tt.secrets, secrets, tt.sql)
	}
}

func TestEndsTransaction(t *testing.T) {
	t.Parallel()
	for sql, want := range map[string]Action{
		"commit":                       Commit,
		"/* x */ COMMIT WORK;":         Commit,
		"commit retaining":             Commit, // the changes are kept in the database all the same
		"rollback":                     Rollback,
		"rollback work retain":         Rollback,
		"rollback to savepoint s":      Exec,
		"rollback work to savepoint s": Exec,
		"savepoint s":                  Exec,
		"select 1 from t":              Exec,
		"":                             Exec,
	} {
		assert.Equal(t, want, EndsTransaction(sql), sql)
	}
}

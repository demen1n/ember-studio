package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStructure(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		src     string
		want    []string
		skipped int
		err     string
	}{
		{
			name: "structure only", skipped: 4,
			src: "SET SQL DIALECT 3; CREATE DATABASE 'x' USER 'U'; CONNECT 'x'; CREATE TABLE T (A INT); COMMIT;" +
				"INSERT INTO T VALUES (1); UPDATE T SET A = 2; GRANT SELECT ON T TO PUBLIC; COMMENT ON TABLE T IS 'x';",
			want: []string{"CREATE TABLE T (A INT)", "GRANT SELECT ON T TO PUBLIC", "COMMENT ON TABLE T IS 'x'"},
		},
		{
			name: "nothing beyond the database", skipped: 7,
			src: "CREATE USER BOB PASSWORD 'x'; CREATE OR ALTER USER BOB; ALTER USER BOB SET INACTIVE; DROP USER BOB;" +
				"COMMENT ON USER BOB IS 'x'; CREATE SHADOW 1 'f'; CREATE GLOBAL MAPPING M USING PLUGIN SRP FROM ANY USER TO USER;" +
				"CREATE ROLE R;",
			want: []string{"CREATE ROLE R"},
		},
		{
			name: "a table named like a user table is kept",
			src:  "CREATE TABLE USERS (A INT); CREATE GLOBAL TEMPORARY TABLE G (A INT); GRANT SELECT ON USERS TO USER BOB;",
			want: []string{
				"CREATE TABLE USERS (A INT)", "CREATE GLOBAL TEMPORARY TABLE G (A INT)",
				"GRANT SELECT ON USERS TO USER BOB",
			},
		},
		{name: "included files", src: "CREATE TABLE T (A INT); INPUT 'x.sql';", err: "оператор 2"},
		{name: "execute block", src: "EXECUTE BLOCK AS BEGIN END", err: "EXECUTE"},
		{name: "rollback", src: "CREATE TABLE T (A INT); ROLLBACK;", err: "ROLLBACK"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, skipped, err := Structure(Parse(tt.src))
			if tt.err != "" {
				require.ErrorContains(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			var sql []string
			for _, it := range got {
				sql = append(sql, it.SQL)
			}
			assert.Equal(t, tt.want, sql)
			assert.Equal(t, tt.skipped, skipped)
		})
	}
}

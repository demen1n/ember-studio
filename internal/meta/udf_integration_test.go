//go:build integration

package meta

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// TestUDF: declarations of legacy UDFs are read in full, and their DDL
// gives the same metadata in an empty database.
func TestUDF(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../testdata/meta/udf.sql")
	require.NoError(t, err)

	for _, srv := range fbtest.Servers(t) {
		for _, charset := range []string{"UTF8", "WIN1251"} {
			t.Run(srv.Name+"/"+charset, func(t *testing.T) {
				t.Parallel()
				ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
				defer cancel()

				src := fbtest.Open(ctx, t, srv, charset)
				fbtest.Exec(ctx, t, src, splitScript(string(data))...)
				want := load(ctx, t, src)

				script := Render(want.Script())
				dst := fbtest.Open(ctx, t, srv, charset)
				fbtest.Exec(ctx, t, dst, splitScript(script)...)
				got := load(ctx, t, dst)
				normalize(want)
				normalize(got)
				require.Len(t, want.Functions, 10)
				assert.Equal(t, want, got, script)

				send, err := want.CreateScript(KindFunction, "U_SEND")
				require.NoError(t, err)
				cs := map[string]string{"UTF8": " CHARACTER SET WIN1251", "WIN1251": ""}[charset]
				assert.Equal(t, "DECLARE EXTERNAL FUNCTION U_SEND\n  CSTRING(80),\n  CSTRING(255)"+cs+
					",\n  BLOB\nRETURNS CSTRING(1024) FREE_IT\nENTRY_POINT 'sendMail' MODULE_NAME 'ember test'", send[0].SQL)
				for name, part := range map[string]string{
					"U_DESC":  "  INTEGER BY DESCRIPTOR,\n  DATE BY DESCRIPTOR\nRETURNS TIMESTAMP BY DESCRIPTOR\n",
					"U_NULL":  "  INTEGER NULL,\n  CSTRING(10) NULL\nRETURNS INTEGER BY VALUE\n",
					"U_PARAM": "  CSTRING(80),\n  TIMESTAMP,\n  INTEGER\nRETURNS PARAMETER 2\n",
					"U_ARRAY": "  INTEGER BY SCALAR_ARRAY,\n  CHAR(3) CHARACTER SET OCTETS\n",
					"U_NONE":  "FUNCTION U_NONE\nRETURNS INTEGER BY VALUE\n",
				} {
					st, err := want.CreateScript(KindFunction, name)
					require.NoError(t, err)
					assert.Contains(t, st[0].SQL, part)
				}

				drop, err := got.DropScript(KindFunction, "U_NONE")
				require.NoError(t, err)
				fbtest.Exec(ctx, t, dst, drop[0].SQL)
				assert.False(t, load(ctx, t, dst).Has(KindFunction, "U_NONE"))
			})
		}
	}
}

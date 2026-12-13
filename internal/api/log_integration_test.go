//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// TestLogHasOpsWithoutData: a session is logged as operations with
// timings, and the log holds no values, SQL text, server or database path.
func TestLogHasOpsWithoutData(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)

	const secret = "Secret-Value-77" //nolint:gosec // a marker value, not a credential
	execCommit(t, app, conn.ID, "CREATE TABLE LOGGED (ID INTEGER NOT NULL PRIMARY KEY, NAME VARCHAR(40))")
	execCommit(t, app, conn.ID, "INSERT INTO LOGGED VALUES (1, '"+secret+"')")
	rows := selectAll(t, app, conn.ID, "d1", "SELECT NAME FROM LOGGED WHERE NAME = '"+secret+"'")
	require.Len(t, rows, 1)

	// A server error quoting the value: duplicate key.
	res, err := app.Execute(conn.ID, "d1", "INSERT INTO LOGGED VALUES (1, '"+secret+"')", nil)
	require.NoError(t, err)
	require.NotNil(t, res.Error)

	_, err = app.Explorer(conn.ID)
	require.NoError(t, err)
	_, err = app.ObjectDDL(conn.ID, "table", "LOGGED")
	require.NoError(t, err)
	app.LogClient("test", `violation ... Problematic key value is ("NAME" = '`+secret+`')`, "")

	log := app.logs.String()
	for _, op := range []string{"op=conn.open", "op=sql.execute", "op=meta.ddl", "op=meta.bodies", "msg=meta.load", "sqlerr.gds="} {
		assert.Contains(t, log, op)
	}
	srv := fbtest.Servers(t)[0]
	for _, leak := range []string{secret, "LOGGED", srv.Addr, ".fdb"} {
		assert.NotContains(t, log, leak)
	}
	if t.Failed() {
		t.Log(log)
	}
}

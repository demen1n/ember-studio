//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestReconnect keeps the connection ID, rolls back what the tabs had not
// committed and works on afterwards.
func TestReconnect(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	execCommit(t, app, conn.ID, "create table t (id int)")

	res, err := app.Execute(conn.ID, "d1", "insert into t values (1)", nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	require.True(t, res.Result.Tx.Dirty)

	again, err := app.Reconnect(conn.ID, "")
	require.NoError(t, err)
	assert.Equal(t, conn.ID, again.ID)
	assert.Equal(t, conn.ProfileID, again.ProfileID)
	assert.Len(t, app.Connections(), 1)

	assert.Equal(t, [][]any{{int64(0)}}, selectAll(t, app, conn.ID, "d1", "select count(*) from t"))
	tree, err := app.Explorer(conn.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, tree)

	_, err = app.Reconnect("c999", "")
	require.ErrorIs(t, err, ErrUnknownConnection)
}

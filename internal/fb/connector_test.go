package fb

import (
	"context"
	"database/sql"
	"net"
	"testing"
	"time"

	"github.com/nakagami/firebirdsql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// silentServer takes connections and never answers.
func silentServer(t *testing.T) Params {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	addr, ok := ln.Addr().(*net.TCPAddr)
	require.True(t, ok)
	return Params{Host: "127.0.0.1", Port: addr.Port, Database: "x", User: "U", Password: "p"}
}

func TestConnectLimit(t *testing.T) {
	t.Parallel()
	inner, err := firebirdsql.NewConnector(silentServer(t).dsn())
	require.NoError(t, err)
	db := sql.OpenDB(limitedConnector{Connector: inner, limit: 200 * time.Millisecond})
	t.Cleanup(func() { _ = db.Close() })

	started := time.Now()
	_, err = db.Conn(context.Background()) // as an editor: no time limit
	var noAnswer *NoAnswerError
	require.ErrorAs(t, err, &noAnswer)
	assert.False(t, ConnLost(err))
	assert.Less(t, time.Since(started), 500*time.Millisecond, "one attempt")
}

// TestConnectLimitCanceled: Stop does not wait for the limit.
func TestConnectLimitCanceled(t *testing.T) {
	t.Parallel()
	db, _, err := openDB(silentServer(t))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	started := time.Now()
	_, err = db.Conn(ctx)
	require.ErrorIs(t, err, context.Canceled)
	assert.Less(t, time.Since(started), 5*time.Second)
}

//go:build integration

package fb_test

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// TestBatchConnectionLost: a batch on a lost connection fails instead of
// waiting for its own transaction.
func TestBatchConnectionLost(t *testing.T) {
	t.Parallel()
	srv := fbtest.Servers(t)[0]
	if srv.Major < 4 {
		t.Skip("no batches")
	}
	ctx := context.Background()
	p := fbtest.CreateDB(ctx, t, srv, "UTF8")
	proxy := fbtest.NewCutProxy(t, p.Addr())
	host, port, err := net.SplitHostPort(proxy.Addr)
	require.NoError(t, err)
	p.Host = host
	p.Port, err = strconv.Atoi(port)
	require.NoError(t, err)
	conn, err := fb.Open(ctx, p)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	fbtest.Exec(ctx, t, conn, "create table t (id int)")

	att, err := conn.Attach(ctx)
	require.NoError(t, err)
	tx, err := att.BeginTx(ctx)
	require.NoError(t, err)
	b, err := att.PrepareBatch(ctx, "insert into t values (?)", false)
	require.NoError(t, err)
	require.NoError(t, b.Add([]any{1}))
	proxy.Cut()

	done := make(chan error, 1)
	go func() {
		_, err := b.Exec(ctx)
		_ = b.Close()
		_ = tx.Rollback()
		_ = att.Close()
		done <- err
	}()
	select {
	case err := <-done:
		require.Error(t, err)
		require.True(t, fb.ConnLost(err), "%v", err)
	case <-time.After(20 * time.Second):
		require.FailNow(t, "the batch hangs")
	}
}

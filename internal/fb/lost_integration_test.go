//go:build integration

package fb_test

import (
	"context"
	"database/sql"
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
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		if srv.Major < 4 {
			t.Skip("no batches")
		}
		ctx := context.Background()
		p, proxy := fbtest.Through(t, fbtest.CreateDB(ctx, t, srv, "UTF8"))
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
	})
}

// TestIdleConnectionsReplaced: whatever starts a transaction after an idle
// time does not see that the connections were lost meanwhile.
func TestIdleConnectionsReplaced(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		ctx := context.Background()
		p, proxy := fbtest.Through(t, fbtest.CreateDB(ctx, t, srv, "UTF8"))
		conn, err := fb.Open(ctx, p)
		require.NoError(t, err)
		t.Cleanup(func() { _ = conn.Close() })

		for _, begin := range []func() (*sql.Tx, func(), error){
			func() (*sql.Tx, func(), error) { tx, err := conn.BeginTx(ctx); return tx, func() {}, err },
			func() (*sql.Tx, func(), error) { tx, err := conn.BeginReadOnly(ctx); return tx, func() {}, err },
			func() (*sql.Tx, func(), error) {
				att, err := conn.Attach(ctx)
				require.NoError(t, err)
				tx, err := att.BeginTx(ctx)
				return tx, func() { _ = att.Close() }, err
			},
		} {
			// Two connections in the pool, both lost.
			a, err := conn.BeginReadOnly(ctx)
			require.NoError(t, err)
			b, err := conn.BeginReadOnly(ctx)
			require.NoError(t, err)
			require.NoError(t, a.Rollback())
			require.NoError(t, b.Rollback())
			proxy.Cut()

			tx, release, err := begin()
			require.NoError(t, err)
			var n int
			require.NoError(t, tx.QueryRowContext(ctx, "select 1 from rdb$database").Scan(&n))
			require.NoError(t, tx.Rollback())
			release()
		}

		require.NoError(t, conn.PingIdle(ctx))
		proxy.Refuse.Store(true)
		proxy.Cut()
		require.Error(t, conn.PingIdle(ctx))
		require.Error(t, conn.Ping(ctx))
		proxy.Refuse.Store(false)
		require.NoError(t, conn.Ping(ctx))
	})
}

// TestPingAgainstIdleTimeout: the server ends a session that is idle for
// too long, but not one that is pinged, even inside a transaction.
func TestPingAgainstIdleTimeout(t *testing.T) {
	t.Parallel()
	for _, srv := range fbtest.Servers(t) {
		if srv.Major < 4 {
			continue // no idle timeouts
		}
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			conn := fbtest.Open(ctx, t, srv, "UTF8")
			start := func() (*fb.Attachment, *sql.Tx) {
				att, err := conn.Attach(ctx)
				require.NoError(t, err)
				tx, err := att.BeginTx(ctx)
				require.NoError(t, err)
				_, err = tx.ExecContext(ctx, "set session idle timeout 5 second")
				require.NoError(t, err)
				return att, tx
			}
			pinged, pingedTx := start()
			silent, silentTx := start()
			// Longer than the timeout, with pings far apart from it: a busy
			// runner of CI may stand still for a second or two.
			for range 16 {
				time.Sleep(500 * time.Millisecond)
				require.NoError(t, pinged.Ping(ctx))
			}
			var n int
			require.NoError(t, pingedTx.QueryRowContext(ctx, "select 1 from rdb$database").Scan(&n))
			require.NoError(t, pingedTx.Rollback())
			require.NoError(t, pinged.Close())

			err := silent.Ping(ctx)
			require.Error(t, err, "the server keeps idle sessions: the test proves nothing")
			require.True(t, fb.ConnLost(err), "%v", err)
			t.Log(fb.LostKind(err))
			_ = silentTx.Rollback()
			_ = silent.Close()
		})
	}
}

// TestReadAgain: a read that loses its connection runs once more, but not
// for other errors and not a third time.
func TestReadAgain(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		ctx := context.Background()
		p, proxy := fbtest.Through(t, fbtest.CreateDB(ctx, t, srv, "UTF8"))
		conn, err := fb.Open(ctx, p)
		require.NoError(t, err)
		t.Cleanup(func() { _ = conn.Close() })

		for _, tt := range []struct {
			name  string
			query string
			cuts  int // runs that lose the connection
			runs  int
			fails bool
		}{
			{name: "no loss", query: "select 1 from rdb$database", runs: 1},
			{name: "one loss", query: "select 1 from rdb$database", cuts: 1, runs: 2},
			{name: "two losses", query: "select 1 from rdb$database", cuts: 2, runs: 2, fails: true},
			{name: "a server error", query: "select nothing from rdb$database", runs: 1, fails: true},
		} {
			runs := 0
			err := conn.Read(ctx, func(tx *sql.Tx) error {
				runs++
				if runs <= tt.cuts {
					proxy.Cut()
				}
				var n int
				return tx.QueryRowContext(ctx, tt.query).Scan(&n)
			})
			require.Equal(t, tt.fails, err != nil, "%s: %v", tt.name, err)
			require.Equal(t, tt.runs, runs, tt.name)
		}
	})
}

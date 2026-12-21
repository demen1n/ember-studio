//go:build integration

package fb_test

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// TestBackgroundGivesUpOnSilentServer: a canceled read of a background
// connection does not wait for a server that does not answer.
func TestBackgroundGivesUpOnSilentServer(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			p := fbtest.CreateDB(t.Context(), t, srv, "UTF8")
			proxy := fbtest.NewSlowProxy(t, srv.Addr, 0)
			host, port, err := net.SplitHostPort(proxy.Addr)
			require.NoError(t, err)
			p.Host = host
			p.Port, err = strconv.Atoi(port)
			require.NoError(t, err)

			conn, err := fb.Open(t.Context(), p)
			require.NoError(t, err)
			bg, err := conn.Background()
			require.NoError(t, err)
			require.NoError(t, conn.Close())
			assert.Equal(t, conn.Info(), bg.Info())

			// A deadline far away: only the cancel ends the read.
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			tx, err := bg.BeginReadOnly(ctx)
			require.NoError(t, err)
			stmt, err := tx.PrepareContext(ctx, "select count(*) from rdb$relations")
			require.NoError(t, err)
			defer stmt.Close() //nolint:errcheck // the socket is gone by then

			proxy.Mute.Store(true)
			time.AfterFunc(200*time.Millisecond, cancel)
			start := time.Now()
			var n int
			err = stmt.QueryRowContext(ctx).Scan(&n)
			require.Error(t, err)
			assert.Less(t, time.Since(start), 5*time.Second, "waited for the server: %v", err)
			_ = tx.Rollback()
			_ = bg.Close()
		})
	}
}

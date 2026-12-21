//go:build integration

package fbtest

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
)

// TestDropWaitsForRelease: a database still in use is reported with its
// attachments, and the drop at the end of the test waits until the last
// one goes away.
func TestDropWaitsForRelease(t *testing.T) {
	t.Parallel()

	for _, srv := range Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			// Not t.Context(): database/sql drops the connection of a
			// transaction whose context ends, and that must happen only
			// after the drop has found it.
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			// Cleanups run last first: these two after the drop.
			t.Cleanup(cancel)
			closed := make(chan struct{})
			t.Cleanup(func() {
				select {
				case <-closed:
				default:
					t.Error("the database was dropped before its last connection closed")
				}
			})
			p := CreateDB(ctx, t, srv, "UTF8")
			conn, err := fb.Open(ctx, p)
			require.NoError(t, err)
			tx, err := conn.BeginReadOnly(ctx)
			require.NoError(t, err)

			err = fb.DropDatabase(ctx, p)
			require.Error(t, err)
			assert.True(t, inUse(err), "%v", err)
			assert.Regexp(t, `^id=\d+ state=\d+ since=\S+ transactions=1 active_statements=0 tx=\[isolation=\d read_only=1\] last_sql=""$`, attachments(ctx, p))

			// This one before the drop of CreateDB, which finds the
			// database in use and waits for the close.
			t.Cleanup(func() {
				go func() {
					time.Sleep(3 * dropPoll)
					_ = tx.Rollback()
					_ = conn.Close()
					close(closed)
				}()
			})
		})
	}
}

func TestInUse(t *testing.T) {
	t.Parallel()
	assert.False(t, inUse(context.Canceled))
}

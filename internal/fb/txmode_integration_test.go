//go:build integration

package fb_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// TestTxModes: data transactions take the isolation and lock wait of the
// connection; DDL transactions wait at most the DDL lock timeout.
func TestTxModes(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()

			p := fbtest.CreateDB(ctx, t, srv, "UTF8")
			open := func(m fb.TxMode, ddl time.Duration) *fb.Attachment {
				t.Helper()
				q := p
				q.Tx, q.DDLLockTimeout = m, ddl
				c, err := fb.Open(ctx, q)
				require.NoError(t, err)
				t.Cleanup(func() { _ = c.Close() })
				a, err := c.Attach(ctx)
				require.NoError(t, err)
				t.Cleanup(func() { _ = a.Close() })
				return a
			}
			begin := func(a *fb.Attachment, ddl bool) *sql.Tx {
				t.Helper()
				begin := a.BeginTx
				if ddl {
					begin = a.BeginDDL
				}
				tx, err := begin(ctx)
				require.NoError(t, err)
				t.Cleanup(func() { _ = tx.Rollback() })
				return tx
			}

			writer := open(fb.TxMode{}, 0)
			setup := begin(writer, false)
			_, err := setup.ExecContext(ctx, "create table t (id integer not null primary key, v integer)")
			require.NoError(t, err)
			require.NoError(t, setup.Commit())
			setup = begin(writer, false)
			_, err = setup.ExecContext(ctx, "insert into t values (1, 0)")
			require.NoError(t, err)
			require.NoError(t, setup.Commit())

			// A snapshot does not see a commit made after it started.
			snap := begin(open(fb.TxMode{Isolation: fb.Snapshot}, 0), false)
			value := func(tx *sql.Tx) (v int) {
				require.NoError(t, tx.QueryRowContext(ctx, "select v from t where id = 1").Scan(&v))
				return v
			}
			assert.Equal(t, 0, value(snap))
			upd := begin(writer, false)
			_, err = upd.ExecContext(ctx, "update t set v = 5 where id = 1")
			require.NoError(t, err)
			require.NoError(t, upd.Commit())
			assert.Equal(t, 0, value(snap))

			// The writer holds the row: NO WAIT fails at once, a lock timeout
			// waits about its second, a DDL lock timeout the same for DDL.
			holder := begin(writer, false)
			_, err = holder.ExecContext(ctx, "update t set v = 6 where id = 1")
			require.NoError(t, err)

			conflict := func(tx *sql.Tx, stmt string) time.Duration {
				t.Helper()
				start := time.Now()
				_, err := tx.ExecContext(ctx, stmt)
				require.Error(t, err)
				return time.Since(start)
			}
			assert.Less(t, conflict(begin(open(fb.TxMode{NoWait: true}, 0), false),
				"update t set v = 7 where id = 1"), 500*time.Millisecond)
			assert.InDelta(t, time.Second, conflict(begin(open(fb.TxMode{LockTimeout: time.Second}, 0), false),
				"update t set v = 8 where id = 1"), float64(900*time.Millisecond))
			ddl := begin(open(fb.TxMode{NoWait: true}, time.Second), true)
			assert.InDelta(t, time.Second, conflict(ddl, "update t set v = 9 where id = 1"),
				float64(900*time.Millisecond), "DDL transactions ignore the data mode")
		})
	}
}

// TestReadConsistencyNeedsFB4: a profile asking for READ CONSISTENCY does
// not open on Firebird 3.
func TestReadConsistencyNeedsFB4(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			p := fbtest.CreateDB(ctx, t, srv, "UTF8")
			p.Tx.Isolation = fb.ReadCommittedReadConsistent
			c, err := fb.Open(ctx, p)
			if srv.Major < 4 {
				require.ErrorIs(t, err, fb.ErrTxMode)
				return
			}
			require.NoError(t, err)
			defer c.Close() //nolint:errcheck // test cleanup
			tx, err := c.BeginTx(context.Background())
			require.NoError(t, err)
			require.NoError(t, tx.Rollback())
		})
	}
}

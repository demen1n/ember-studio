//go:build integration

package fb

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenInfo(t *testing.T) {
	t.Parallel()

	for _, srv := range standServers(t) {
		t.Run(srv.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			conn, err := Open(ctx, createTestDB(ctx, t, srv))
			require.NoError(t, err)
			t.Cleanup(func() { _ = conn.Close() })

			info := conn.Info()
			assert.Equal(t, srv.major(), info.Version.String()[:2])
			assert.Regexp(t, `^\d+\.\d+$`, info.ODS)
			assert.NotEmpty(t, info.Charset)
		})
	}
}

func TestReadOnlyConn(t *testing.T) {
	t.Parallel()

	for _, srv := range standServers(t) {
		t.Run(srv.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			p := createTestDB(ctx, t, srv)

			rw, err := Open(ctx, p)
			require.NoError(t, err)
			t.Cleanup(func() { _ = rw.Close() })
			execCommit(ctx, t, rw, "create table t (id integer)")

			p.ReadOnly = true
			ro, err := Open(ctx, p)
			require.NoError(t, err)
			t.Cleanup(func() { _ = ro.Close() })
			require.True(t, ro.ReadOnly())

			tx, err := ro.BeginTx(ctx)
			require.NoError(t, err)
			defer tx.Rollback() //nolint:errcheck // the insert fails, nothing to keep

			var n int
			require.NoError(t, tx.QueryRowContext(ctx, "select count(*) from t").Scan(&n))
			_, err = tx.ExecContext(ctx, "insert into t (id) values (1)")
			require.Error(t, err, "writes are refused in a read-only transaction")
		})
	}
}

func TestOpenWrongPassword(t *testing.T) {
	t.Parallel()

	for _, srv := range standServers(t) {
		t.Run(srv.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			p := createTestDB(ctx, t, srv)
			p.Password = "wrong-Pa55word"

			_, err := Open(ctx, p)
			require.Error(t, err)
			assert.NotContains(t, err.Error(), p.Password)
		})
	}
}

func execCommit(ctx context.Context, t *testing.T, c *Conn, stmt string) {
	t.Helper()

	tx, err := c.BeginTx(ctx)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, stmt)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
}

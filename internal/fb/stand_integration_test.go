//go:build integration

package fb_test

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

func TestOpenInfo(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			info := fbtest.Open(ctx, t, srv, "UTF8").Info()
			assert.Equal(t, srv.Major, info.Version.Major)
			assert.Regexp(t, `^\d+\.\d+$`, info.ODS)
			assert.Equal(t, "UTF8", info.Charset)
		})
	}
}

func TestReadOnlyConn(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			p := fbtest.CreateDB(ctx, t, srv, "UTF8")

			rw, err := fb.Open(ctx, p)
			require.NoError(t, err)
			t.Cleanup(func() { _ = rw.Close() })
			fbtest.Exec(ctx, t, rw, "create table t (id integer)")

			p.ReadOnly = true
			ro, err := fb.Open(ctx, p)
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

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			p := fbtest.CreateDB(ctx, t, srv, "UTF8")
			p.Password = "wrong-Pa55word"

			_, err := fb.Open(ctx, p)
			require.Error(t, err)
			assert.NotContains(t, err.Error(), p.Password)
		})
	}
}

func TestCreateDatabaseCharset(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			info := fbtest.Open(ctx, t, srv, "WIN1251").Info()
			assert.Equal(t, "WIN1251", info.Charset)
			assert.True(t, strings.HasPrefix(info.Version.String(), strconv.Itoa(srv.Major)+"."))
		})
	}
}

//go:build integration

package fb_test

import (
	"context"
	"os"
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
			assert.NotEmpty(t, info.Cipher, "the servers of the stand encrypt")
		})
	}
}

func TestRequireCrypt(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		p := fbtest.CreateDB(ctx, t, srv, "UTF8")
		p.RequireCrypt = true
		conn, err := fb.Open(ctx, p)
		require.NoError(t, err)
		assert.NotEmpty(t, conn.Info().Cipher)
		require.NoError(t, conn.Close())
	})
}

// TestRequireCryptPlainServer needs a server with WireCrypt = Disabled:
// EMBER_TEST_PLAIN_SERVER, as in EMBER_TEST_SERVERS.
func TestRequireCryptPlainServer(t *testing.T) {
	t.Parallel()
	addr := os.Getenv("EMBER_TEST_PLAIN_SERVER")
	if addr == "" {
		t.Skip("no EMBER_TEST_PLAIN_SERVER")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	p := fbtest.CreateDB(ctx, t, fbtest.Server{Name: "plain", Addr: addr}, "UTF8")

	conn, err := fb.Open(ctx, p)
	require.NoError(t, err)
	assert.Empty(t, conn.Info().Cipher)
	require.NoError(t, conn.Close())

	p.RequireCrypt = true
	_, err = fb.Open(ctx, p)
	var refused *fb.NotEncryptedError
	require.ErrorAs(t, err, &refused)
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

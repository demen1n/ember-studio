// Package fbtest provides the integration test stand: the list of servers
// and fresh databases on them.
//
// Settings come from the environment:
//
//	EMBER_TEST_SERVERS   name=host:port,... (default: the docker stand);
//	                        the digit in the name is the major version
//	EMBER_TEST_PASSWORD  SYSDBA password of the stand, not a secret (default: masterkey)
//	EMBER_TEST_DBDIR     server-side directory for test databases (default: /tmp)
package fbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
)

// defaultServers is the docker stand from docker-compose.test.yml.
const defaultServers = "fb5=localhost:3055,fb4=localhost:3054,fb3=localhost:3053"

// Server is one Firebird server of the stand.
type Server struct {
	Name  string // fb5, fb4, fb3
	Addr  string // host:port
	Major int
}

// Servers returns the servers of the stand.
func Servers(t testing.TB) []Server {
	t.Helper()

	var servers []Server
	for item := range strings.SplitSeq(envOr("EMBER_TEST_SERVERS", defaultServers), ",") {
		name, addr, ok := strings.Cut(strings.TrimSpace(item), "=")
		require.True(t, ok, "bad EMBER_TEST_SERVERS item %q", item)

		major, err := strconv.Atoi(strings.TrimPrefix(name, "fb"))
		require.NoError(t, err, "server name %q must be fb<major>", name)

		servers = append(servers, Server{Name: name, Addr: addr, Major: major})
	}
	return servers
}

// Each runs the test on every server of the stand, in parallel.
func Each(t *testing.T, test func(t *testing.T, srv Server)) {
	t.Helper()
	for _, srv := range Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()
			test(t, srv)
		})
	}
}

// CreateDB creates a fresh database with the given default charset on srv
// and returns its params. The database is dropped at the end of the test:
// connections to it must be closed by then.
func CreateDB(ctx context.Context, t testing.TB, srv Server, charset string) fb.Params {
	t.Helper()

	suffix := make([]byte, 6)
	_, err := rand.Read(suffix)
	require.NoError(t, err)

	host, portStr, err := net.SplitHostPort(srv.Addr)
	require.NoError(t, err)
	port, err := strconv.Atoi(portStr)
	require.NoError(t, err)

	dir := envOr("EMBER_TEST_DBDIR", "/tmp")
	// With a local server the directory is ours to create; on a docker
	// stand it lives in the container and this does nothing useful.
	_ = os.MkdirAll(dir, 0o755) //nolint:gosec // the server process must reach it

	p := fb.Params{
		Host:     host,
		Port:     port,
		Database: path.Join(dir, "ember-"+hex.EncodeToString(suffix)+".fdb"),
		User:     "SYSDBA",
		Password: envOr("EMBER_TEST_PASSWORD", "masterkey"),
		Charset:  charset,
	}
	require.NoError(t, fb.CreateDatabase(ctx, p))
	t.Cleanup(func() { dropDB(context.WithoutCancel(ctx), t, p) })
	return p
}

// Open creates a fresh database and connects to it.
func Open(ctx context.Context, t testing.TB, srv Server, charset string) *fb.Conn {
	t.Helper()

	conn, err := fb.Open(ctx, CreateDB(ctx, t, srv, charset))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// Exec runs each statement in its own committed transaction.
func Exec(ctx context.Context, t testing.TB, conn *fb.Conn, stmts ...string) {
	t.Helper()

	for _, st := range stmts {
		tx, err := conn.BeginTx(ctx)
		require.NoError(t, err)
		if _, err := tx.ExecContext(ctx, st); err != nil {
			_ = tx.Rollback()
			require.NoError(t, err, "statement:\n%s", st)
		}
		require.NoError(t, tx.Commit())
	}
}

// ExecTx runs the statements in one transaction and commits it.
func ExecTx(ctx context.Context, t testing.TB, conn *fb.Conn, stmts ...string) {
	t.Helper()

	tx, err := conn.BeginTx(ctx)
	require.NoError(t, err)
	for _, st := range stmts {
		if _, err := tx.ExecContext(ctx, st); err != nil {
			_ = tx.Rollback()
			require.NoError(t, err, "statement:\n%s", st)
		}
	}
	require.NoError(t, tx.Commit())
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// ExecBatch runs statements in one transaction per hundred: faster than
// Exec for generated schemas. DDL in Firebird runs at commit, so a failing
// statement is reported with its batch.
func ExecBatch(ctx context.Context, t testing.TB, conn *fb.Conn, stmts []string) {
	t.Helper()

	const size = 100
	for len(stmts) > 0 {
		n := min(size, len(stmts))
		tx, err := conn.BeginTx(ctx)
		require.NoError(t, err)
		for _, st := range stmts[:n] {
			if _, err := tx.ExecContext(ctx, st); err != nil {
				_ = tx.Rollback()
				require.NoError(t, err, "statement:\n%s", st)
			}
		}
		require.NoError(t, tx.Commit(), "batch starting with:\n%s", stmts[0])
		stmts = stmts[n:]
	}
}

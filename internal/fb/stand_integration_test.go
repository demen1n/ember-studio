//go:build integration

package fb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// standServer is one Firebird server of the test stand.
type standServer struct {
	name string // fb5, fb4, fb3: the digit is the expected major version
	addr string // host:port
}

// defaultServers is the docker stand from docker-compose.test.yml.
const defaultServers = "fb5=localhost:3055,fb4=localhost:3054,fb3=localhost:3053"

// Stand settings, overridable from the environment:
//
//	FBSTUDIO_TEST_SERVERS   name=host:port,... (default: the docker stand)
//	FBSTUDIO_TEST_PASSWORD  SYSDBA password of the stand, not a secret (default: masterkey)
//	FBSTUDIO_TEST_DBDIR     server-side directory for test databases (default: /tmp)
func standServers(t *testing.T) []standServer {
	t.Helper()

	spec := envOr("FBSTUDIO_TEST_SERVERS", defaultServers)

	var servers []standServer
	for item := range strings.SplitSeq(spec, ",") {
		name, addr, ok := strings.Cut(strings.TrimSpace(item), "=")
		require.True(t, ok, "bad FBSTUDIO_TEST_SERVERS item %q", item)
		servers = append(servers, standServer{name: name, addr: addr})
	}
	return servers
}

func TestStandConnect(t *testing.T) {
	t.Parallel()

	for _, srv := range standServers(t) {
		t.Run(srv.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			db, err := sql.Open("firebirdsql", createTestDB(ctx, t, srv).dsn())
			require.NoError(t, err)
			t.Cleanup(func() { _ = db.Close() })

			var version string
			err = db.QueryRowContext(ctx,
				"select rdb$get_context('SYSTEM', 'ENGINE_VERSION') from rdb$database").Scan(&version)
			require.NoError(t, err)
			require.True(t, strings.HasPrefix(version, srv.major()), "engine version %q", version)
		})
	}
}

// major returns the expected prefix of ENGINE_VERSION, e.g. "5.".
func (s standServer) major() string {
	return strings.TrimPrefix(s.name, "fb") + "."
}

// createTestDB creates a fresh UTF8 database on srv and returns its params.
// The driver has no drop-database call: make test-int removes the database
// directory, the docker stand discards it with the container.
func createTestDB(ctx context.Context, t *testing.T, srv standServer) Params {
	t.Helper()

	suffix := make([]byte, 6)
	_, err := rand.Read(suffix)
	require.NoError(t, err)

	host, portStr, err := net.SplitHostPort(srv.addr)
	require.NoError(t, err)
	port, err := strconv.Atoi(portStr)
	require.NoError(t, err)

	p := Params{
		Host:     host,
		Port:     port,
		Database: path.Join(envOr("FBSTUDIO_TEST_DBDIR", "/tmp"), "fbstudio-"+hex.EncodeToString(suffix)+".fdb"),
		User:     "SYSDBA",
		Password: envOr("FBSTUDIO_TEST_PASSWORD", "masterkey"),
		Charset:  "UTF8",
	}

	create, err := sql.Open("firebirdsql_createdb", p.dsn())
	require.NoError(t, err)
	require.NoError(t, create.PingContext(ctx))
	require.NoError(t, create.Close())

	return p
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

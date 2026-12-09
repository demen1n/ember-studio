//go:build integration

package fb_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	_ "github.com/nakagami/firebirdsql"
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

			db := createTestDB(ctx, t, srv)

			var version string
			err := db.QueryRowContext(ctx,
				"select rdb$get_context('SYSTEM', 'ENGINE_VERSION') from rdb$database").Scan(&version)
			require.NoError(t, err)

			major := strings.TrimPrefix(srv.name, "fb") + "."
			require.True(t, strings.HasPrefix(version, major), "engine version %q", version)
		})
	}
}

// createTestDB creates a fresh database on srv and opens it. The driver has
// no drop-database call: make test-int removes the database directory, the
// docker stand discards it with the container.
func createTestDB(ctx context.Context, t *testing.T, srv standServer) *sql.DB {
	t.Helper()

	suffix := make([]byte, 6)
	_, err := rand.Read(suffix)
	require.NoError(t, err)

	file := path.Join(envOr("FBSTUDIO_TEST_DBDIR", "/tmp"), "fbstudio-"+hex.EncodeToString(suffix)+".fdb")
	dsn := fmt.Sprintf("sysdba:%s@%s/%s?charset=UTF8",
		url.QueryEscape(envOr("FBSTUDIO_TEST_PASSWORD", "masterkey")), srv.addr, file)

	create, err := sql.Open("firebirdsql_createdb", dsn)
	require.NoError(t, err)
	require.NoError(t, create.PingContext(ctx))
	require.NoError(t, create.Close())

	db, err := sql.Open("firebirdsql", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return db
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

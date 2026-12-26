//go:build integration

package meta

import (
	"context"
	"fmt"
	"log/slog"
	"net"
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

// slowDelay is the one-way delay of the slow network: a 5 ms round trip.
const slowDelay = 2500 * time.Microsecond

// TestLoadLargeSchemaSlowNetwork loads a schema the size of a working
// database through a network with a 5 ms round trip. It takes minutes to
// set up, so it runs only with EMBER_TEST_SLOW=<scale>: 1 is about a
// third of the database of the first trial, 3 is all of it.
func TestLoadLargeSchemaSlowNetwork(t *testing.T) {
	scale, _ := strconv.Atoi(os.Getenv("EMBER_TEST_SLOW"))
	if scale <= 0 {
		t.Skip("set EMBER_TEST_SLOW=<scale> to run")
	}
	ctx := t.Context()
	srv := fbtest.Servers(t)[0]

	p := fbtest.CreateDB(ctx, t, srv, "UTF8")
	conn, err := fb.Open(ctx, p)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	start := time.Now()
	fbtest.ExecBatch(ctx, t, conn, largeSchema(scale))
	t.Logf("schema created in %s", time.Since(start).Round(time.Millisecond))

	start = time.Now()
	s := load(ctx, t, conn)
	t.Logf("direct: %s; %d tables, %d procedures, %d triggers, %d packages",
		time.Since(start).Round(time.Millisecond), len(s.Tables), len(s.Procedures), len(s.Triggers), len(s.Packages))

	proxy := fbtest.NewSlowProxy(t, srv.Addr, slowDelay)
	host, port, err := net.SplitHostPort(proxy.Addr)
	require.NoError(t, err)
	p.Host = host
	p.Port, err = strconv.Atoi(port)
	require.NoError(t, err)

	first, err := fb.Open(ctx, p)
	require.NoError(t, err)
	t.Cleanup(func() { _ = first.Close() })
	slow, err := first.Background() // as the application loads
	require.NoError(t, err)
	t.Cleanup(func() { _ = slow.Close() })
	require.NoError(t, slow.Ping(ctx))

	var bodiesBytes int64
	for _, mode := range []struct {
		name string
		load func(context.Context, Querier, fb.Version) (*Schema, error)
	}{{"with bodies", Load}, {"outline", func(ctx context.Context, q Querier, v fb.Version) (*Schema, error) {
		return LoadOutline(ctx, q, v, slog.New(slog.DiscardHandler))
	}}} {
		tx, err := slow.BeginReadOnly(ctx)
		require.NoError(t, err)
		requests, received := proxy.Requests.Load(), proxy.Received.Load()
		start = time.Now()
		_, err = mode.load(ctx, tx, slow.Info().Version)
		require.NoError(t, err)
		_ = tx.Rollback()
		t.Logf("5 ms round trip, %s: %s, %d round trips, %.1f MB", mode.name,
			time.Since(start).Round(time.Millisecond), proxy.Requests.Load()-requests,
			float64(proxy.Received.Load()-received)/1e6)
		if mode.name == "with bodies" {
			bodiesBytes = proxy.Received.Load() - received
		}
	}

	// A search reads only the sources that contain the text.
	all := []Kind{KindProcedure, KindFunction, KindPackage, KindTrigger, KindView}
	tx, err := slow.BeginReadOnly(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	requests, received := proxy.Requests.Load(), proxy.Received.Load()
	start = time.Now()
	found := 0
	require.NoError(t, SearchSources(ctx, tx, all, "no such text anywhere", func(Source) error {
		found++
		return nil
	}))
	got := proxy.Received.Load() - received
	t.Logf("5 ms round trip, search without matches: %s, %d round trips, %.3f MB",
		time.Since(start).Round(time.Millisecond), proxy.Requests.Load()-requests, float64(got)/1e6)
	assert.Zero(t, found)
	assert.Less(t, got*50, bodiesBytes, "a search without matches reads no bodies")
}

// TestLoadRoundTrips: a background connection asks for many rows at a time,
// so the number of requests hardly grows with the schema. It is measured in
// bytes sent: every extra request for rows adds the same number of them.
func TestLoadRoundTrips(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		ctx := t.Context()
		proxy := fbtest.NewSlowProxy(t, srv.Addr, 0)
		p := fbtest.CreateDB(ctx, t, srv, "UTF8")
		host, port, err := net.SplitHostPort(proxy.Addr)
		require.NoError(t, err)
		p.Host = host
		p.Port, err = strconv.Atoi(port)
		require.NoError(t, err)
		conn, err := fb.Open(ctx, p)
		require.NoError(t, err)
		t.Cleanup(func() { _ = conn.Close() })
		bg, err := conn.Background()
		require.NoError(t, err)
		t.Cleanup(func() { _ = bg.Close() })

		sent := func(c *fb.Conn) (int64, *Schema) {
			require.NoError(t, c.Ping(ctx))
			before := proxy.Sent.Load()
			s := load(ctx, t, c)
			return proxy.Sent.Load() - before, s
		}
		empty, _ := sent(bg)

		cols := make([]string, 100)
		for i := range cols {
			cols[i] = fmt.Sprintf("C%d VARCHAR(%d)", i, i+1)
		}
		ddl := make([]string, 60)
		for i := range ddl {
			ddl[i] = fmt.Sprintf("CREATE TABLE T%d (%s)", i, strings.Join(cols, ", "))
		}
		fbtest.ExecBatch(ctx, t, conn, ddl)

		plain, want := sent(conn)
		many, got := sent(bg)
		t.Logf("bytes sent: %d for an empty schema, %d by 400 rows, %d in the background", empty, plain, many)
		assert.Equal(t, want, got)
		assert.Less(t, 2*(many-empty), plain-empty)
	})
}

// largeSchema returns DDL for 400*scale tables of 20 commented columns with
// three indices and a trigger each, 500*scale procedures, 200*scale packages (every tenth of
// 3000 lines, over the 64 KB of an inline BLOB) and 300*scale more triggers.
func largeSchema(scale int) []string {
	body := strings.Repeat("  x = x + 1; -- some business logic\n", 30)
	out := make([]string, 0, 26*400*scale+2*500*scale+2*200*scale+300*scale)
	for i := range 400 * scale {
		cols := make([]string, 20)
		for c := range cols {
			cols[c] = fmt.Sprintf("C%d INTEGER DEFAULT %d", c, c)
		}
		out = append(out, fmt.Sprintf("CREATE TABLE T%d (ID INTEGER NOT NULL PRIMARY KEY, %s)", i, strings.Join(cols, ", ")))
		for c := range 20 {
			out = append(out, fmt.Sprintf("COMMENT ON COLUMN T%d.C%d IS 'column %d of table %d'", i, c, c, i))
		}
		for c := range 3 {
			out = append(out, fmt.Sprintf("CREATE INDEX T%d_C%d ON T%d (C%d)", i, c, i, c))
		}
		out = append(out, fmt.Sprintf("COMMENT ON TABLE T%d IS 'table %d'", i, i))
		out = append(out, fmt.Sprintf("CREATE TRIGGER T%d_BI FOR T%d BEFORE INSERT AS\nDECLARE x INTEGER = 0;\nBEGIN\n%s  NEW.C0 = x;\nEND", i, i, body))
	}
	for i := range 500 * scale {
		out = append(out, fmt.Sprintf("CREATE PROCEDURE P%d (A INTEGER) RETURNS (R INTEGER) AS\nDECLARE x INTEGER = 0;\nBEGIN\n%s  R = A + x;\n  SUSPEND;\nEND", i, body))
		out = append(out, fmt.Sprintf("COMMENT ON PROCEDURE P%d IS 'procedure %d'", i, i))
	}
	for i := range 200 * scale {
		out = append(out, fmt.Sprintf("CREATE PACKAGE PK%d AS BEGIN PROCEDURE A(P INTEGER); FUNCTION B(P INTEGER) RETURNS INTEGER; END", i))
		pkgBody := body
		if i%10 == 0 {
			pkgBody = strings.Repeat(body, 100)
		}
		out = append(out, fmt.Sprintf("CREATE PACKAGE BODY PK%d AS BEGIN\nPROCEDURE A(P INTEGER) AS\nDECLARE x INTEGER = 0;\nBEGIN\n%sEND\nFUNCTION B(P INTEGER) RETURNS INTEGER AS\nBEGIN RETURN P; END\nEND", i, pkgBody))
	}
	for i := range 300 * scale {
		out = append(out, fmt.Sprintf("CREATE TRIGGER TX%d FOR T%d AFTER UPDATE AS\nDECLARE x INTEGER = 0;\nBEGIN\n%sEND", i, i%(400*scale), body))
	}
	return out
}

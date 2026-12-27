//go:build integration

package psql

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/script"
)

// readable reports whether the server can read the text. It parses before it
// looks for objects, so an unknown table means that the syntax is right.
func readable(ctx context.Context, t *testing.T, conn *fb.Conn, src string) (ok bool, msg string) {
	t.Helper()
	tx, err := conn.BeginTx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	st, err := tx.PrepareContext(ctx, src)
	if err == nil {
		require.NoError(t, st.Close())
		return true, ""
	}
	se, isServer := fb.AsServerError(err)
	require.True(t, isServer, err)
	return !strings.Contains(se.Message, "Token unknown") &&
		!strings.Contains(se.Message, "nexpected end of command"), se.Message
}

// sampleSince finds the first major version that reads a sample: name_fb4.sql.
var sampleSince = regexp.MustCompile(`_fb(\d)\.sql$`)

// TestSamplesOnServer checks that the samples are PSQL for the server too.
func TestSamplesOnServer(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		ctx := t.Context()
		conn := fbtest.Open(ctx, t, srv, "UTF8")
		for _, f := range samples(t) {
			if m := sampleSince.FindStringSubmatch(f); m != nil && strconv.Itoa(srv.Major) < m[1] {
				continue
			}
			ok, msg := readable(ctx, t, conn, read(t, f))
			assert.Truef(t, ok, "%s: %s", filepath.Base(f), msg)
		}
	})
}

var psqlHeader = regexp.MustCompile(`(?i)^(CREATE|RECREATE|ALTER|CREATE OR ALTER) (PROCEDURE|FUNCTION|TRIGGER|PACKAGE)\b|^EXECUTE BLOCK\b`)

// TestCorpus parses every PSQL statement of the .sql scripts under
// EMBER_PSQL_CORPUS and compares the verdict with the server's: for a check
// on a large set of real code, which does not belong in the repository.
func TestCorpus(t *testing.T) {
	t.Parallel()
	dir := os.Getenv("EMBER_PSQL_CORPUS")
	if dir == "" {
		t.Skip("EMBER_PSQL_CORPUS is not set")
	}
	ctx := t.Context()
	conn := fbtest.Open(ctx, t, fbtest.Servers(t)[0], "UTF8")
	total, laxer := 0, 0
	require.NoError(t, filepath.WalkDir(dir, func(file string, d fs.DirEntry, err error) error { //nolint:gosec // the developer names the directory
		if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(file), ".sql") {
			return err
		}
		for _, it := range script.Parse(read(t, file)) {
			p := newParser(it.SQL)
			head := make([]string, 0, 4)
			for n := range 4 {
				head = append(head, p.at(n).Upper())
			}
			if !psqlHeader.MatchString(strings.Join(head, " ")) {
				continue
			}
			if strings.Contains(strings.Join(head, " "), "TRIGGER") && !strings.Contains(strings.ToUpper(it.SQL), "BEGIN") {
				continue // ALTER TRIGGER ... INACTIVE has no body
			}
			total++
			u, perr := Parse(it.SQL)
			ok, _ := readable(ctx, t, conn, it.SQL)
			switch {
			case perr == nil && ok:
				assert.NoError(t, complete(it.SQL, u), "%s: byte %d", file, it.Start)
			case perr == nil:
				laxer++ // errors inside expressions are left to the server
			case ok:
				assert.NoError(t, perr, "%s: byte %d", file, it.Start+perr.(*Error).Offset) //nolint:errorlint // Parse returns nothing else
			}
		}
		return nil
	}))
	t.Logf("%d statements, %d rejected by the server only", total, laxer)
}

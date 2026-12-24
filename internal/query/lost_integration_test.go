//go:build integration

package query_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/query"
)

const (
	lostQuery = "select rdb$relation_id from rdb$relations where rdb$relation_id < 8"
	lostRows  = 8
)

// openCut opens an editor whose connections go through a proxy.
func openCut(t *testing.T, srv fbtest.Server) (*query.Doc, *fbtest.CutProxy) {
	t.Helper()
	// Not t.Context(): it ends before the cleanups, which close the editor.
	ctx := context.Background()
	p, proxy := fbtest.Through(t, fbtest.CreateDB(ctx, t, srv, "UTF8"))
	conn, err := fb.Open(ctx, p)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	d := query.NewDoc(ctx, conn)
	t.Cleanup(func() { _ = d.Close() })
	return d, proxy
}

// soon fails the test when f does not return: a deadlock would otherwise
// take the whole test binary down.
func soon(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		require.FailNow(t, "hangs", what)
	}
}

func modes(t *testing.T, run func(t *testing.T, reset bool)) {
	t.Helper()
	for _, reset := range []bool{false, true} {
		t.Run(fmt.Sprintf("reset=%v", reset), func(t *testing.T) {
			t.Parallel()
			run(t, reset)
		})
	}
}

// TestConnectionLostInTransaction: wherever the answer breaks off, the
// statement reports it, the transaction is over and the next statement runs
// on a new connection.
func TestConnectionLostInTransaction(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		modes(t, func(t *testing.T, reset bool) {
			d, proxy := openCut(t, srv)
			proxy.Reset.Store(reset)

			ok := func() {
				res, err := d.Execute("", lostQuery, nil, 200)
				require.NoError(t, err)
				require.Len(t, res.Rows, lostRows)
			}
			soon(t, "first", ok)
			soon(t, "names of tables are cached", ok)
			before := proxy.Sent.Load()
			soon(t, "measured", ok)
			size := proxy.Sent.Load() - before
			require.Positive(t, size)

			for cut := int64(1); cut < size; cut += 40 {
				proxy.CutAfter(cut)
				soon(t, fmt.Sprintf("cut after %d of %d", cut, size), func() {
					_, err := d.Execute("", lostQuery, nil, 200)
					require.Error(t, err, "cut after %d", cut)
					assert.Contains(t, err.Error(), "transaction rolled back")
					assert.False(t, d.State().Active)
				})
				soon(t, "after the cut", ok)
				soon(t, "names of tables again", ok)
			}
		})
	})
}

// TestConnectionLostWhileIdle: without a transaction there is nothing to
// lose, so the statement runs on a new connection.
func TestConnectionLostWhileIdle(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		modes(t, func(t *testing.T, reset bool) {
			d, proxy := openCut(t, srv)
			proxy.Reset.Store(reset)
			run := func() {
				res, err := d.Execute("", lostQuery, nil, 200)
				require.NoError(t, err)
				assert.Len(t, res.Rows, lostRows)
			}
			soon(t, "first", run)
			require.NoError(t, d.Rollback())
			proxy.Cut()
			soon(t, "after the cut", run)
		})
	})
}

func TestConnectionLostElsewhere(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		tests := []struct {
			name    string
			call    func(d *query.Doc) error
			wantErr bool
		}{
			{name: "plan", call: func(d *query.Doc) error { _, err := d.Plan(lostQuery, false); return err }, wantErr: true},
			{name: "fetch", call: func(d *query.Doc) error { _, _, err := d.Fetch("", 100000); return err }, wantErr: true},
			{name: "commit", call: func(d *query.Doc) error { _, err := d.Commit(); return err }, wantErr: true},
			{name: "rollback", call: (*query.Doc).Rollback},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				modes(t, func(t *testing.T, reset bool) {
					d, proxy := openCut(t, srv)
					proxy.Reset.Store(reset)
					soon(t, "first", func() {
						_, err := d.Execute("", million, nil, 200)
						require.NoError(t, err)
					})
					proxy.Cut()
					soon(t, tt.name, func() {
						err := tt.call(d)
						assert.Equal(t, tt.wantErr, err != nil, "%v", err)
						assert.False(t, d.State().Active)
					})
					soon(t, "after", func() {
						res, err := d.Execute("", lostQuery, nil, 200)
						require.NoError(t, err)
						assert.Len(t, res.Rows, lostRows)
					})
				})
			})
		}
	})
}

// TestKeepAlive: a live transaction and its cursor are left alone, a lost
// one is reported with what it had.
func TestKeepAlive(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		for _, tt := range []struct {
			name  string
			stmt  string
			dirty bool
		}{
			{name: "read only", stmt: million},
			{name: "changed", stmt: "create table changed (id int)", dirty: true},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				d, proxy := openCut(t, srv)
				var lost []query.Lost
				d.OnLost(func(l query.Lost) { lost = append(lost, l) })

				d.KeepAlive(t.Context()) // nothing is open
				_, err := d.Execute("", tt.stmt, nil, 200)
				require.NoError(t, err)
				soon(t, "alive", func() { d.KeepAlive(t.Context()) })
				assert.True(t, d.State().Active)
				if !tt.dirty {
					rows, _, err := d.Fetch("", 100)
					require.NoError(t, err)
					assert.Equal(t, int64(201), rows[0][0])
				}
				require.Empty(t, lost)

				proxy.Cut()
				soon(t, "lost", func() { d.KeepAlive(t.Context()) })
				assert.False(t, d.State().Active)
				require.Len(t, lost, 1)
				// EXECUTE BLOCK counts as a change: it may be one.
				assert.True(t, lost[0].Dirty)
				assert.Less(t, lost[0].Idle, time.Minute)

				soon(t, "after", func() {
					_, err := d.Execute("", lostQuery, nil, 200)
					require.NoError(t, err)
				})
				proxy.Cut()
				soon(t, "a select", func() { d.KeepAlive(t.Context()) })
				require.Len(t, lost, 2)
				assert.False(t, lost[1].Dirty)
			})
		}
	})
}

// TestCommitUnknown: the server commits, but its answer is lost. The editor
// must not say that the changes are gone.
func TestCommitUnknown(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		modes(t, func(t *testing.T, reset bool) {
			d, proxy := openCut(t, srv)
			proxy.Reset.Store(reset)
			var lost []query.Lost
			d.OnLost(func(l query.Lost) { lost = append(lost, l) })
			run := func(stmt string) query.Result {
				res, err := d.Execute("", stmt, nil, 200)
				require.NoError(t, err)
				return res
			}
			run("create table t (id int)")
			_, err := d.Commit()
			require.NoError(t, err)

			run("insert into t values (1)")
			proxy.CutAfter(1)
			soon(t, "commit", func() { _, err = d.Commit() })
			var unknown *fb.CommitUnknownError
			require.ErrorAs(t, err, &unknown)
			assert.False(t, d.State().Active)
			require.Len(t, lost, 1)
			assert.True(t, lost[0].Unknown)
			require.Len(t, run("select id from t").Rows, 1, "the changes are there")

			// Nothing was changed: nothing to be unsure about.
			proxy.CutAfter(1)
			soon(t, "commit of a select", func() { _, err = d.Commit() })
			require.Error(t, err)
			require.NotErrorAs(t, err, &unknown)
			require.Len(t, lost, 2)
			assert.False(t, lost[1].Unknown)

			// Lost before the commit: they are gone.
			run("insert into t values (2)")
			proxy.Cut()
			soon(t, "a statement", func() { _, err = d.Execute("", "select 1 from rdb$database", nil, 1) })
			require.Error(t, err)
			require.Len(t, lost, 3)
			assert.False(t, lost[2].Unknown)
			require.Len(t, run("select id from t").Rows, 1)
		})
	})
}

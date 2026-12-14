//go:build integration

package api

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/compare"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/meta"
)

// connectNew creates another database and connects to it in app.
func connectNew(t *testing.T, app testApp, charset string) Connection {
	t.Helper()
	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	p := fbtest.CreateDB(ctx, t, srv, charset)
	saved, err := app.SaveProfile(ProfileInput{
		Profile:  Profile{Name: "other", Host: p.Host, Port: p.Port, Database: p.Database, User: p.User, Charset: charset},
		Password: p.Password,
	})
	require.NoError(t, err)
	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })
	return conn
}

func TestCompareSchemas(t *testing.T) {
	t.Parallel()
	app, src := connectStand(t)
	tgt := connectNew(t, app, "UTF8")

	for _, sql := range []string{"create table t (a int, b varchar(10))", "create exception e_only 'x'"} {
		res, err := app.Execute(src.ID, "ddl", sql, nil)
		require.NoError(t, err)
		require.Nil(t, res.Error)
	}
	_, err := app.Commit(src.ID, "ddl")
	require.NoError(t, err)
	res, err := app.Execute(tgt.ID, "ddl", "create table t (a int)", nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	_, err = app.Commit(tgt.ID, "ddl")
	require.NoError(t, err)

	_, err = app.CompareSchemas("c0", src.ID, src.ID, compare.Options{})
	require.ErrorIs(t, err, ErrSameConnection)

	rep, err := app.CompareSchemas("c1", src.ID, tgt.ID, compare.Options{})
	require.NoError(t, err)
	got := map[string]compare.Status{}
	for _, it := range rep.Items {
		got[string(it.Kind)+" "+it.Name] = it.Status
	}
	assert.Equal(t, map[string]compare.Status{"table T": compare.Differs, "exception E_ONLY": compare.OnlySource}, got)
	sc, err := app.CompareScript("c2", src.ID, tgt.ID, compare.Options{})
	require.NoError(t, err)
	assert.Equal(t, 1, sc.Statements)
	assert.Contains(t, sc.Text, "ALTER TABLE T ADD B VARCHAR(10)")
	assert.Contains(t, sc.Pending, meta.KindException, "exceptions come in the next parts")
}

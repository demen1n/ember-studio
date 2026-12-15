//go:build integration

package api

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

func TestExplorerFlow(t *testing.T) {
	t.Parallel()

	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	p := fbtest.CreateDB(ctx, t, srv, "UTF8")
	setup, err := fb.Open(ctx, p)
	require.NoError(t, err)
	fbtest.Exec(ctx, t, setup,
		"CREATE TABLE CUSTOMER (ID INTEGER NOT NULL PRIMARY KEY, NAME VARCHAR(40))",
		"CREATE INDEX IX_NAME ON CUSTOMER (NAME)",
		"CREATE VIEW V_CUSTOMER AS SELECT ID, NAME FROM CUSTOMER",
		"CREATE TRIGGER TR_CUSTOMER FOR CUSTOMER BEFORE INSERT OR UPDATE POSITION 5 AS BEGIN END",
		"COMMENT ON TRIGGER TR_CUSTOMER IS 'both events'",
	)
	require.NoError(t, setup.Close())

	app := newTestApp(t)
	saved, err := app.SaveProfile(ProfileInput{
		Profile:  Profile{Name: "stand", Host: p.Host, Port: p.Port, Database: p.Database, User: p.User},
		Password: p.Password,
	})
	require.NoError(t, err)

	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })

	tree, err := app.Explorer(conn.ID)
	require.NoError(t, err)

	byKind := map[string]ExplorerGroup{}
	for _, g := range tree.Groups {
		byKind[g.Kind] = g
	}
	assert.Contains(t, byKind["table"].Items, ExplorerItem{Name: "CUSTOMER"})
	assert.Contains(t, byKind["view"].Items, ExplorerItem{Name: "V_CUSTOMER"})
	assert.Contains(t, byKind["table"].Items, ExplorerItem{Name: "RDB$RELATIONS", System: true})

	d, err := app.RelationDetails(conn.ID, "table", "CUSTOMER")
	require.NoError(t, err)
	require.Len(t, d.Fields, 2)
	assert.Equal(t, FieldRow{Position: 1, Name: "ID", Type: "INTEGER", NotNull: true}, d.Fields[0])
	require.Len(t, d.Keys, 1)
	assert.Equal(t, "PRIMARY KEY", d.Keys[0].Kind)
	require.Len(t, d.Indices, 2)
	for _, ix := range d.Indices {
		assert.NotNil(t, ix.Statistics, ix.Name)
	}
	assert.Equal(t, []TriggerRow{{
		Name: "TR_CUSTOMER", Type: "BEFORE INSERT OR UPDATE", Phase: "BEFORE", Events: []string{"INSERT", "UPDATE"},
		Position: 5, Active: true, Description: "both events",
	}}, d.Triggers)

	ddl, err := app.ObjectDDL(conn.ID, "table", "CUSTOMER")
	require.NoError(t, err)
	assert.Contains(t, ddl, "CREATE TABLE CUSTOMER (")
	assert.Contains(t, ddl, "CREATE INDEX IX_NAME ON CUSTOMER (NAME);")

	drop, err := app.DropDDL(conn.ID, "view", "V_CUSTOMER")
	require.NoError(t, err)
	assert.Equal(t, "DROP VIEW V_CUSTOMER;\n", drop)

	_, err = app.ObjectDDL(conn.ID, "table", "MISSING")
	require.Error(t, err)

	_, err = app.RefreshMetadata(conn.ID)
	require.NoError(t, err)
}

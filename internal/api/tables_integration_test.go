//go:build integration

package api

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/script"
)

func TestTableEditor(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui

	info, err := app.TableEditorInfo(conn.ID)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, info.Major, 3)
	assert.NotEmpty(t, info.Charsets)
	assert.Equal(t, "INTEGER", info.Types[1].Name)

	// a new table
	tb := app.NewTable()
	tb.Name = "EDITED"
	tb.Columns = append(tb.Columns, ddl.Column{Name: "NAME", Type: ddl.TypeSpec{Name: "VARCHAR", Length: 20}})
	plan, err := app.PlanTable(conn.ID, nil, *tb)
	require.NoError(t, err)
	require.Empty(t, plan.Plan.Blocked)
	_, _, done := runScript(t, app, ui, conn.ID, plan.Script, script.Options{AutoDDL: true})
	require.Zero(t, done.Failed, done.Error)

	again, err := app.PlanTable(conn.ID, nil, *tb)
	require.NoError(t, err)
	assert.Contains(t, again.Plan.Blocked, "таблица EDITED уже есть")

	// an edit of it
	orig, err := app.OpenTable(conn.ID, "EDITED")
	require.NoError(t, err)
	edited := *orig
	edited.Columns = append([]ddl.Column{}, orig.Columns...)
	edited.Columns[1].Type.Length = 10
	plan, err = app.PlanTable(conn.ID, orig, edited)
	require.NoError(t, err)
	assert.NotEmpty(t, plan.Plan.Blocked, "Firebird does not narrow a column")

	edited.Columns[1].Type.Length = 30
	edited.Columns[1].Description = "имя"
	plan, err = app.PlanTable(conn.ID, orig, edited)
	require.NoError(t, err)
	assert.False(t, plan.Changed)
	require.Empty(t, plan.Plan.Blocked)
	assert.False(t, plan.Plan.Dangerous())
	_, _, done = runScript(t, app, ui, conn.ID, plan.Script, script.Options{AutoDDL: true})
	require.Zero(t, done.Failed, done.Error)

	now, err := app.OpenTable(conn.ID, "EDITED")
	require.NoError(t, err)
	assert.Equal(t, 30, now.Columns[1].Type.Length, "metadata were reloaded")
	assert.Equal(t, "имя", now.Columns[1].Description)

	// the opened version is stale now
	plan, err = app.PlanTable(conn.ID, orig, edited)
	require.NoError(t, err)
	assert.True(t, plan.Changed)
	assert.Equal(t, 30, plan.Server.Columns[1].Type.Length)

	drop, err := app.PlanDropTable(conn.ID, "EDITED")
	require.NoError(t, err)
	_, _, done = runScript(t, app, ui, conn.ID, drop.Script, script.Options{AutoDDL: true})
	require.Zero(t, done.Failed, done.Error)
	_, err = app.OpenTable(conn.ID, "EDITED")
	require.ErrorIs(t, err, ErrNotTable)
}

// TestDropWaitsForData: the transaction of the data tab keeps DROP TABLE
// waiting, ending it lets the drop through. The interface relies on it.
func TestDropWaitsForData(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui
	execCommit(t, app, conn.ID, "create table t (a integer)")
	execCommit(t, app, conn.ID, "insert into t values (1)")
	require.Len(t, selectAll(t, app, conn.ID, "data", "select a from t"), 1)

	ended := make(chan error, 1)
	var at time.Time
	go func() {
		time.Sleep(500 * time.Millisecond)
		at = time.Now()
		_, err := app.Rollback(conn.ID, "data")
		ended <- err
	}()
	_, _, done := runScript(t, app, ui, conn.ID, "drop table t;", script.Options{AutoDDL: true})
	finished := time.Now()
	require.NoError(t, <-ended)
	assert.Zero(t, done.Failed)
	assert.True(t, finished.After(at), "the drop waits for the transaction")
	ui.waitMetaChanged(t) // the reload would keep the database in use
}

func TestTableEditorDomainType(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui

	const ddlText = "CREATE DOMAIN D_MONEY AS NUMERIC(15,2);\n" +
		"CREATE DOMAIN D_NAME AS VARCHAR(40);\n" +
		"CREATE TABLE PRICED (AMOUNT D_MONEY, TITLE D_NAME);\n"
	_, _, done := runScript(t, app, ui, conn.ID, ddlText, script.Options{AutoDDL: true})
	require.Zero(t, done.Failed, done.Error)

	info, err := app.TableEditorInfo(conn.ID)
	require.NoError(t, err)
	types := map[string]ddl.TypeSpec{}
	for _, d := range info.Domains {
		types[d.Name] = d.Type
	}
	assert.Equal(t, ddl.TypeSpec{Name: "NUMERIC", Precision: 15, Scale: 2}, types["D_MONEY"])

	orig, err := app.OpenTable(conn.ID, "PRICED")
	require.NoError(t, err)
	for _, c := range orig.Columns {
		assert.Equal(t, types[c.Domain], c.Type, "%s has the type of its domain", c.Name)
	}

	// choosing the domain a column already has, with the type the editor
	// takes from the list, changes nothing
	edited := *orig
	edited.Columns = append([]ddl.Column{}, orig.Columns...)
	edited.Columns[1].Domain, edited.Columns[1].Type = "D_NAME", types["D_NAME"]
	plan, err := app.PlanTable(conn.ID, orig, edited)
	require.NoError(t, err)
	assert.Empty(t, plan.Plan.Statements)

	// moving a column to another domain is one ALTER ... TYPE domain
	edited.Columns[0].Domain, edited.Columns[0].Type = "D_NAME", types["D_NAME"]
	plan, err = app.PlanTable(conn.ID, orig, edited)
	require.NoError(t, err)
	require.Len(t, plan.Plan.Statements, 1)
	assert.Contains(t, plan.Plan.Statements[0].SQL, "TYPE D_NAME")
}

// TestTableChangeFails: SET NOT NULL meets a NULL after the foreign key was
// dropped to be created again.
func TestTableChangeFails(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		ui := &recordUI{}
		app.ui = ui
		for _, sql := range []string{
			"create table r (id integer not null primary key)",
			"create table t (id integer, r_id integer, constraint fk_r foreign key (r_id) references r (id))",
			"insert into t values (null, null)",
		} {
			execCommit(t, app, conn.ID, sql)
		}
		// The attachment that ran the inserts keeps the index of the key in use.
		_, err := app.Reconnect(conn.ID, "")
		require.NoError(t, err)
		orig, err := app.OpenTable(conn.ID, "T")
		require.NoError(t, err)
		edited := *orig
		edited.Columns = append([]ddl.Column{}, orig.Columns...)
		edited.Columns[0].NotNull = true
		edited.ForeignKeys = append([]ddl.ForeignKey{}, orig.ForeignKeys...)
		edited.ForeignKeys[0].OnDelete = "CASCADE"
		plan, err := app.PlanTable(conn.ID, orig, edited)
		require.NoError(t, err)
		require.Empty(t, plan.Plan.Blocked)
		require.False(t, plan.Plan.Steps)

		// In one transaction nothing changes.
		_, _, done := runScript(t, app, ui, conn.ID, plan.Script, script.Options{})
		require.Contains(t, done.Error, "NULL")
		restore, err := app.PlanRestore(conn.ID, *orig, edited)
		require.NoError(t, err)
		assert.Empty(t, restore.Lost)

		// Step by step the key is gone, and comes back. The attachment of the
		// failed run has the index in use, too.
		_, err = app.Reconnect(conn.ID, "")
		require.NoError(t, err)
		_, _, done = runScript(t, app, ui, conn.ID, plan.Script, script.Options{AutoDDL: true})
		require.NotZero(t, done.Failed)
		restore, err = app.PlanRestore(conn.ID, *orig, edited)
		require.NoError(t, err)
		assert.Equal(t, []string{"FK_R"}, restore.Lost)
		_, _, done = runScript(t, app, ui, conn.ID, restore.Plan.Script, script.Options{})
		require.Zero(t, done.Failed, done.Error)
		require.Empty(t, done.Error)
		require.NoError(t, app.RefreshMetadata(conn.ID))
		now, err := app.OpenTable(conn.ID, "T")
		require.NoError(t, err)
		assert.Equal(t, orig, now)
	})
}

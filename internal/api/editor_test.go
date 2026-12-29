package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlanRun(t *testing.T) {
	t.Parallel()
	app := newTestApp(t)
	text := "select 'я' from t;\nselect :id, :id, ? from u where x = 1"

	p := app.PlanRun(text, 2, 2, 2)
	assert.Equal(t, RunPlan{SQL: "select 'я' from t", Start: 0, End: 17, Params: []string{}}, p)

	p = app.PlanRun(text, 25, 25, 25)
	assert.Equal(t, "select :id, :id, ? from u where x = 1", p.SQL)
	assert.Equal(t, 19, p.Start)
	assert.Equal(t, []string{"ID", "1"}, p.Params)

	// Selection: only "select :id" with params.
	p = app.PlanRun(text, 0, 19, 29)
	assert.Equal(t, "select :id", p.SQL)
	assert.Equal(t, 19, p.Start)
	assert.Equal(t, 29, p.End)

	p = app.PlanRun(text, 0, 0, len([]rune(text)))
	assert.Contains(t, p.Error, "2")

	p = app.PlanRun("  -- nothing", 3, 3, 3)
	assert.NotEmpty(t, p.Error)
}

func TestPlanRunEndsTx(t *testing.T) {
	t.Parallel()
	app := newTestApp(t)
	for text, want := range map[string]string{
		"commit": "commit", "rollback work;": "rollback", "select 1 from t": "", "rollback to savepoint s": "",
	} {
		assert.Equal(t, want, app.PlanRun(text, 1, 1, 1).EndsTx, text)
	}
}

func TestSQLErrorOffset(t *testing.T) {
	t.Parallel()
	// Non-server errors have no position.
	e := sqlError(assert.AnError, "select 1", true)
	assert.Equal(t, -1, e.Offset)
}

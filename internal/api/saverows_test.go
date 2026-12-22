package api

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/query"
)

var errServer = errors.New("server says no")

// fakeDoc fails the statements that begin with one of fail.
type fakeDoc struct {
	fail       []string
	lostOnFail bool // a failure ends the transaction
	state      query.TxState
	ran        []string
	committed  bool
}

func (d *fakeDoc) Execute(_, stmt string, _ map[string]*string, _ int) (query.Result, error) {
	d.state.Active = true
	d.ran = append(d.ran, stmt)
	for _, f := range d.fail {
		if strings.HasPrefix(stmt, f) {
			if d.lostOnFail {
				d.state = query.TxState{}
			}
			return query.Result{}, errServer
		}
	}
	return query.Result{Rows: [][]any{{int64(1), "now"}}}, nil
}

func (d *fakeDoc) Blob(string, int, int) (any, error) { return nil, query.ErrNoBlob }

func (d *fakeDoc) CloseTab(string) {}

func (d *fakeDoc) State() query.TxState { return d.state }

func (d *fakeDoc) Commit() (bool, error) {
	d.committed, d.state = true, query.TxState{}
	return false, nil
}

func (d *fakeDoc) Rollback() error {
	d.state = query.TxState{}
	return nil
}

func (d *fakeDoc) Break() { d.state.Broken = true }

func TestSaverUndo(t *testing.T) {
	t.Parallel()
	upd := func(id, was string) RowEdit {
		return RowEdit{
			Op: "update", Key: []ColumnValue{{"ID", ptr(id)}},
			Values: []ColumnValue{{"NAME", ptr("x")}}, Was: []CellValue{{"NAME", was}},
		}
	}
	ins := RowEdit{Op: "insert", Values: []ColumnValue{{"ID", ptr("3")}}}
	tests := []struct {
		name      string
		edits     []RowEdit
		doc       fakeDoc
		commit    bool
		failed    int
		conflicts int
		active    bool
		broken    bool
		errHas    string
	}{
		{name: "saved", edits: []RowEdit{upd("1", "now"), ins}, commit: true, failed: -1},
		{name: "undone", edits: []RowEdit{upd("1", "now"), ins}, doc: fakeDoc{fail: []string{"INSERT"}}, commit: true, failed: 1, active: true, errHas: "says no"},
		{name: "conflicts of all rows", edits: []RowEdit{upd("1", "now"), upd("2", "old"), upd("3", "old")}, failed: 1, conflicts: 2, active: true},
		{
			name: "undo fails, other work in the transaction", edits: []RowEdit{upd("1", "now"), ins},
			doc: fakeDoc{fail: []string{"INSERT", "ROLLBACK TO"}}, failed: 1, active: true, broken: true, errHas: "undo the edits",
		},
		{
			name: "undo of a conflict fails", edits: []RowEdit{upd("1", "old")},
			doc: fakeDoc{fail: []string{"ROLLBACK TO"}}, conflicts: 1, active: true, broken: true, errHas: "undo the edits",
		},
		{
			name: "undo fails, only the edits in the transaction", edits: []RowEdit{upd("1", "now"), ins},
			doc: fakeDoc{fail: []string{"INSERT", "ROLLBACK TO"}}, commit: true, failed: 1, errHas: "says no",
		},
		{
			name: "savepoint is gone", edits: []RowEdit{ins},
			doc: fakeDoc{fail: []string{"RELEASE", "ROLLBACK TO"}}, commit: true, failed: 1, errHas: "says no",
		},
		{
			name: "connection is lost", edits: []RowEdit{ins},
			doc: fakeDoc{fail: []string{"INSERT"}, lostOnFail: true}, errHas: "says no",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stmts := make([]editStmt, len(tt.edits))
			for i, e := range tt.edits {
				var err error
				stmts[i], err = editSQL("T", e)
				require.NoError(t, err)
			}
			d := &tt.doc
			res, err := saver{d: d, tab: "save", commit: tt.commit}.save(tt.edits, stmts)
			require.NoError(t, err)
			assert.Equal(t, tt.failed, res.Failed)
			assert.Len(t, res.Conflicts, tt.conflicts)
			assert.Equal(t, tt.active, res.Tx.Active)
			assert.Equal(t, tt.broken, res.Tx.Broken)
			assert.Equal(t, tt.failed == -1 && tt.commit, d.committed, "a failure is never committed")
			if tt.errHas == "" {
				assert.Nil(t, res.Error)
			} else {
				require.NotNil(t, res.Error)
				assert.Contains(t, res.Error.Message, tt.errHas)
			}
			if tt.doc.lostOnFail {
				assert.NotContains(t, d.ran, "ROLLBACK TO SAVEPOINT "+editSavepoint, "it would begin a new transaction")
			}
		})
	}
}

func TestSameCell(t *testing.T) {
	t.Parallel()
	ref := query.BlobRef{Blob: "text", Size: 2000, Preview: "a", Hash: "h1"}
	tests := []struct {
		name     string
		was, now any
		same     bool
	}{
		{"null", nil, nil, true},
		{"null and empty", nil, "", false},
		{"integer", float64(5), int64(5), true},
		{"other integer", float64(5), int64(6), false},
		{"float", 0.1, 0.1, true},
		{"numeric text", "10.50", "10.5", false},
		{"boolean", true, true, true},
		{"long text", map[string]any{"blob": "text", "size": float64(2000), "preview": "a", "hash": "h1"}, ref, true},
		{"long text of the same size", map[string]any{"blob": "text", "size": float64(2000), "preview": "a", "hash": "h2"}, ref, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.same, sameCell(tt.was, tt.now))
		})
	}
}

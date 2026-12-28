package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/query"
)

// ColumnValue is a value of a column; nil is NULL.
type ColumnValue struct {
	Column string  `json:"column"`
	Value  *string `json:"value"`
}

// CellValue is a value of a column as a result shows it: text, a number, a
// query.BlobRef.
type CellValue struct {
	Column string `json:"column"`
	Value  any    `json:"value"`
}

// RowEdit is a change of one row. Key holds the primary key of the row as
// it was read; Values the changed columns, or every given column of a new
// row. Was holds columns of an updated or deleted row as they were read: the
// edit is refused when they are different by now.
type RowEdit struct {
	Op     string        `json:"op"` // update, insert, delete
	Key    []ColumnValue `json:"key"`
	Values []ColumnValue `json:"values"`
	Was    []CellValue   `json:"was"`
	Files  []FileValue   `json:"files,omitempty"` // binary BLOBs among the values
}

// RowConflict is an edit of a row that somebody changed after it was read.
type RowConflict struct {
	Edit int         `json:"edit"` // index of the edit
	Now  []CellValue `json:"now"`  // the columns of Was that differ, as they are now
}

// SaveResult is the outcome of SaveRows. On a failure nothing of the
// edits is kept; Failed is the index of the edit that failed. Conflicts are
// a failure too, without an Error. With Unknown the connection was lost
// during the COMMIT, and the edits may be in the database.
type SaveResult struct {
	Applied   int           `json:"applied"`
	Failed    int           `json:"failed"`
	Error     *SQLError     `json:"error"`
	Conflicts []RowConflict `json:"conflicts"`
	Unknown   bool          `json:"unknown"`
	Tx        query.TxState `json:"tx"`
}

// ErrRowNotFound is reported when an update or delete by key does not
// touch exactly one row: its key was changed or it was deleted meanwhile.
var ErrRowNotFound = errors.New("the row is not found by its key")

// ErrBadEdit is returned for an edit that cannot be turned into SQL.
var ErrBadEdit = errors.New("bad row edit")

const (
	editSavepoint = "EMBER_ROW_EDITS"
	maxConflicts  = 100 // more are not worth showing at once
)

// SaveRows applies row edits to a table in the transaction of an editor, all
// or nothing: they run under a savepoint, so a failure leaves the rest of
// the transaction as it was. With commit the transaction is committed.
func (a *App) SaveRows(connID, docID, table string, edits []RowEdit, commit bool) (_ SaveResult, err error) {
	sp := a.op("data.save", connID, "edits", len(edits), "commit", commit)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return SaveResult{}, err
	}
	if sess.conn.ReadOnly() {
		return SaveResult{}, ErrReadOnlyProfile
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return SaveResult{}, err
	}
	var octets octetColumns
	if t, ok := s.Table(table); ok {
		octets = octetsOf(t)
	}
	d, tab := sess.doc(docID)
	stmts := make([]editStmt, len(edits))
	for i, e := range edits {
		e, err = sess.readPicked(e)
		if err != nil {
			return SaveResult{Failed: i, Error: sqlError(err, "", false), Conflicts: []RowConflict{}, Tx: d.State()}, nil
		}
		stmts[i], err = editSQL(table, octets, e)
		if err != nil && !errors.Is(err, errNotBytes) {
			return SaveResult{}, fmt.Errorf("edit %d: %w", i, err)
		}
		if err == nil {
			err = checkValues(sess.conn.Charset(), e)
		}
		if err != nil {
			return SaveResult{Failed: i, Error: sqlError(err, "", false), Conflicts: []RowConflict{}, Tx: d.State()}, nil
		}
	}
	// A key of its own: the result of the tab stays open for reading.
	sv := saver{d: d, tab: tab + "/save", commit: commit, charset: sess.conn.Charset()}
	res, err := sv.save(edits, stmts)
	if err != nil {
		return SaveResult{}, err
	}
	if res.Conflicts == nil {
		res.Conflicts = []RowConflict{} // the frontend expects a list
	}
	sp.Add("conflicts", len(res.Conflicts), "broken", res.Tx.Broken)
	return res, nil
}

// editDoc is what saver needs of a query.Doc.
type editDoc interface {
	Execute(tab, stmt string, params map[string]*string, page int) (query.Result, error)
	ExecuteValues(tab, stmt string, params map[string]any, page int) (query.Result, error)
	Blob(tab string, row, col int) (any, error)
	CloseTab(tab string)
	State() query.TxState
	Commit() (ddl bool, err error)
	Rollback() error
	Break()
}

// saver runs the statements of row edits.
type saver struct {
	d       editDoc
	tab     string
	commit  bool
	charset string // of the connection
}

func (s saver) save(edits []RowEdit, stmts []editStmt) (SaveResult, error) {
	defer s.d.CloseTab(s.tab)
	if _, err := s.d.Execute(s.tab, "SAVEPOINT "+editSavepoint, nil, 0); err != nil {
		return SaveResult{}, err
	}
	var conflicts []RowConflict
	for i, st := range stmts {
		now, err := s.run(st, edits[i])
		if err != nil {
			return s.undo(SaveResult{Failed: i, Error: sqlError(err, st.sql, isUTF8(s.charset))}), nil
		}
		if len(now) > 0 {
			conflicts = append(conflicts, RowConflict{Edit: i, Now: now})
		}
		if len(conflicts) == maxConflicts {
			break
		}
	}
	if len(conflicts) > 0 {
		return s.undo(SaveResult{Failed: conflicts[0].Edit, Conflicts: conflicts}), nil
	}
	// Without its savepoint this is not the transaction the edits began in.
	release := "RELEASE SAVEPOINT " + editSavepoint
	if _, err := s.d.Execute(s.tab, release, nil, 0); err != nil {
		return s.undo(SaveResult{Failed: len(edits), Error: sqlError(err, release, isUTF8(s.charset))}), nil
	}
	res := SaveResult{Failed: -1, Applied: len(edits)}
	if s.commit {
		if _, err := s.d.Commit(); err != nil {
			res = SaveResult{Failed: len(edits), Error: sqlError(err, "COMMIT", isUTF8(s.charset)), Unknown: commitUnknown(err)}
		}
	}
	res.Tx = s.d.State()
	return res, nil
}

// run executes an edit and returns the columns of e.Was that somebody
// changed since they were read. The edit is done nevertheless: the caller
// undoes it.
func (s saver) run(st editStmt, e RowEdit) (now []CellValue, err error) {
	if !st.one {
		_, err := s.d.ExecuteValues(s.tab, st.sql, st.params, 0)
		return nil, err
	}
	r, err := s.d.ExecuteValues(s.tab, st.sql, st.params, 2)
	if err != nil {
		return nil, err
	}
	// Before Firebird 5 a statement that found nothing returns a row of NULLs.
	if len(r.Rows) != 1 || r.Rows[0][0] == nil {
		return nil, ErrRowNotFound
	}
	for i, w := range e.Was {
		col := st.keys + i
		full, err := s.full(r.Rows[0][col], col)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", w.Column, err)
		}
		if !sameCell(w.Value, full) {
			now = append(now, CellValue{Column: w.Column, Value: full})
		}
	}
	return now, nil
}

// full returns the whole value of a cell. Only text BLOBs are edited, but
// before Firebird 5 the driver takes those of RETURNING for binary ones.
func (s saver) full(cell any, col int) (any, error) {
	if _, ok := cell.(query.BlobRef); !ok {
		return cell, nil
	}
	v, err := s.d.Blob(s.tab, 0, col)
	if err != nil {
		return nil, err
	}
	if b, ok := v.([]byte); ok {
		text, _ := fb.DecodeText(b, s.charset)
		return text, nil
	}
	return v, nil
}

// sameCell compares a cell that went to the frontend and back with one read
// now, in the form both have there: a long text may be a reference.
func sameCell(was, now any) bool {
	was = viaJSON(was)
	if reflect.DeepEqual(was, viaJSON(now)) {
		return true
	}
	text, ok := now.(string)
	return ok && reflect.DeepEqual(was, viaJSON(query.TextCell(text)))
}

func viaJSON(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	if json.Unmarshal(b, &out) != nil {
		return v
	}
	return out
}

// undo returns the transaction to where it was before the edits. When the
// server refuses, a transaction of the edits alone is rolled back, and one
// with other work is left for the user to roll back: it cannot be committed.
func (s saver) undo(failed SaveResult) (res SaveResult) {
	res = failed
	defer func() { res.Tx = s.d.State() }()
	if !s.d.State().Active { // lost with its connection
		return res
	}
	_, err := s.d.Execute(s.tab, "ROLLBACK TO SAVEPOINT "+editSavepoint, nil, 0)
	if err == nil || !s.d.State().Active {
		return res
	}
	if s.commit && s.d.Rollback() == nil {
		return res
	}
	s.d.Break()
	msg := "undo the edits: " + err.Error()
	if res.Error == nil {
		res.Error = &SQLError{Offset: -1, Message: msg}
	} else {
		res.Error.Message += "; " + msg
	}
	return res
}

type editStmt struct {
	sql    string
	params map[string]any
	one    bool // must touch exactly one row
	keys   int  // how many key columns the row returned begins with
}

// arg adds a parameter and returns its mark.
func (st *editStmt) arg(v any) string {
	st.params[strconv.Itoa(len(st.params)+1)] = v
	return "?"
}

// returning makes the statement answer with the row as it was before it: the
// key, then the columns of e.Was. DELETE knows only the old row, without OLD.
func (st *editStmt) returning(e RowEdit) {
	old := ""
	if e.Op == "update" {
		old = "OLD."
	}
	cols := make([]string, 0, len(e.Key)+len(e.Was))
	for _, k := range e.Key {
		cols = append(cols, old+fbtypes.QuoteIdent(k.Column))
	}
	for _, w := range e.Was {
		cols = append(cols, old+fbtypes.QuoteIdent(w.Column))
	}
	st.sql += " RETURNING " + strings.Join(cols, ", ")
	st.one, st.keys = true, len(e.Key)
}

// editSQL builds the statement of an edit with ? parameters.
func editSQL(table string, octets octetColumns, e RowEdit) (editStmt, error) {
	st := editStmt{params: map[string]any{}}
	where := func() (string, error) {
		if len(e.Key) == 0 {
			return "", fmt.Errorf("no key: %w", ErrBadEdit)
		}
		conds := make([]string, 0, len(e.Key))
		for _, k := range e.Key {
			if k.Value == nil {
				return "", fmt.Errorf("NULL in key %s: %w", k.Column, ErrBadEdit)
			}
			v, err := octets.param(k)
			if err != nil {
				return "", err
			}
			conds = append(conds, fbtypes.QuoteIdent(k.Column)+" = "+st.arg(v))
		}
		return " WHERE " + strings.Join(conds, " AND "), nil
	}
	t := fbtypes.QuoteIdent(table)
	switch e.Op {
	case "update":
		vals, err := octets.set(e)
		if err != nil {
			return st, err
		}
		if len(vals) == 0 {
			return st, fmt.Errorf("nothing to update: %w", ErrBadEdit)
		}
		sets := make([]string, len(vals))
		for i, c := range vals {
			sets[i] = fbtypes.QuoteIdent(c.column) + " = " + st.arg(c.value)
		}
		w, err := where()
		st.sql = "UPDATE " + t + " SET " + strings.Join(sets, ", ") + w
		st.returning(e)
		return st, err
	case "delete":
		w, err := where()
		st.sql = "DELETE FROM " + t + w
		st.returning(e)
		return st, err
	case "insert":
		vals, err := octets.set(e)
		if err != nil {
			return st, err
		}
		if len(vals) == 0 {
			st.sql = "INSERT INTO " + t + " DEFAULT VALUES"
			return st, nil
		}
		cols := make([]string, len(vals))
		marks := make([]string, len(vals))
		for i, c := range vals {
			cols[i], marks[i] = c.column, st.arg(c.value)
		}
		st.sql = "INSERT INTO " + t + " (" + quoteNames(cols) + ") VALUES (" + strings.Join(marks, ", ") + ")"
		return st, nil
	default:
		return st, fmt.Errorf("op %q: %w", e.Op, ErrBadEdit)
	}
}

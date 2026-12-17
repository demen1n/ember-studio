package api

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/query"
)

// DataColumn is a column of an editable result.
type DataColumn struct {
	Field    string `json:"field"` // the table column; "" for an expression
	Editable bool   `json:"editable"`
	Key      bool   `json:"key"`
}

// DataSource tells how the rows of a result map onto one table. ReadOnly
// is why the rows cannot be changed, "" when they can.
type DataSource struct {
	Table    string       `json:"table"`
	SQL      string       `json:"sql"`
	Columns  []DataColumn `json:"columns"` // in result order
	Key      []string     `json:"key"`     // primary key columns
	ReadOnly string       `json:"readOnly"`
	Lookups  []Lookup     `json:"lookups"` // foreign keys of the rows
}

// SortKey orders the data of a table.
type SortKey struct {
	Column string `json:"column"`
	Desc   bool   `json:"desc"`
}

// TableData returns the query of the data tab of a table: every column,
// the filter (a condition typed by the person and those of the filter
// panel) and the order.
func (a *App) TableData(connID, table, where string, filter []FilterCond, order []SortKey) (_ DataSource, err error) {
	sp := a.op("data.open", connID)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return DataSource{}, err
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return DataSource{}, err
	}
	t, ok := s.Table(table)
	if !ok {
		return DataSource{}, fmt.Errorf("%s: %w", table, ErrNotTable)
	}
	fields := make([]string, len(t.Fields))
	for i, f := range t.Fields {
		fields[i] = f.Name
	}
	src := dataSource(t, fields, sess.conn.ReadOnly())

	var b strings.Builder
	b.WriteString("SELECT " + quoteNames(fields) + "\nFROM " + fbtypes.QuoteIdent(t.Name))
	cond, err := whereSQL(where, filter)
	if err != nil {
		return DataSource{}, err
	}
	b.WriteString(cond)
	if len(order) > 0 {
		keys := make([]string, len(order))
		for i, k := range order {
			keys[i] = fbtypes.QuoteIdent(k.Column)
			if k.Desc {
				keys[i] += " DESC"
			}
		}
		b.WriteString("\nORDER BY " + strings.Join(keys, ", "))
	}
	src.SQL = b.String()
	return src, nil
}

// dataSource maps result columns (table fields, "" for expressions) onto
// a table and tells whether its rows can be changed.
func dataSource(t *meta.Table, fields []string, readOnly bool) DataSource {
	src := DataSource{Table: t.Name, Columns: make([]DataColumn, len(fields)), Key: []string{}, Lookups: lookups(t, fields)}
	for _, c := range t.Constraints {
		if c.Kind == meta.PrimaryKey {
			src.Key = slices.Clone(c.Fields)
		}
	}
	for i, name := range fields {
		f := field(t, name)
		if f == nil {
			continue
		}
		src.Columns[i] = DataColumn{
			Field:    f.Name,
			Key:      slices.Contains(src.Key, f.Name),
			Editable: f.Computed == "" && (f.Identity == nil || !f.Identity.Always) && !isBinaryBlob(f),
		}
	}
	switch {
	case t.System || t.Kind == meta.TableExternal:
		src.ReadOnly = "системная или внешняя таблица"
	case readOnly:
		src.ReadOnly = "подключение только для чтения"
	case len(src.Key) == 0:
		src.ReadOnly = "у таблицы нет первичного ключа — строки нельзя однозначно найти"
	case !containsAll(fields, src.Key):
		src.ReadOnly = "в результате нет всех столбцов первичного ключа (" + strings.Join(src.Key, ", ") + ")"
	}
	return src
}

func field(t *meta.Table, name string) *meta.Field {
	for _, f := range t.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

func isBinaryBlob(f *meta.Field) bool {
	return f.Type.Code == fbtypes.CodeBlob && f.Type.SubType != fbtypes.SubTypeText
}

func containsAll(list, want []string) bool {
	for _, w := range want {
		if !slices.Contains(list, w) {
			return false
		}
	}
	return true
}

func quoteNames(names []string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = fbtypes.QuoteIdent(n)
	}
	return strings.Join(q, ", ")
}

// ColumnValue is a value of a column; nil is NULL.
type ColumnValue struct {
	Column string  `json:"column"`
	Value  *string `json:"value"`
}

// RowEdit is a change of one row. Key holds the primary key of the row as
// it was read; Values the changed columns, or every given column of a new
// row.
type RowEdit struct {
	Op     string        `json:"op"` // update, insert, delete
	Key    []ColumnValue `json:"key"`
	Values []ColumnValue `json:"values"`
}

// SaveResult is the outcome of SaveRows. On a failure nothing of the
// edits is kept; Failed is the index of the edit that failed.
type SaveResult struct {
	Applied int           `json:"applied"`
	Failed  int           `json:"failed"`
	Error   *SQLError     `json:"error"`
	Tx      query.TxState `json:"tx"`
}

// ErrRowNotFound is reported when an update or delete by key does not
// touch exactly one row: it was changed or deleted meanwhile.
var ErrRowNotFound = errors.New("the row is not found by its key")

// ErrBadEdit is returned for an edit that cannot be turned into SQL.
var ErrBadEdit = errors.New("bad row edit")

const editSavepoint = "EMBER_ROW_EDITS"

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
	stmts := make([]editStmt, len(edits))
	for i, e := range edits {
		if stmts[i], err = editSQL(table, e); err != nil {
			return SaveResult{}, fmt.Errorf("edit %d: %w", i, err)
		}
	}
	d, tab := sess.doc(docID)
	res := SaveResult{Failed: -1}
	for i, e := range edits {
		if err := checkValues(sess.conn.Charset(), e); err != nil {
			res.Failed, res.Error, res.Tx = i, sqlError(err, "", false), d.State()
			return res, nil
		}
	}
	if _, err := d.Execute(tab, "SAVEPOINT "+editSavepoint, nil, 0); err != nil {
		return SaveResult{}, err
	}
	utf8Conn := isUTF8(sess.conn.Charset())
	for i, st := range stmts {
		r, err := d.Execute(tab, st.sql, st.params, 0)
		if err == nil && st.one && r.Affected != 1 {
			err = fmt.Errorf("%w: %d rows affected", ErrRowNotFound, r.Affected)
		}
		if err != nil {
			res.Failed, res.Error = i, sqlError(err, st.sql, utf8Conn)
			_, _ = d.Execute(tab, "ROLLBACK TO SAVEPOINT "+editSavepoint, nil, 0)
			res.Tx = d.State()
			return res, nil
		}
		res.Applied++
	}
	_, _ = d.Execute(tab, "RELEASE SAVEPOINT "+editSavepoint, nil, 0)
	if commit {
		if _, err := d.Commit(); err != nil {
			res.Failed, res.Error, res.Applied = len(edits), sqlError(err, "COMMIT", utf8Conn), 0
		}
	}
	res.Tx = d.State()
	return res, nil
}

type editStmt struct {
	sql    string
	params map[string]*string
	one    bool // must touch exactly one row
}

// arg adds a parameter and returns its mark.
func (st *editStmt) arg(v *string) string {
	st.params[strconv.Itoa(len(st.params)+1)] = v
	return "?"
}

// editSQL builds the statement of an edit with ? parameters.
func editSQL(table string, e RowEdit) (editStmt, error) {
	st := editStmt{params: map[string]*string{}}
	where := func() (string, error) {
		if len(e.Key) == 0 {
			return "", fmt.Errorf("no key: %w", ErrBadEdit)
		}
		conds := make([]string, 0, len(e.Key))
		for _, k := range e.Key {
			if k.Value == nil {
				return "", fmt.Errorf("NULL in key %s: %w", k.Column, ErrBadEdit)
			}
			conds = append(conds, fbtypes.QuoteIdent(k.Column)+" = "+st.arg(k.Value))
		}
		return " WHERE " + strings.Join(conds, " AND "), nil
	}
	t := fbtypes.QuoteIdent(table)
	switch e.Op {
	case "update":
		if len(e.Values) == 0 {
			return st, fmt.Errorf("nothing to update: %w", ErrBadEdit)
		}
		sets := make([]string, 0, len(e.Values))
		for _, c := range e.Values {
			sets = append(sets, fbtypes.QuoteIdent(c.Column)+" = "+st.arg(c.Value))
		}
		w, err := where()
		st.sql, st.one = "UPDATE "+t+" SET "+strings.Join(sets, ", ")+w, true
		return st, err
	case "delete":
		w, err := where()
		st.sql, st.one = "DELETE FROM "+t+w, true
		return st, err
	case "insert":
		if len(e.Values) == 0 {
			st.sql = "INSERT INTO " + t + " DEFAULT VALUES"
			return st, nil
		}
		cols := make([]string, len(e.Values))
		marks := make([]string, len(e.Values))
		for i, c := range e.Values {
			cols[i], marks[i] = c.Column, st.arg(c.Value)
		}
		st.sql = "INSERT INTO " + t + " (" + quoteNames(cols) + ") VALUES (" + strings.Join(marks, ", ") + ")"
		return st, nil
	default:
		return st, fmt.Errorf("op %q: %w", e.Op, ErrBadEdit)
	}
}

func sortedKeys(m map[string]*string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// checkParams refuses values the connection character set cannot hold:
// the driver would send them as empty strings.
func checkParams(charset string, params map[string]*string) error {
	for _, k := range sortedKeys(params) {
		if v := params[k]; v != nil {
			if err := fb.CheckText(charset, *v); err != nil {
				return fmt.Errorf("parameter %s: %w", k, err)
			}
		}
	}
	return nil
}

// checkValues is checkParams for the columns of a row edit.
func checkValues(charset string, e RowEdit) error {
	for _, c := range slices.Concat(e.Values, e.Key) {
		if c.Value != nil {
			if err := fb.CheckText(charset, *c.Value); err != nil {
				return fmt.Errorf("%s: %w", c.Column, err)
			}
		}
	}
	return nil
}

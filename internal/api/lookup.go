package api

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/query"
)

// lookupPage is how many rows of a referenced table are read at once; the
// search narrows a longer one.
const lookupPage = 500

// ErrOwnDoc is returned when a call that ends its transaction names a query
// tab: that would end the one of the editor.
var ErrOwnDoc = errors.New("a document of its own is needed")

// Lookup is a foreign key all columns of which are in a result.
type Lookup struct {
	Table   string         `json:"table"` // the referenced one
	Columns []LookupColumn `json:"columns"`
}

// LookupColumn pairs a column of the result with the one it refers to.
type LookupColumn struct {
	Index int    `json:"index"` // in result order
	Ref   string `json:"ref"`
}

// lookups finds the foreign keys of a table among result columns.
func lookups(t *meta.Table, fields []string) []Lookup {
	out := []Lookup{}
	for _, c := range t.Constraints {
		if c.Kind != meta.ForeignKey || len(c.Fields) != len(c.RefFields) || !containsAll(fields, c.Fields) {
			continue
		}
		l := Lookup{Table: c.RefTable, Columns: make([]LookupColumn, len(c.Fields))}
		for i, f := range c.Fields {
			l.Columns[i] = LookupColumn{Index: slices.Index(fields, f), Ref: c.RefFields[i]}
		}
		out = append(out, l)
	}
	return out
}

// LookupResult are rows of a referenced table.
type LookupResult struct {
	Columns []query.Column `json:"columns"`
	Rows    [][]any        `json:"rows"`
	More    bool           `json:"more"`
	// Current is the row the cell refers to now; nil when it is empty or
	// refers to nothing.
	Current []any     `json:"current"`
	Error   *SQLError `json:"error"`
}

// LookupRows reads rows of a referenced table for choosing a value: the
// first ones by key that contain search, and the row with the current key.
// The transaction ends at once. docID names the list for Cancel and
// CloseDoc; a query tab ("<editor>/<tab>") is refused: its transaction is
// the one of the editor and must not end here.
func (a *App) LookupRows(connID, docID, table string, key []ColumnValue, search string) (_ LookupResult, err error) {
	sp := a.op("data.lookup", connID, "search", search != "")
	defer func() { sp.End(err, errAttrs) }()
	if strings.Contains(docID, "/") {
		return LookupResult{}, ErrOwnDoc
	}
	sess, err := a.session(connID)
	if err != nil {
		return LookupResult{}, err
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return LookupResult{}, err
	}
	t, ok := s.Table(table)
	if !ok {
		return LookupResult{}, fmt.Errorf("%s: %w", table, ErrNotTable)
	}
	res := LookupResult{Columns: []query.Column{}, Rows: [][]any{}}
	d, tab := sess.doc(docID)
	defer d.Rollback() //nolint:errcheck // nothing was changed

	read := func(st editStmt, page int) (query.Result, bool) {
		err := checkTexts(sess.conn.Charset(), st.params)
		var r query.Result
		if err == nil {
			r, err = d.ExecuteValues(tab, st.sql, st.params, page)
		}
		if err != nil {
			res.Error = sqlError(err, st.sql, isUTF8(sess.conn.Charset()))
		}
		return r, err == nil
	}
	if st, ok := currentSQL(t, key); ok {
		r, ok := read(st, 1)
		if !ok {
			return res, nil
		}
		if len(r.Rows) > 0 {
			res.Current = r.Rows[0]
		}
	}
	if r, ok := read(lookupSQL(t, key, strings.TrimSpace(search)), lookupPage); ok {
		res.Columns, res.Rows, res.More = r.Columns, r.Rows, r.More
	}
	sp.Add("rows", len(res.Rows), "more", res.More)
	return res, nil
}

// lookupSelect selects the columns shown in a list: all but BLOBs.
func lookupSelect(t *meta.Table) string {
	var names []string
	for _, f := range t.Fields {
		if f.Type.Code != fbtypes.CodeBlob {
			names = append(names, f.Name)
		}
	}
	return "SELECT " + quoteNames(names) + "\nFROM " + fbtypes.QuoteIdent(t.Name)
}

// currentSQL selects the row with the key; ok is false when a part of the
// key is NULL: it refers to nothing then.
func currentSQL(t *meta.Table, key []ColumnValue) (editStmt, bool) {
	st := editStmt{params: map[string]any{}}
	conds := make([]string, len(key))
	octets := octetsOf(t)
	for i, k := range key {
		v, err := octets.param(k)
		if v == nil || err != nil { // not bytes: no row has it
			return st, false
		}
		conds[i] = fbtypes.QuoteIdent(k.Column) + " = " + st.arg(v)
	}
	st.sql = lookupSelect(t) + "\nWHERE " + strings.Join(conds, " AND ")
	return st, len(key) > 0
}

// lookupSQL selects the rows by key: those with search inside a text
// column or at the start of a key column.
func lookupSQL(t *meta.Table, key []ColumnValue, search string) editStmt {
	st := editStmt{params: map[string]any{}}
	order := make([]string, len(key))
	for i, k := range key {
		order[i] = k.Column
	}
	st.sql = lookupSelect(t)
	if search != "" {
		var conds []string
		for _, f := range t.Fields {
			switch {
			case isOctets(f):
				if b, err := parseBytes(search); err == nil && len(b) <= f.Type.Length {
					conds = append(conds, fbtypes.QuoteIdent(f.Name)+" = "+st.arg(b))
				}
			case f.Type.IsText() && f.Type.Code != fbtypes.CodeBlob:
				// A shorter column cannot hold it, and the server refuses a
				// parameter longer than the column.
				if f.Type.CharLength >= utf8.RuneCountInString(search) {
					conds = append(conds, fbtypes.QuoteIdent(f.Name)+" CONTAINING "+st.arg(search))
				}
			case slices.Contains(order, f.Name) && utf8.RuneCountInString(search) <= keyTextLen:
				conds = append(conds, fmt.Sprintf("CAST(%s AS VARCHAR(%d)) STARTING WITH %s",
					fbtypes.QuoteIdent(f.Name), keyTextLen, st.arg(search)))
			}
		}
		if len(conds) == 0 {
			conds = []string{"1 = 0"}
		}
		st.sql += "\nWHERE " + strings.Join(conds, "\n   OR ")
	}
	if len(order) > 0 {
		st.sql += "\nORDER BY " + quoteNames(order)
	}
	return st
}

// keyTextLen holds any number, date or time as text.
const keyTextLen = 64

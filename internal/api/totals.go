package api

import (
	"fmt"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

// ColumnTotals are the totals of a table column; a total that the type
// does not have is nil, as is one of no values. There is no average: the
// server cuts that of integers to an integer.
type ColumnTotals struct {
	Count any `json:"count"` // of values that are not NULL
	Sum   any `json:"sum"`
	Min   any `json:"min"`
	Max   any `json:"max"`
}

// TotalsResult is the outcome of TableTotals.
type TotalsResult struct {
	Columns []ColumnTotals `json:"columns"` // in table order
	Error   *SQLError      `json:"error"`
}

// TableTotals counts the totals of the rows the data tab shows with the
// same conditions, all of them and not only those read. See aggregate for
// docID.
func (a *App) TableTotals(connID, docID, table, where string, filter []FilterCond) (_ TotalsResult, err error) {
	sp := a.op("data.totals", connID)
	defer func() { sp.End(err, errAttrs) }()
	t, err := a.table(connID, table)
	if err != nil {
		return TotalsResult{}, err
	}
	res := TotalsResult{Columns: make([]ColumnTotals, len(t.Fields))}
	items, cells := totalItems(t, res.Columns)
	row, sqlErr, err := a.aggregate(connID, docID, t, items, where, filter)
	if err != nil {
		return TotalsResult{}, err
	}
	res.Error = sqlErr
	if row != nil {
		for i, cell := range cells {
			*cell = row[i]
		}
	}
	return res, nil
}

// CountResult is the outcome of CountRows.
type CountResult struct {
	Rows  any       `json:"rows"`
	Error *SQLError `json:"error"`
}

// CountRows counts the rows of a table that meet the conditions of the data
// tab. See aggregate for docID.
func (a *App) CountRows(connID, docID, table, where string, filter []FilterCond) (_ CountResult, err error) {
	sp := a.op("data.count", connID)
	defer func() { sp.End(err, errAttrs) }()
	t, err := a.table(connID, table)
	if err != nil {
		return CountResult{}, err
	}
	row, sqlErr, err := a.aggregate(connID, docID, t, []string{"COUNT(*)"}, where, filter)
	if err != nil {
		return CountResult{}, err
	}
	res := CountResult{Error: sqlErr}
	if row != nil {
		res.Rows = row[0]
	}
	return res, nil
}

// table finds a table or a view in the metadata.
func (a *App) table(connID, name string) (*meta.Table, error) {
	s, err := a.schema(connID, false)
	if err != nil {
		return nil, err
	}
	t, ok := s.Table(name)
	if !ok {
		return nil, fmt.Errorf("%s: %w", name, ErrNotTable)
	}
	return t, nil
}

// aggregate runs a query of one row over a table. It has a transaction of
// its own that ends at once: docID names it for Cancel and CloseDoc and
// cannot be a query tab, see ErrOwnDoc.
func (a *App) aggregate(
	connID, docID string, t *meta.Table, items []string, where string, filter []FilterCond,
) ([]any, *SQLError, error) {
	if strings.Contains(docID, "/") {
		return nil, nil, ErrOwnDoc
	}
	sess, err := a.session(connID)
	if err != nil {
		return nil, nil, err
	}
	cond, err := whereSQL(where, filter)
	if err != nil {
		return nil, nil, err
	}
	sql := "SELECT " + strings.Join(items, ", ") + "\nFROM " + fbtypes.QuoteIdent(t.Name) + cond

	d, tab := sess.doc(docID)
	defer d.Rollback() //nolint:errcheck // nothing was changed
	r, err := d.Execute(tab, sql, nil, 1)
	if err != nil {
		return nil, sqlError(err, sql, isUTF8(sess.conn.Charset())), nil
	}
	if len(r.Rows) != 1 {
		return nil, nil, nil
	}
	return r.Rows[0], nil, nil
}

// totalItems lists the aggregates of every column and where their values
// go in out.
func totalItems(t *meta.Table, out []ColumnTotals) (items []string, cells []*any) {
	for i, f := range t.Fields {
		add := func(fn string, cell *any) {
			items = append(items, fn+"("+fbtypes.QuoteIdent(f.Name)+")")
			cells = append(cells, cell)
		}
		add("COUNT", &out[i].Count)
		switch f.Type.Code {
		case fbtypes.CodeSmallint, fbtypes.CodeInteger, fbtypes.CodeInt64, fbtypes.CodeInt128,
			fbtypes.CodeFloat, fbtypes.CodeDouble, fbtypes.CodeDecFloat16, fbtypes.CodeDecFloat34:
			add("SUM", &out[i].Sum)
		case fbtypes.CodeDate, fbtypes.CodeTime, fbtypes.CodeTimestamp:
		default:
			continue
		}
		add("MIN", &out[i].Min)
		add("MAX", &out[i].Max)
	}
	return items, cells
}

// whereSQL joins a condition typed by the person with those of the filter
// panel into a WHERE clause, "" without any.
func whereSQL(typed string, filter []FilterCond) (string, error) {
	cond, err := filterSQL(filter)
	if err != nil {
		return "", err
	}
	switch hasTyped := strings.TrimSpace(typed) != ""; {
	case hasTyped && cond != "":
		// On lines of its own: it may end with a comment.
		return "\nWHERE (" + typed + "\n) AND (" + cond + ")", nil
	case hasTyped:
		return "\nWHERE " + typed, nil
	case cond != "":
		return "\nWHERE " + cond, nil
	default:
		return "", nil
	}
}

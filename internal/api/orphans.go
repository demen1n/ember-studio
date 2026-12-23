package api

import (
	"errors"
	"fmt"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// ErrKeyColumns is returned when the columns of a foreign key do not pair
// with those of the key it refers to.
var ErrKeyColumns = errors.New("columns of the keys do not match")

// OrphansResult is the outcome of CountOrphans.
type OrphansResult struct {
	Count int64     `json:"count"`
	Error *SQLError `json:"error"`
}

// CountOrphans counts the rows of a table that would keep a foreign key
// from being created: those with no row in refTable. As in the server, a
// row with a NULL in the key is not checked. The count has a transaction of
// its own that ends at once: docID names it for Cancel and CloseDoc and
// cannot be a query tab, see ErrOwnDoc.
func (a *App) CountOrphans(connID, docID, table string, columns []string, refTable string, refColumns []string) (_ OrphansResult, err error) {
	sp := a.op("table.orphans", connID)
	defer func() { sp.End(err, errAttrs) }()
	if strings.Contains(docID, "/") {
		return OrphansResult{}, ErrOwnDoc
	}
	if len(columns) == 0 || len(columns) != len(refColumns) {
		return OrphansResult{}, ErrKeyColumns
	}
	sess, err := a.session(connID)
	if err != nil {
		return OrphansResult{}, err
	}
	sql := orphansSQL(table, columns, refTable, refColumns)
	d, tab := sess.doc(docID)
	defer d.Rollback() //nolint:errcheck // nothing was changed
	r, err := d.Execute(tab, sql, nil, 1)
	if err != nil {
		return OrphansResult{Error: sqlError(err, sql, isUTF8(sess.conn.Charset()))}, nil
	}
	if len(r.Rows) == 1 {
		if n, ok := r.Rows[0][0].(int64); ok {
			return OrphansResult{Count: n}, nil
		}
	}
	return OrphansResult{}, fmt.Errorf("count rows: %w", errors.ErrUnsupported)
}

func orphansSQL(table string, columns []string, refTable string, refColumns []string) string {
	filled := make([]string, len(columns))
	pairs := make([]string, len(columns))
	for i, c := range columns {
		own := "C." + fbtypes.QuoteIdent(c)
		filled[i] = own + " IS NOT NULL"
		pairs[i] = "P." + fbtypes.QuoteIdent(refColumns[i]) + " = " + own
	}
	return "SELECT COUNT(*)\nFROM " + fbtypes.QuoteIdent(table) + " C\nWHERE " + strings.Join(filled, " AND ") +
		"\n  AND NOT EXISTS (SELECT 1 FROM " + fbtypes.QuoteIdent(refTable) + " P WHERE " + strings.Join(pairs, " AND ") + ")"
}

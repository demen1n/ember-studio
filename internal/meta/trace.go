package meta

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
)

// Trace is what a transaction left of a DDL statement in the system tables.
type Trace struct {
	Found   bool  // the object is there
	Version int64 // the transaction that wrote its row last
	// Mine is set when the asked transaction wrote the object or, for a
	// table, a column, an index or a constraint of it.
	Mine bool
}

// traceTables have a row for each object of a kind.
var traceTables = map[Kind]struct{ table, where string }{
	KindTable:     {"rdb$relations", "rdb$relation_name = ?"},
	KindView:      {"rdb$relations", "rdb$relation_name = ?"},
	KindProcedure: {"rdb$procedures", "rdb$procedure_name = ? and rdb$package_name is null"},
	KindFunction:  {"rdb$functions", "rdb$function_name = ? and rdb$package_name is null"},
	KindTrigger:   {"rdb$triggers", "rdb$trigger_name = ?"},
	KindPackage:   {"rdb$packages", "rdb$package_name = ?"},
	KindDomain:    {"rdb$fields", "rdb$field_name = ?"},
	KindIndex:     {"rdb$indices", "rdb$index_name = ?"},
	KindException: {"rdb$exceptions", "rdb$exception_name = ?"},
	KindGenerator: {"rdb$generators", "rdb$generator_name = ?"},
	KindRole:      {"rdb$roles", "rdb$role_name = ?"},
}

// tableParts have a row for each part of a table: some ALTER TABLE write
// only there.
var tableParts = []string{"rdb$relation_fields", "rdb$indices", "rdb$relation_constraints"}

// TraceOf looks for the transaction tx in the rows of an object. The reader
// must see what tx committed.
func TraceOf(ctx context.Context, q Querier, kind Kind, name string, tx int64) (Trace, error) {
	t, ok := traceTables[kind]
	if !ok {
		return Trace{}, fmt.Errorf("no trace for objects of kind %s", kind)
	}
	var tr Trace
	row := make([]sql.NullString, 1)
	found, err := queryRow(ctx, q, "select rdb$record_version from "+t.table+" where "+t.where, row, name)
	if err != nil {
		return tr, fmt.Errorf("read the trace of an object: %w", err)
	}
	if !found {
		return tr, nil
	}
	if tr.Version, err = strconv.ParseInt(row[0].String, 10, 64); err != nil {
		return tr, fmt.Errorf("read the trace of an object: %w", err)
	}
	tr.Found, tr.Mine = true, tr.Version == tx
	if kind != KindTable {
		return tr, nil
	}
	for _, part := range tableParts {
		if tr.Mine {
			break
		}
		tr.Mine, err = queryRow(ctx, q, "select first 1 1 from "+part+
			" where rdb$relation_name = ? and rdb$record_version = ?", row, name, tx)
		if err != nil {
			return tr, fmt.Errorf("read the trace of a table: %w", err)
		}
	}
	return tr, nil
}

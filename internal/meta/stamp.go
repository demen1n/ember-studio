package meta

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
)

// stampQueries read the source columns hashed by Schema.stamp. Parameters
// and SQL SECURITY are not part of the stamp: a change of them without a
// change of the body is rare enough.
var stampQueries = map[Kind]string{
	KindProcedure: `select rdb$procedure_source from rdb$procedures
  where rdb$procedure_name = ? and rdb$package_name is null`,
	KindFunction: `select rdb$function_source from rdb$functions
  where rdb$function_name = ? and rdb$package_name is null`,
	KindPackage: `select rdb$package_header_source, rdb$package_body_source from rdb$packages
  where rdb$package_name = ?`,
	KindTrigger: `select rdb$trigger_source, trim(rdb$relation_name), rdb$trigger_type,
       coalesce(rdb$trigger_sequence, 0), coalesce(rdb$trigger_inactive, 0)
  from rdb$triggers where rdb$trigger_name = ?`,
	KindView: `select rdb$view_source from rdb$relations where rdb$relation_name = ?`,
}

// viewColumns are a part of the stamp of a view: a rename of one leaves the
// source as it was.
const viewColumns = `select trim(rdb$field_name) from rdb$relation_fields
 where rdb$relation_name = ? order by rdb$field_position, rdb$field_name`

// Stamp reads the current server stamp of a routine; "" if it no longer
// exists. Compare it with Routine.Stamp to see whether somebody changed the
// object since it was opened.
func Stamp(ctx context.Context, q Querier, kind Kind, name string) (string, error) {
	query, ok := stampQueries[kind]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrNotEditable, kind)
	}
	cols := 1
	switch kind {
	case KindPackage:
		cols = 2
	case KindTrigger:
		cols = 5
	}
	vals := make([]sql.NullString, cols)
	found, err := queryRow(ctx, q, query, vals, name)
	if err != nil || !found {
		return "", err
	}
	src := make([]string, cols)
	for i, v := range vals {
		src[i] = v.String
	}
	if kind == KindTrigger {
		inactive, _ := strconv.Atoi(src[4])
		return hash(strings.TrimSpace(src[0]), src[1], src[2], src[3], strconv.FormatBool(inactive == 1)), nil
	}
	for i := range src {
		src[i] = strings.TrimSpace(src[i])
	}
	if kind == KindView {
		names, err := queryNames(ctx, q, viewColumns, name)
		if err != nil {
			return "", err
		}
		src = append(src, names...)
	}
	return hash(src...), nil
}

func queryNames(ctx context.Context, q Querier, query, name string) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// queryRow scans the first row of a query into vals; found is false when
// there is no row.
func queryRow(ctx context.Context, q Querier, query string, vals []sql.NullString, args ...any) (found bool, err error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return false, rows.Err()
	}
	dest := make([]any, len(vals))
	for i := range vals {
		dest[i] = &vals[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return false, err
	}
	return true, rows.Err()
}

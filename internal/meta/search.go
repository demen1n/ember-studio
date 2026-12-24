package meta

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Source is the text of a routine, package part, trigger or view.
type Source struct {
	Kind Kind
	Name string
	Part string // "header" or "body" for a package, empty otherwise
	Text string
}

// Package parts of a Source.
const (
	PartHeader = "header"
	PartBody   = "body"
)

// sourceQuery reads the sources of user objects of one kind: name and up to
// two text columns. %s is the filter on the text columns.
type sourceQuery struct {
	kind  Kind
	parts []string
	query string
	cols  []string
}

var sourceQueries = []sourceQuery{
	{KindProcedure, []string{""}, `select rdb$procedure_name, rdb$procedure_source from rdb$procedures
 where rdb$package_name is null and coalesce(rdb$system_flag, 0) = 0 and %s`, []string{"rdb$procedure_source"}},
	{KindFunction, []string{""}, `select rdb$function_name, rdb$function_source from rdb$functions
 where rdb$package_name is null and coalesce(rdb$system_flag, 0) = 0 and %s`, []string{"rdb$function_source"}},
	{KindPackage, []string{PartHeader, PartBody}, `select rdb$package_name, rdb$package_header_source, rdb$package_body_source
  from rdb$packages where coalesce(rdb$system_flag, 0) = 0 and %s`, []string{"rdb$package_header_source", "rdb$package_body_source"}},
	{KindTrigger, []string{""}, `select rdb$trigger_name, rdb$trigger_source from rdb$triggers
 where coalesce(rdb$system_flag, 0) = 0 and %s`, []string{"rdb$trigger_source"}},
	{KindView, []string{""}, `select rdb$relation_name, rdb$view_source from rdb$relations
 where rdb$view_blr is not null and coalesce(rdb$system_flag, 0) = 0 and %s`, []string{"rdb$view_source"}},
}

// SearchSources calls fn for the sources of user objects of the kinds that
// contain needle, ignoring case (CONTAINING); an empty needle selects every
// source. Only matching sources cross the network. A package comes as two
// sources, header and body, when either matches.
func SearchSources(ctx context.Context, q Querier, kinds []Kind, needle string, fn func(Source) error) error {
	for _, sq := range sourceQueries {
		if !hasKind(kinds, sq.kind) {
			continue
		}
		if err := sq.run(ctx, q, needle, fn); err != nil {
			return fmt.Errorf("search %s: %w", sq.kind, err)
		}
	}
	return nil
}

func hasKind(kinds []Kind, k Kind) bool {
	for _, x := range kinds {
		if x == k {
			return true
		}
	}
	return false
}

func (sq sourceQuery) run(ctx context.Context, q Querier, needle string, fn func(Source) error) error {
	conds := make([]string, len(sq.cols))
	var args []any
	for i, c := range sq.cols {
		if needle == "" {
			conds[i] = c + " is not null"
			continue
		}
		conds[i] = c + " containing ?"
		args = append(args, needle)
	}
	rows, err := q.QueryContext(ctx, fmt.Sprintf(sq.query, "("+strings.Join(conds, " or ")+")"), args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }() // rows.Err reports what matters

	for rows.Next() {
		var name string
		texts := make([]sql.NullString, len(sq.cols))
		dest := []any{&name}
		for i := range texts {
			dest = append(dest, &texts[i])
		}
		if err := rows.Scan(dest...); err != nil {
			return err
		}
		for i, t := range texts {
			text := strings.TrimSpace(t.String) // as the loader keeps it: lines match the editor
			if !t.Valid || text == "" {
				continue
			}
			src := Source{Kind: sq.kind, Name: strings.TrimSpace(name), Part: sq.parts[i], Text: text}
			if err := fn(src); err != nil {
				return err
			}
		}
	}
	return rows.Err()
}

// SearchSources runs SearchSources in a read-only transaction of the cache
// connection. After a lost connection it does not start again: fn has seen a
// part of the sources.
func (c *Cache) SearchSources(ctx context.Context, kinds []Kind, needle string, fn func(Source) error) error {
	tx, err := c.conn.BeginReadOnly(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep
	return SearchSources(ctx, tx, kinds, needle, fn)
}

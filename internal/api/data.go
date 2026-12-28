package api

import (
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

// DataColumn is a column of an editable result.
type DataColumn struct {
	Field    string `json:"field"` // the table column; "" for an expression
	Editable bool   `json:"editable"`
	Key      bool   `json:"key"`
	Binary   bool   `json:"binary"` // a BLOB that takes files, not text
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
			Binary:   f.Computed == "" && isBinaryBlob(f),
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

func sortedKeys[V any](m map[string]V) []string {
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

// checkTexts is checkParams for values of which some are not text.
func checkTexts(charset string, params map[string]any) error {
	for _, k := range sortedKeys(params) {
		if s, ok := params[k].(string); ok {
			if err := fb.CheckText(charset, s); err != nil {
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

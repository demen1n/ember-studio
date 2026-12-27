package api

import (
	"errors"
	"fmt"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/meta"
)

// ErrNotTable is returned when the table editor is asked for something
// that is not a user table.
var ErrNotTable = errors.New("not a user table")

// TableEditorInfo is what the table editor offers to choose from.
type TableEditorInfo struct {
	Major    int            `json:"major"`   // server major version
	Charset  string         `json:"charset"` // default character set of the database
	ReadOnly bool           `json:"readOnly"`
	Types    []ddl.TypeInfo `json:"types"` // available on the server
	Domains  []DomainInfo   `json:"domains"`
	Charsets []meta.Charset `json:"charsets"`
	Tables   []string       `json:"tables"` // targets of foreign keys
}

// DomainInfo is a user domain and its type, shown next to the domain name
// in the table editor.
type DomainInfo struct {
	Name string       `json:"name"`
	Type ddl.TypeSpec `json:"type"`
}

// TableEditorInfo returns the lists of the table editor for a connection.
func (a *App) TableEditorInfo(connID string) (_ TableEditorInfo, err error) {
	sp := a.op("table.info", connID)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return TableEditorInfo{}, err
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return TableEditorInfo{}, err
	}
	info := TableEditorInfo{
		Major: sess.conn.Info().Version.Major, Charset: s.Charset, ReadOnly: sess.conn.ReadOnly(),
		Charsets: s.Charsets, Domains: []DomainInfo{}, Tables: []string{}, Types: []ddl.TypeInfo{},
	}
	for _, t := range ddl.Types {
		if t.Since <= info.Major {
			info.Types = append(info.Types, t)
		}
	}
	for _, d := range s.Domains {
		if !d.System {
			info.Domains = append(info.Domains, DomainInfo{Name: d.Name, Type: ddl.DomainType(d, s.Charset)})
		}
	}
	for _, t := range s.Tables {
		if !t.System {
			info.Tables = append(info.Tables, t.Name)
		}
	}
	return info, nil
}

// OpenTable returns the editor model of a user table.
func (a *App) OpenTable(connID, name string) (_ *ddl.Table, err error) {
	sp := a.op("table.open", connID)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return nil, err
	}
	return tableModel(s, name)
}

func tableModel(s *meta.Schema, name string) (*ddl.Table, error) {
	t, ok := s.Table(name)
	if !ok || t.System || t.Kind == meta.TableExternal {
		return nil, fmt.Errorf("%s: %w", name, ErrNotTable)
	}
	return ddl.FromMeta(s, t), nil
}

// NewTable returns the model of a new table: an integer key column.
func (a *App) NewTable() *ddl.Table {
	return &ddl.Table{
		Name:       "NEW_TABLE",
		Columns:    []ddl.Column{{Name: "ID", Type: ddl.TypeSpec{Name: "INTEGER"}, NotNull: true}},
		PrimaryKey: &ddl.Key{Columns: []string{"ID"}},
	}
}

// TablePlan is the script of the table editor. Changed tells that the
// table on the server is no longer the one the editor opened: the plan
// would be built against a stale version and must not run.
type TablePlan struct {
	Plan    ddl.Plan   `json:"plan"`
	Script  string     `json:"script"`
	Changed bool       `json:"changed"`
	Server  *ddl.Table `json:"server"` // the current server version when Changed
}

// PlanTable builds the script that turns the opened version of a table
// (orig, nil for a new table) into the edited one. The metadata are
// re-read first, so a change made elsewhere is noticed.
func (a *App) PlanTable(connID string, orig *ddl.Table, edited ddl.Table) (_ TablePlan, err error) {
	sp := a.op("table.plan", connID)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return TablePlan{}, err
	}
	s, err := a.schema(connID, true)
	if err != nil {
		return TablePlan{}, err
	}
	var out TablePlan
	if orig != nil {
		server, err := tableModel(s, orig.Name)
		if err != nil && !errors.Is(err, ErrNotTable) {
			return TablePlan{}, err
		}
		if !ddl.Same(server, orig) {
			out.Plan, out.Changed, out.Server = listed(out.Plan), true, server
			return out, nil
		}
	} else if _, ok := s.Table(edited.Name); ok {
		out.Plan.Blocked = append(out.Plan.Blocked, "таблица "+edited.Name+" уже есть")
	}
	p := ddl.Diff(orig, &edited, sess.conn.Info().Version.Major)
	p.Blocked = append(out.Plan.Blocked, p.Blocked...)
	if sess.conn.ReadOnly() {
		p.Blocked = append(p.Blocked, "подключение только для чтения")
	}
	out.Plan, out.Script = listed(p), p.Script()
	return out, nil
}

// TableRestore is how to bring back what a change that stopped half way took
// from a table. Lost names it; it is empty when nothing is gone.
type TableRestore struct {
	Plan TablePlan `json:"plan"`
	Lost []string  `json:"lost"`
}

// PlanRestore looks what a failed change of the opened version of a table
// into the edited one has dropped and not created again.
func (a *App) PlanRestore(connID string, orig, edited ddl.Table) (_ TableRestore, err error) {
	sp := a.op("table.restore", connID)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return TableRestore{}, err
	}
	s, err := a.schema(connID, true)
	if err != nil {
		return TableRestore{}, err
	}
	now, err := tableModel(s, orig.Name)
	if err != nil {
		return TableRestore{}, err
	}
	p, lost := ddl.Restore(&orig, &edited, now, sess.conn.Info().Version.Major)
	return TableRestore{Plan: TablePlan{Plan: listed(p), Script: p.Script()}, Lost: nonNil(lost)}, nil
}

// PlanDropTable returns the script that drops a table.
func (a *App) PlanDropTable(connID, name string) (TablePlan, error) {
	sess, err := a.session(connID)
	if err != nil {
		return TablePlan{}, err
	}
	p := ddl.DropTable(name)
	if sess.conn.ReadOnly() {
		p.Blocked = append(p.Blocked, "подключение только для чтения")
	}
	return TablePlan{Plan: listed(p), Script: p.Script()}, nil
}

// listed makes the empty lists of a plan empty for the interface: it reads
// their length, and nil comes to it as null.
func listed(p ddl.Plan) ddl.Plan {
	p.Statements, p.Blocked, p.Warnings = nonNil(p.Statements), nonNil(p.Blocked), nonNil(p.Warnings)
	return p
}

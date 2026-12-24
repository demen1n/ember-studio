package api

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

// metaTimeout bounds a metadata load.
const metaTimeout = time.Minute

// ExplorerItem is an object in the tree.
type ExplorerItem struct {
	Name     string `json:"name"`
	System   bool   `json:"system"`
	Inactive bool   `json:"inactive"`
	Detail   string `json:"detail"` // e.g. the table of a trigger
	// Members are the procedures and functions of a package.
	Members []ExplorerMember `json:"members,omitempty"`
}

// ExplorerMember is a routine of a package.
type ExplorerMember struct {
	Kind    string `json:"kind"` // procedure or function
	Name    string `json:"name"`
	Private bool   `json:"private"` // only in the body
}

// ExplorerGroup is a tree node such as Tables or Procedures.
type ExplorerGroup struct {
	Kind  string         `json:"kind"`
	Title string         `json:"title"`
	Items []ExplorerItem `json:"items"`
}

// Explorer is the object tree of a connection, system objects included:
// the frontend hides them unless asked.
type Explorer struct {
	Groups []ExplorerGroup `json:"groups"`
}

// Explorer returns the object tree, loading metadata on first use.
func (a *App) Explorer(connID string) (_ Explorer, err error) {
	sp := a.op("meta.explorer", connID)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return Explorer{}, err
	}
	return buildExplorer(s), nil
}

// RefreshMetadata reloads metadata from the server. EventMetaChanged tells
// everything that shows them.
func (a *App) RefreshMetadata(connID string) (err error) {
	sp := a.op("meta.refresh", connID)
	defer func() { sp.End(err, errAttrs) }()
	if _, err := a.schema(connID, true); err != nil {
		return err
	}
	a.ui.Emit(EventMetaChanged, connID)
	return nil
}

// withBodies returns the cached schema with the bodies of one object.
func (a *App) withBodies(connID, kind, name string) (_ *meta.Schema, err error) {
	sp := a.op("meta.bodies", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()

	sess, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, metaTimeout)
	defer cancel()
	s, err := sess.meta.WithBodies(ctx, meta.Kind(kind), name)
	return s, userErr(err)
}

// schema returns the cached schema of a connection.
func (a *App) schema(connID string, reload bool) (_ *meta.Schema, err error) {
	sp := a.op("meta.schema", connID, "reload", reload)
	defer func() { sp.End(err, errAttrs) }()

	sess, err := a.session(connID)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, metaTimeout)
	defer cancel()

	read := sess.meta.Schema
	if reload {
		read = sess.meta.Reload
	}
	s, err := read(ctx)
	return s, userErr(err)
}

// readOnly runs read in a read-only transaction of its own, again from the
// beginning if the connection is lost on the way.
func (a *App) readOnly(connID string, read func(context.Context, *sql.Tx, *session) error) error {
	sess, err := a.session(connID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(a.ctx, metaTimeout)
	defer cancel()
	again := false
	err = sess.conn.Read(ctx, func(tx *sql.Tx) error {
		if again {
			a.log.Warn("connection lost", "conn", connID, "where", "read", "again", true)
		}
		again = true
		return read(ctx, tx, sess)
	})
	return userErr(err)
}

func buildExplorer(s *meta.Schema) Explorer {
	g := func(kind meta.Kind, title string, items []ExplorerItem) ExplorerGroup {
		return ExplorerGroup{Kind: string(kind), Title: title, Items: items}
	}
	return Explorer{Groups: []ExplorerGroup{
		g(meta.KindTable, "Таблицы", items(s.Tables, func(t *meta.Table) ExplorerItem {
			return ExplorerItem{Name: t.Name, System: t.System, Detail: tableKind(t.Kind)}
		})),
		g(meta.KindView, "Представления", items(s.Views, func(v *meta.View) ExplorerItem {
			return ExplorerItem{Name: v.Name, System: v.System}
		})),
		g(meta.KindProcedure, "Процедуры", items(s.Procedures, func(p *meta.Procedure) ExplorerItem {
			return ExplorerItem{Name: p.Name, System: p.System}
		})),
		g(meta.KindFunction, "Функции", items(s.Functions, func(f *meta.Function) ExplorerItem {
			detail := ""
			if f.IsUDF() {
				detail = "UDF"
			}
			return ExplorerItem{Name: f.Name, System: f.System, Detail: detail}
		})),
		g(meta.KindPackage, "Пакеты", items(s.Packages, func(p *meta.Package) ExplorerItem {
			return ExplorerItem{Name: p.Name, System: p.System, Members: packageMembers(p)}
		})),
		g(meta.KindTrigger, "Триггеры", items(s.Triggers, func(t *meta.Trigger) ExplorerItem {
			detail := t.Table
			if detail == "" {
				detail = strings.ToLower(t.Type.SQL())
			}
			return ExplorerItem{Name: t.Name, System: t.System, Inactive: t.Inactive, Detail: detail}
		})),
		g(meta.KindGenerator, "Генераторы", items(s.Generators, func(x *meta.Generator) ExplorerItem {
			return ExplorerItem{Name: x.Name, System: x.System}
		})),
		g(meta.KindException, "Исключения", items(s.Exceptions, func(e *meta.Exception) ExplorerItem {
			return ExplorerItem{Name: e.Name, System: e.System}
		})),
		g(meta.KindDomain, "Домены", items(s.Domains, func(d *meta.Domain) ExplorerItem {
			return ExplorerItem{Name: d.Name, System: d.System}
		})),
		g(meta.KindRole, "Роли", items(s.Roles, func(r *meta.Role) ExplorerItem {
			return ExplorerItem{Name: r.Name, System: r.System}
		})),
		g(meta.KindIndex, "Индексы", items(s.Indices, func(ix *meta.Index) ExplorerItem {
			return ExplorerItem{Name: ix.Name, System: ix.System, Inactive: ix.Inactive, Detail: ix.Table}
		})),
	}}
}

func items[T any](list []*T, item func(*T) ExplorerItem) []ExplorerItem {
	out := make([]ExplorerItem, 0, len(list))
	for _, x := range list {
		out = append(out, item(x))
	}
	return out
}

func tableKind(k meta.TableKind) string {
	switch k {
	case meta.TableGTTPreserve, meta.TableGTTDelete:
		return "GTT"
	case meta.TableExternal:
		return "external"
	default:
		return ""
	}
}

// ObjectDDL returns the CREATE script of an object.
func (a *App) ObjectDDL(connID, kind, name string) (_ string, err error) {
	sp := a.op("meta.ddl", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.withBodies(connID, kind, name)
	if err != nil {
		return "", err
	}
	stmts, err := s.CreateScript(meta.Kind(kind), name)
	if err != nil {
		return "", err
	}
	return meta.Render(stmts), nil
}

// DropDDL returns the DROP script of an object.
func (a *App) DropDDL(connID, kind, name string) (string, error) {
	s, err := a.schema(connID, false)
	if err != nil {
		return "", err
	}
	stmts, err := s.DropScript(meta.Kind(kind), name)
	if err != nil {
		return "", err
	}
	return meta.Render(stmts), nil
}

// SelectQuery returns the query that opens the data of a table or view.
func (a *App) SelectQuery(name string) string {
	return "SELECT * FROM " + fbtypes.QuoteIdent(name)
}

func packageMembers(p *meta.Package) []ExplorerMember {
	out := make([]ExplorerMember, 0, len(p.Procedures)+len(p.Functions))
	for _, x := range p.Procedures {
		out = append(out, ExplorerMember{Kind: string(meta.KindProcedure), Name: x.Name, Private: x.Private})
	}
	for _, x := range p.Functions {
		out = append(out, ExplorerMember{Kind: string(meta.KindFunction), Name: x.Name, Private: x.Private})
	}
	return out
}

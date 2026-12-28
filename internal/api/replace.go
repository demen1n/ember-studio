package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// ReplacedRoutine returns the object that a compile of r would replace
// though it is not the one open in the editor: a new object, or one renamed
// in its text, may take a name that is in use. nil if there is none. The
// server is asked, not the metadata cache.
func (a *App) ReplacedRoutine(connID string, r meta.Routine) (_ *meta.Routine, err error) {
	sp := a.op("routine.replaced", connID, "kind", r.Kind)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	stmts, _, _, err := compileStatements(&r)
	if err != nil {
		return nil, err
	}
	for _, st := range stmts { // the body of a package may name another one
		kind, name, ok := replacedName(st)
		if !ok || kind == r.Kind && name == r.Name {
			continue
		}
		found, err := a.serverRoutine(sess, connID, kind, name)
		if err != nil || found != nil {
			return found, err
		}
	}
	return nil, nil //nolint:nilnil // nothing is replaced
}

// serverRoutine reads an object as it is on the server now; nil if it does
// not exist. The cache is reloaded when it holds something else.
func (a *App) serverRoutine(sess *session, connID string, kind meta.Kind, name string) (*meta.Routine, error) {
	var now string
	err := a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, _ *session) (err error) {
		now, err = meta.Stamp(ctx, tx, kind, name)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read the server version: %w", err)
	}
	if now == "" {
		return nil, nil //nolint:nilnil // no such object
	}
	if r, err := a.OpenRoutine(connID, string(kind), name); err == nil && r.Stamp == now {
		return r, nil
	}
	a.reloadMeta(sess)
	r, err := a.OpenRoutine(connID, string(kind), name)
	if errors.Is(err, meta.ErrNotFound) {
		return nil, nil //nolint:nilnil // a table with the name of a view: the server refuses it
	}
	return r, err
}

// replacedName is the object that a statement replaces if it exists. A
// plain CREATE replaces nothing: the server refuses a name in use.
func replacedName(sql string) (meta.Kind, string, bool) {
	toks := significant(sql)
	if len(toks) > 1 && toks[0].Is("CREATE") && !toks[1].Is("OR") {
		return "", "", false
	}
	return createdObject(toks)
}

// createdName finds the object name of CREATE [OR ALTER] PROCEDURE X,
// RECREATE FUNCTION X, ALTER PACKAGE [BODY] X, CREATE VIEW X and the like.
func createdName(sql string) (string, bool) {
	_, name, ok := createdObject(significant(sql))
	return name, ok
}

var routineWords = []struct {
	word string
	kind meta.Kind
}{
	{"PROCEDURE", meta.KindProcedure},
	{"FUNCTION", meta.KindFunction},
	{"PACKAGE", meta.KindPackage},
	{"TRIGGER", meta.KindTrigger},
	{"VIEW", meta.KindView},
}

func createdObject(toks []sqlparse.Token) (meta.Kind, string, bool) {
	for i, t := range toks {
		for _, w := range routineWords {
			if !t.Is(w.word) {
				continue
			}
			if i+1 < len(toks) && toks[i+1].Is("BODY") {
				i++
			}
			if i+1 >= len(toks) {
				return "", "", false
			}
			name, ok := toks[i+1].Name()
			return w.kind, name, ok
		}
	}
	return "", "", false
}

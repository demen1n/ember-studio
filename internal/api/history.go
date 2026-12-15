package api

import (
	"context"
	"database/sql"

	"github.com/demen1n/ember-studio/internal/history"
	"github.com/demen1n/ember-studio/internal/meta"
)

// ObjectHistory is the version history of a routine, package or trigger.
type ObjectHistory struct {
	// Available is false when the database has no history table.
	Available bool              `json:"available"`
	Versions  []history.Version `json:"versions"` // the newest first
	// Current is the source on the server by part, as whole statements.
	Current []string `json:"current"`
}

// ObjectHistory lists the versions of an object that IBExpert kept in the
// database, with the current source to compare them to.
func (a *App) ObjectHistory(connID, kind, name string) (_ ObjectHistory, err error) {
	out := ObjectHistory{Versions: []history.Version{}, Current: []string{}}
	sp := a.op("history.list", connID, "kind", kind)
	defer func() { sp.Add("versions", len(out.Versions)); sp.End(err, errAttrs) }()

	s, err := a.schema(connID, false)
	if err != nil {
		return ObjectHistory{}, err
	}
	if _, ok := s.Table(history.Table); !ok {
		return out, nil
	}
	out.Available = true

	r, err := a.OpenRoutine(connID, kind, name)
	if err != nil {
		return ObjectHistory{}, err
	}
	if out.Current, err = currentSource(r); err != nil {
		return ObjectHistory{}, err
	}
	err = a.readHistory(connID, func(ctx context.Context, tx *sql.Tx, _ *session) error {
		out.Versions, err = history.List(ctx, tx, meta.Kind(kind), name)
		return err
	})
	if err != nil {
		return ObjectHistory{}, err
	}
	return out, nil
}

// VersionText returns the text of a version of the history.
func (a *App) VersionText(connID string, id int64) (out history.Text, err error) {
	sp := a.op("history.text", connID)
	defer func() { sp.Add("size", len(out.SQL)); sp.End(err, errAttrs) }()

	err = a.readHistory(connID, func(ctx context.Context, tx *sql.Tx, sess *session) error {
		out, err = history.Read(ctx, tx, id, sess.conn.Info().Charset, sess.conn.Charset())
		return err
	})
	return out, err
}

func (a *App) readHistory(connID string, read func(context.Context, *sql.Tx, *session) error) error {
	sess, err := a.session(connID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(a.ctx, metaTimeout)
	defer cancel()
	tx, err := sess.conn.BeginReadOnly(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	return read(ctx, tx, sess)
}

// currentSource returns the parts of a routine as whole statements: the
// source of a trigger gets its header.
func currentSource(r *meta.Routine) ([]string, error) {
	out := make([]string, 0, len(r.Parts))
	for _, p := range r.Parts {
		out = append(out, p.SQL)
	}
	if r.Trigger != nil && len(out) == 1 {
		head, err := meta.TriggerHeader(*r.Trigger)
		if err != nil {
			return nil, err
		}
		out[0] = head + out[0]
	}
	return out, nil
}

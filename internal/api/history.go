package api

import (
	"context"
	"database/sql"
	"slices"

	"github.com/demen1n/ember-studio/internal/history"
	"github.com/demen1n/ember-studio/internal/meta"
)

// ObjectHistory is the version history of a routine, package or trigger.
type ObjectHistory struct {
	// Available is false when the database has no history table.
	Available bool `json:"available"`
	// Error tells why the table could not be read; the versions kept on
	// this computer are listed anyway.
	Error    string            `json:"error"`
	Versions []history.Version `json:"versions"` // the newest first
	// Current is the source on the server by part, as whole statements.
	Current []string `json:"current"`
}

// ObjectHistory lists the versions of an object kept in the database and
// on this computer, with the current source to compare them to.
func (a *App) ObjectHistory(connID, kind, name string) (_ ObjectHistory, err error) {
	out := ObjectHistory{Versions: []history.Version{}, Current: []string{}}
	sp := a.op("history.list", connID, "kind", kind)
	defer func() { sp.Add("versions", len(out.Versions)); sp.End(err, errAttrs) }()

	sess, err := a.session(connID)
	if err != nil {
		return ObjectHistory{}, err
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return ObjectHistory{}, err
	}
	local, err := a.localVersions(sess, kind, name)
	if err != nil {
		return ObjectHistory{}, err
	}
	out.Versions = append(out.Versions, local...)
	_, out.Available = s.Table(history.Table)
	if !out.Available && len(local) == 0 {
		return out, nil
	}

	r, err := a.OpenRoutine(connID, kind, name)
	if err != nil {
		return ObjectHistory{}, err
	}
	if out.Current, err = currentSource(r); err != nil {
		return ObjectHistory{}, err
	}
	if !out.Available {
		return out, nil
	}
	var kept []history.Version
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, _ *session) error {
		kept, err = history.List(ctx, tx, meta.Kind(kind), name)
		return err
	})
	if err != nil {
		a.log.Warn("read the version history", append([]any{"conn", connID}, errAttrs(err)...)...)
		out.Error = sqlError(err, "", true).Message
		return out, nil
	}
	out.Versions = history.Merge(kept, local)
	return out, nil
}

// VersionText returns the text of a version of the history.
func (a *App) VersionText(connID string, id int64) (out history.Text, err error) {
	sp := a.op("history.text", connID)
	defer func() { sp.Add("size", len(out.SQL)); sp.End(err, errAttrs) }()

	if id < 0 {
		sess, err := a.session(connID)
		if err != nil {
			return history.Text{}, err
		}
		v, err := a.versions.Get(sess.view.ProfileID, int(-id))
		return history.Text{SQL: v.SQL}, err
	}
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, sess *session) error {
		out, err = history.Read(ctx, tx, id, sess.conn.Info().Charset, sess.conn.Charset())
		return err
	})
	return out, err
}

// TakeVersion returns a version as the editor of the object takes it: a
// statement that compiles over the present object, for a trigger the
// header apart from the body.
func (a *App) TakeVersion(connID, kind, name string, part int, id int64) (_ history.Source, err error) {
	text, err := a.VersionText(connID, id)
	if err != nil {
		return history.Source{}, err
	}
	r, err := a.OpenRoutine(connID, kind, name)
	if err != nil {
		return history.Source{}, err
	}
	return history.Take(r, part, text.SQL)
}

// localVersions lists the versions of an object kept on this computer, the
// newest first. Their IDs are negative.
func (a *App) localVersions(sess *session, kind, name string) ([]history.Version, error) {
	list, err := a.versions.List(sess.view.ProfileID, kind, name)
	if err != nil {
		return nil, err
	}
	out := make([]history.Version, 0, len(list))
	for _, v := range slices.Backward(list) {
		out = append(out, history.Version{
			ID: -int64(v.ID), Time: v.Time.Local().Format(history.TimeFormat), User: v.User,
			Part: v.Part, Size: int64(len(v.SQL)), Local: true,
		})
	}
	return out, nil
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

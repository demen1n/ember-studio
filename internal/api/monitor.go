package api

import (
	"context"
	"database/sql"

	"github.com/demen1n/ember-studio/internal/monitor"
)

// Monitor takes a snapshot of the monitoring tables of a database.
func (a *App) Monitor(connID string) (out monitor.Snapshot, err error) {
	sp := a.op("monitor.read", connID)
	defer func() {
		sp.Add("attachments", len(out.Attachments), "statements", len(out.Statements))
		sp.End(err, errAttrs)
	}()
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, sess *session) error {
		out, err = monitor.Read(ctx, tx, sess.conn.Charset())
		return err
	})
	return out, err
}

// MonitorStatement returns the whole text of a statement of another
// connection, with its plan.
func (a *App) MonitorStatement(connID string, id int64) (out monitor.StatementText, err error) {
	sp := a.op("monitor.text", connID)
	defer func() { sp.End(err, errAttrs) }()
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, sess *session) error {
		out, err = monitor.ReadText(ctx, tx, id, sess.conn.Charset(), sess.conn.Info().Version)
		return err
	})
	return out, err
}

// DisconnectAttachment closes another connection to the database. The
// connections of this program are refused: their tabs would lose their
// transactions.
func (a *App) DisconnectAttachment(connID string, id int64) (err error) {
	sp := a.op("monitor.disconnect", connID)
	defer func() { sp.End(err, errAttrs) }()
	snapshot, err := a.Monitor(connID)
	if err != nil {
		return err
	}
	for _, at := range snapshot.Attachments {
		if at.ID == id && at.Own {
			return monitor.ErrOwn
		}
	}
	return a.stopOther(connID, id, monitor.Disconnect)
}

// CancelStatement stops a running statement of any connection.
func (a *App) CancelStatement(connID string, id int64) (err error) {
	sp := a.op("monitor.cancel", connID)
	defer func() { sp.End(err, errAttrs) }()
	return a.stopOther(connID, id, monitor.Cancel)
}

func (a *App) stopOther(connID string, id int64, stop func(context.Context, monitor.Execer, int64) error) error {
	sess, err := a.session(connID)
	if err != nil {
		return err
	}
	if sess.conn.ReadOnly() {
		return ErrReadOnlyProfile
	}
	ctx, cancel := context.WithTimeout(a.ctx, metaTimeout)
	defer cancel()
	att, err := sess.conn.Attach(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = att.Close() }()
	tx, err := att.BeginDDL(ctx)
	if err != nil {
		return err
	}
	if err := stop(ctx, tx, id); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

package api

import (
	"maps"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/query"
)

const (
	// beatEvery is how often idle connections are used: firewalls forget
	// silent ones after some minutes.
	beatEvery = time.Minute
	// retryEvery is how often a lost connection is tried again.
	retryEvery = 15 * time.Second
	// endIdleAfter is when Settings.EndIdleTx ends an unused transaction.
	endIdleAfter = 10 * time.Minute
)

// ConnState tells whether the server of a connection answers.
type ConnState struct {
	ConnID string `json:"connId"`
	Online bool   `json:"online"`
}

// TxLost tells that the transaction of an editor ended with its connection.
type TxLost struct {
	ConnID string `json:"connId"`
	DocID  string `json:"docId"`
	Dirty  bool   `json:"dirty"` // it had changes, and they are gone
	// Unknown is set when the changes may be in the database after all: the
	// connection was lost during the COMMIT.
	Unknown bool `json:"unknown"`
}

// TxChanged tells that a query of an editor changed data: until then its
// transaction was taken for one without changes.
type TxChanged struct {
	ConnID string `json:"connId"`
	DocID  string `json:"docId"`
}

// TxIdle tells that the transaction of an editor, without changes, was ended
// because nobody used it.
type TxIdle struct {
	ConnID string `json:"connId"`
	DocID  string `json:"docId"`
}

// keepAlive keeps the connections of a session in use until it closes, and
// connects again after a loss.
func (a *App) keepAlive(s *session) {
	defer a.logPanic("keepalive")
	timer := time.NewTimer(a.beat)
	defer timer.Stop()
	var down time.Time // since when the server does not answer; zero while it does
	for {
		select {
		case <-s.beatCtx.Done():
			return
		case <-s.check:
			down = a.probe(s, down)
		case <-timer.C:
			down = a.beatOnce(s, down)
		}
		if down.IsZero() {
			timer.Reset(a.beat)
		} else {
			timer.Reset(a.retry)
		}
	}
}

// beatOnce uses every idle connection once. down is as in keepAlive.
func (a *App) beatOnce(s *session, down time.Time) time.Time {
	lost := false
	for pool, c := range map[string]*fb.Conn{"idle": s.conn, "metadata": s.bg} {
		if err := c.PingIdle(s.beatCtx); err != nil && s.beatCtx.Err() == nil {
			lost = true
			a.log.Warn("connection lost", "conn", s.view.ID, "where", pool, "kind", fb.LostKind(err))
		}
	}
	if lost || !down.IsZero() {
		down = a.probe(s, down)
	}
	if down.IsZero() && s.meta.Stale() {
		a.reloadMeta(s) // the reload after a change did not reach the server
	}
	endIdle := a.endIdleTx()
	for id, d := range s.openDocs() {
		if endIdle && d.EndIdle(a.endIdle) {
			a.log.Info("idle transaction ended", "conn", s.view.ID)
			a.ui.Emit(EventTxIdle, TxIdle{ConnID: s.view.ID, DocID: id})
			continue
		}
		d.KeepAlive(s.beatCtx) // a loss comes back through txLost
	}
	for _, d := range s.openDebugs() {
		d.KeepAlive(s.beatCtx)
	}
	return down
}

// endIdleTx reads the setting anew each time: it may change meanwhile.
func (a *App) endIdleTx() bool {
	st, err := a.settings.Load()
	return err == nil && st.EndIdleTx
}

// probe checks that the server answers and tells the frontend of a change.
func (a *App) probe(s *session, down time.Time) time.Time {
	err := s.conn.Ping(s.beatCtx)
	switch {
	case s.beatCtx.Err() != nil:
		return down
	case err == nil && !down.IsZero():
		a.log.Info("connection restored", "conn", s.view.ID, "after", time.Since(down))
		a.ui.Emit(EventConnState, ConnState{ConnID: s.view.ID, Online: true})
		return time.Time{}
	case err != nil && down.IsZero():
		a.log.Warn("server unreachable", append([]any{"conn", s.view.ID}, errAttrs(err)...)...)
		a.ui.Emit(EventConnState, ConnState{ConnID: s.view.ID})
		return time.Now()
	default:
		return down
	}
}

// txLost logs the loss of an editor transaction, tells the frontend and has
// the server checked.
func (a *App) txLost(s *session, editor string, l query.Lost) {
	a.log.Warn("connection lost", "conn", s.view.ID, "where", "editor",
		"idle", l.Idle.Round(time.Second), "dirty", l.Dirty, "commitUnknown", l.Unknown, "kind", fb.LostKind(l.Err))
	a.ui.Emit(EventTxLost, TxLost{ConnID: s.view.ID, DocID: editor, Dirty: l.Dirty, Unknown: l.Unknown})
	select {
	case s.check <- struct{}{}:
	default: // asked already
	}
}

// openDocs returns the editors of the session by ID.
func (s *session) openDocs() map[string]*query.Doc {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.docs)
}

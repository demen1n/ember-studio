package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/demen1n/ember-studio/internal/complete"
	"github.com/demen1n/ember-studio/internal/config"
	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/query"
	"github.com/demen1n/ember-studio/internal/stepper"
)

const (
	connectTimeout = 15 * time.Second
	// stopWait is how long closing waits for the server to stop what runs.
	stopWait = 3 * time.Second
)

// ErrUnknownConnection is returned for a connection ID that is not open.
var ErrUnknownConnection = errors.New("unknown connection")

var errConnectCanceled = errors.New("подключение отменено")

// ServerInfo is what "test connection" shows.
type ServerInfo struct {
	Version string `json:"version"`
	ODS     string `json:"ods"`
	Charset string `json:"charset"`
	// Cipher of the connection, e.g. ChaCha64; empty when it is not encrypted.
	Cipher string `json:"cipher"`
}

// Connection is an open connection as the frontend sees it.
type Connection struct {
	ID        string     `json:"id"`
	ProfileID string     `json:"profileId"`
	Name      string     `json:"name"`
	Env       string     `json:"env"`
	ReadOnly  bool       `json:"readOnly"`
	Server    ServerInfo `json:"server"`
	// TxMode describes data transactions, e.g. "SNAPSHOT NO WAIT".
	TxMode string `json:"txMode"`
}

type session struct {
	conn   *fb.Conn
	bg     *fb.Conn // of the metadata cache: see fb.Conn.Background
	meta   *meta.Cache
	view   Connection
	seq    uint64 // opening order
	ctx    context.Context
	cancel context.CancelFunc

	beatCtx  context.Context // of keepAlive, ends first
	stopBeat context.CancelFunc
	check    chan struct{}                 // asks keepAlive to look now
	onLost   func(id string, l query.Lost) // of an editor transaction
	// onChanged tells that a query of an editor changed data.
	onChanged func(id string)

	mu       sync.Mutex
	docs     map[string]*query.Doc       // editor transactions by editor ID
	debugs   map[string]*stepper.Session // by tab ID
	index    *complete.Index             // completion index of indexOf
	indexOf  *meta.Schema
	runs     map[string]context.CancelFunc // running scripts and loads by run ID
	imports  map[string]*importReport      // failed rows of finished loads
	scriptOf keptSchema                    // of the last script compared
	picked   map[string]string             // paths of files for BLOBs by token
}

// doc returns the execution state of an editor, creating it, and the key
// of the query tab. docID is "<editor>" or "<editor>/<tab>": the
// transaction belongs to the editor, the result to the tab.
func (s *session) doc(docID string) (*query.Doc, string) {
	editor, tab, _ := strings.Cut(docID, "/")
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.docs[editor]
	if !ok {
		d = query.NewDoc(s.ctx, s.conn)
		d.OnLost(func(l query.Lost) { s.onLost(editor, l) })
		d.OnChanged(func() { s.onChanged(editor) })
		s.docs[editor] = d
	}
	return d, tab
}

// close stops everything that runs, rolls back the tab transactions and closes
// the connection. What the server does not stop within stopWait loses its
// socket; dropped counts such attachments.
func (s *session) close() (dropped int, err error) {
	s.stopBeat() // it may hold an editor waiting for a silent server
	s.mu.Lock()
	docs := s.docs
	s.docs = map[string]*query.Doc{}
	debugs := s.debugs
	s.debugs = map[string]*stepper.Session{}
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), stopWait)
	defer cancel()
	s.cancel() // first: a transaction ends only after its statement
	for _, d := range docs {
		go func() {
			var err error // the connection goes anyway
			defer diag.Recover(&err)
			err = d.Close()
		}()
	}
	for _, d := range debugs {
		go func() {
			var err error
			defer diag.Recover(&err)
			err = d.Abort(stopWait)
		}()
	}
	s.meta.Close()
	n1, err1 := s.bg.Shutdown(ctx)
	n2, err2 := s.conn.Shutdown(ctx)
	return n1 + n2, errors.Join(err1, err2)
}

// TestConnection connects with the form values, reads the server info and
// disconnects. An empty password falls back to the saved one.
func (a *App) TestConnection(in ProfileInput) (_ ServerInfo, err error) {
	sp := a.op("conn.test", "")
	defer func() { sp.End(err, errAttrs) }()
	p := fromProfile(in.Profile)
	p.Normalize()
	if err := p.Validate(); err != nil {
		return ServerInfo{}, err
	}

	pw, err := a.password(p.ID, in.Password)
	if err != nil {
		return ServerInfo{}, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, connectTimeout)
	defer cancel()

	conn, err := fb.Open(ctx, params(p, pw))
	if err != nil {
		return ServerInfo{}, err
	}
	defer conn.Close() //nolint:errcheck // the test result is already known

	return serverInfo(conn.Info()), nil
}

// Connect opens a connection for the profile. An empty password falls back to
// the saved one. Several connections, even to one profile, can be open.
func (a *App) Connect(profileID, password string) (_ Connection, err error) {
	sp := a.op("conn.open", "", "profile", profileID)
	defer func() { sp.End(err, errAttrs) }()

	a.mu.Lock()
	a.seq++
	seq := a.seq
	a.mu.Unlock()

	s, charset, err := a.open(profileID, password, seq)
	if err != nil {
		return Connection{}, err
	}
	a.mu.Lock()
	a.conns[s.view.ID] = s
	a.mu.Unlock()
	go a.keepAlive(s)

	logOpened(sp, s.view, charset)
	return s.view, nil
}

// Reconnect replaces an open connection with a new one to the same profile
// under the same ID, so the tabs of the connection stay. Its transactions
// are rolled back and its running statements stopped. An empty password
// falls back to the saved one.
func (a *App) Reconnect(connID, password string) (_ Connection, err error) {
	sp := a.op("conn.reopen", connID)
	defer func() { sp.End(err, errAttrs) }()

	old, err := a.session(connID)
	if err != nil {
		return Connection{}, err
	}
	s, charset, err := a.open(old.view.ProfileID, password, old.seq)
	if err != nil {
		return Connection{}, err
	}

	a.mu.Lock()
	_, open := a.conns[connID]
	if open {
		a.conns[connID] = s
	}
	a.mu.Unlock()
	if !open { // disconnected meanwhile
		_, _ = s.close()
		return Connection{}, fmt.Errorf("%w: %s", ErrUnknownConnection, connID)
	}

	go a.keepAlive(s)

	dropped, err := old.close()
	sp.Add("dropped", dropped)
	if err != nil {
		a.log.Warn("close replaced connection", append([]any{"conn", connID}, errAttrs(err)...)...)
	}
	logOpened(sp, s.view, charset)
	return s.view, nil
}

// open connects to the profile and makes a session numbered seq; the
// caller registers it. It also returns the connection character set.
// CancelConnect(profileID) stops it.
func (a *App) open(profileID, password string, seq uint64) (*session, string, error) {
	p, err := a.profiles.Get(profileID)
	if err != nil {
		return nil, "", err
	}
	pw, err := a.password(profileID, password)
	if err != nil {
		return nil, "", err
	}

	ctx, cancel := context.WithTimeout(a.ctx, connectTimeout)
	defer cancel()
	defer a.connecting(profileID, cancel)()
	prm := params(p, pw)
	conn, err := fb.Open(ctx, prm)
	if errors.Is(ctx.Err(), context.Canceled) {
		if err == nil {
			_ = conn.Close()
		}
		return nil, "", errConnectCanceled
	}
	if err != nil {
		return nil, "", err
	}
	bg, err := conn.Background()
	if err != nil {
		_ = conn.Close()
		return nil, "", err
	}

	id := "c" + strconv.FormatUint(seq, 10)
	view := Connection{
		ID:        id,
		ProfileID: p.ID,
		Name:      p.Name,
		Env:       string(p.Env),
		ReadOnly:  p.ReadOnly,
		Server:    serverInfo(conn.Info()),
		TxMode:    conn.TxMode().String(),
	}
	sctx, scancel := context.WithCancel(a.ctx)
	bctx, bcancel := context.WithCancel(sctx)
	s := &session{
		conn: conn, bg: bg, meta: meta.NewCache(bg, a.log.With("conn", id)), view: view, seq: seq,
		ctx: sctx, cancel: scancel, docs: map[string]*query.Doc{}, debugs: map[string]*stepper.Session{},
		beatCtx: bctx, stopBeat: bcancel, check: make(chan struct{}, 1),
	}
	s.onLost = func(editor string, l query.Lost) { a.txLost(s, editor, l) }
	s.onChanged = func(editor string) {
		a.ui.Emit(EventTxChanged, TxChanged{ConnID: s.view.ID, DocID: editor})
	}
	return s, prm.Charset, nil
}

// connecting registers a connection being opened for CancelConnect; the
// returned function takes it out.
func (a *App) connecting(profileID string, cancel context.CancelFunc) func() {
	key := connectKey(profileID)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.running[key] = cancel
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.running, key)
	}
}

func connectKey(profileID string) string { return "connect/" + profileID }

// CancelConnect stops opening a connection to the profile; Connect or
// Reconnect returns the error.
func (a *App) CancelConnect(profileID string) {
	a.cancelRun(connectKey(profileID))
}

func logOpened(sp *diag.Span, v Connection, charset string) {
	sp.Add("conn", v.ID, "env", v.Env, "readOnly", v.ReadOnly, "server", v.Server.Version,
		"ods", v.Server.ODS, "charset", charset, "tx", v.TxMode, "cipher", v.Server.Cipher)
}

// session returns the open connection with the given ID.
func (a *App) session(connID string) (*session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	s, ok := a.conns[connID]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownConnection, connID)
	}
	return s, nil
}

// Disconnect closes an open connection. Its running statements are stopped.
func (a *App) Disconnect(connID string) (err error) {
	sp := a.op("conn.close", connID)
	defer func() { sp.End(err, errAttrs) }()
	a.mu.Lock()
	s, ok := a.conns[connID]
	delete(a.conns, connID)
	a.mu.Unlock()

	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownConnection, connID)
	}
	dropped, err := s.close()
	sp.Add("dropped", dropped)
	return err
}

// Connections returns the open connections, oldest first.
func (a *App) Connections() []Connection {
	a.mu.Lock()
	defer a.mu.Unlock()

	sessions := slices.Collect(maps.Values(a.conns))
	slices.SortFunc(sessions, func(x, y *session) int { return cmp.Compare(x.seq, y.seq) })

	out := make([]Connection, 0, len(sessions))
	for _, s := range sessions {
		out = append(out, s.view)
	}
	return out
}

func (a *App) closeAll() {
	a.mu.Lock()
	conns := a.conns
	a.conns = make(map[string]*session)
	a.mu.Unlock()

	var wg sync.WaitGroup // together: each may wait for its server
	for id, s := range conns {
		wg.Go(func() {
			defer a.logPanic("close connection")
			dropped, err := s.close()
			if err != nil {
				a.log.Warn("close connection", append([]any{"conn", id}, errAttrs(err)...)...)
			}
			if dropped > 0 {
				a.log.Warn("statements not stopped by the server", "conn", id, "dropped", dropped)
			}
		})
	}
	wg.Wait()
}

func params(p config.Profile, password string) fb.Params {
	return fb.Params{
		Host:         p.Host,
		Port:         p.Port,
		Database:     p.Database,
		User:         p.User,
		Password:     password,
		Role:         p.Role,
		Charset:      p.Charset,
		ReadOnly:     p.ReadOnly,
		RequireCrypt: p.RequireCrypt,
		Tx: fb.TxMode{
			Isolation:   fb.Isolation(p.Tx.Isolation),
			NoWait:      p.Tx.NoWait,
			LockTimeout: time.Duration(p.Tx.LockTimeout) * time.Second,
		},
		DDLLockTimeout: time.Duration(p.Tx.DDLLockTimeout) * time.Second,
	}
}

func serverInfo(i fb.ServerInfo) ServerInfo {
	return ServerInfo{Version: i.Version.String(), ODS: i.ODS, Charset: i.Charset, Cipher: i.Cipher}
}

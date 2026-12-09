package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/demen1n/fbstudio/internal/config"
	"github.com/demen1n/fbstudio/internal/fb"
	"github.com/demen1n/fbstudio/internal/meta"
)

const connectTimeout = 15 * time.Second

// ErrUnknownConnection is returned for a connection ID that is not open.
var ErrUnknownConnection = errors.New("unknown connection")

// ServerInfo is what "test connection" shows.
type ServerInfo struct {
	Version string `json:"version"`
	ODS     string `json:"ods"`
	Charset string `json:"charset"`
}

// Connection is an open connection as the frontend sees it.
type Connection struct {
	ID        string     `json:"id"`
	ProfileID string     `json:"profileId"`
	Name      string     `json:"name"`
	Env       string     `json:"env"`
	ReadOnly  bool       `json:"readOnly"`
	Server    ServerInfo `json:"server"`
}

type session struct {
	conn *fb.Conn
	meta *meta.Cache
	view Connection
	seq  uint64 // opening order
}

// TestConnection connects with the form values, reads the server info and
// disconnects. An empty password falls back to the saved one.
func (a *App) TestConnection(in ProfileInput) (ServerInfo, error) {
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
func (a *App) Connect(profileID, password string) (Connection, error) {
	p, err := a.profiles.Get(profileID)
	if err != nil {
		return Connection{}, err
	}

	pw, err := a.password(profileID, password)
	if err != nil {
		return Connection{}, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, connectTimeout)
	defer cancel()

	prm := params(p, pw)
	conn, err := fb.Open(ctx, prm)
	if err != nil {
		a.log.Warn("connect failed", "profile", p.Name, "params", prm, "err", err)
		return Connection{}, err
	}

	a.mu.Lock()
	a.seq++
	seq := a.seq
	a.mu.Unlock()

	view := Connection{
		ID:        "c" + strconv.FormatUint(seq, 10),
		ProfileID: p.ID,
		Name:      p.Name,
		Env:       string(p.Env),
		ReadOnly:  p.ReadOnly,
		Server:    serverInfo(conn.Info()),
	}

	a.mu.Lock()
	a.conns[view.ID] = &session{conn: conn, meta: meta.NewCache(conn), view: view, seq: seq}
	a.mu.Unlock()

	a.log.Info("connected", "profile", p.Name, "params", prm, "server", view.Server.Version)
	return view, nil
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

// Disconnect closes an open connection.
func (a *App) Disconnect(connID string) error {
	a.mu.Lock()
	s, ok := a.conns[connID]
	delete(a.conns, connID)
	a.mu.Unlock()

	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownConnection, connID)
	}
	return s.conn.Close()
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

	for id, s := range conns {
		if err := s.conn.Close(); err != nil {
			a.log.Warn("close connection", "conn", id, "err", err)
		}
	}
}

func params(p config.Profile, password string) fb.Params {
	return fb.Params{
		Host:     p.Host,
		Port:     p.Port,
		Database: p.Database,
		User:     p.User,
		Password: password,
		Role:     p.Role,
		Charset:  p.Charset,
		ReadOnly: p.ReadOnly,
	}
}

func serverInfo(i fb.ServerInfo) ServerInfo {
	return ServerInfo{Version: i.Version.String(), ODS: i.ODS, Charset: i.Charset}
}

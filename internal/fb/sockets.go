package fb

import (
	"context"
	"errors"
	"net"
	"sync"
)

var errShutdown = errors.New("the connection is closed")

// sockets are the open network connections of a pool. database/sql cannot
// interrupt a statement that the server does not end on a cancel, or when
// it does not answer at all: only its socket can be closed.
type sockets struct {
	mu   sync.Mutex
	gone *sync.Cond // a socket was closed
	open map[*socket]struct{}
	shut bool // no new ones
	cut  int  // closed by drop
}

type socket struct {
	net.Conn
	of *sockets
}

func newSockets() *sockets {
	s := &sockets{open: map[*socket]struct{}{}}
	s.gone = sync.NewCond(&s.mu)
	return s
}

func (s *sockets) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, network, addr)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.shut {
		_ = conn.Close()
		return nil, errShutdown
	}
	sock := &socket{Conn: conn, of: s}
	s.open[sock] = struct{}{}
	return sock, nil
}

// Close closes the socket; whoever reads from it gets an error.
func (c *socket) Close() error {
	c.of.mu.Lock()
	delete(c.of.open, c)
	c.of.gone.Broadcast()
	c.of.mu.Unlock()
	return c.Conn.Close()
}

// drop closes all sockets and lets no new ones open.
func (s *sockets) drop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shut = true
	s.cut += len(s.open)
	for c := range s.open {
		_ = c.Conn.Close()
	}
	clear(s.open)
	s.gone.Broadcast()
}

// wait returns when no socket is open, with the number of dropped ones.
func (s *sockets) wait() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	for len(s.open) > 0 {
		s.gone.Wait()
	}
	return s.cut
}

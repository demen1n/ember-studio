package fbtest

import (
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
)

// CutProxy forwards TCP connections to a server and breaks them on demand:
// a network that loses connections.
type CutProxy struct {
	Addr string // host:port to connect to instead of the server
	// Sent counts the bytes passed from the server to clients.
	Sent atomic.Int64
	// Reset makes a cut a TCP reset instead of an orderly close.
	Reset atomic.Bool
	// Refuse, while set, drops new connections: the server is out of reach.
	Refuse atomic.Bool

	mu    sync.Mutex
	left  int64 // bytes until the cut; -1 for no cut
	pairs map[net.Conn]net.Conn
}

// NewCutProxy starts a proxy to addr; it stops with the test.
func NewCutProxy(t testing.TB, addr string) *CutProxy {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	p := &CutProxy{Addr: ln.Addr().String(), left: -1, pairs: map[net.Conn]net.Conn{}}

	var wg sync.WaitGroup
	t.Cleanup(func() {
		_ = ln.Close()
		p.Cut()
		wg.Wait()
	})
	wg.Go(func() {
		for {
			client, err := ln.Accept()
			if err != nil {
				return
			}
			if p.Refuse.Load() {
				_ = client.Close()
				continue
			}
			server, err := net.Dial("tcp", addr)
			if err != nil {
				_ = client.Close()
				continue
			}
			p.mu.Lock()
			p.pairs[client] = server
			p.mu.Unlock()
			wg.Go(func() { p.pipe(server, client, false) })
			wg.Go(func() { p.pipe(client, server, true) })
		}
	})
	return p
}

// Through returns params that reach the server of p through a new proxy.
func Through(t testing.TB, p fb.Params) (fb.Params, *CutProxy) {
	t.Helper()
	proxy := NewCutProxy(t, p.Addr())
	host, port, err := net.SplitHostPort(proxy.Addr)
	require.NoError(t, err)
	p.Host = host
	p.Port, err = strconv.Atoi(port)
	require.NoError(t, err)
	return p, proxy
}

// WaitQuiet waits until the server has sent nothing for a while: work in the
// background, such as a metadata load, is over.
func (p *CutProxy) WaitQuiet(t testing.TB) {
	t.Helper()
	const quiet = 300 * time.Millisecond
	sent, since := p.Sent.Load(), time.Now()
	for deadline := time.Now().Add(30 * time.Second); time.Since(since) < quiet; time.Sleep(10 * time.Millisecond) {
		require.True(t, time.Now().Before(deadline), "the connection does not get quiet")
		if now := p.Sent.Load(); now != sent {
			sent, since = now, time.Now()
		}
	}
}

// CutAfter breaks the connection that receives the n-th byte from now on,
// after that byte. Connections made later are not affected.
func (p *CutProxy) CutAfter(n int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.left = n
}

// Cut breaks all open connections now and cancels a pending CutAfter.
func (p *CutProxy) Cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.left = -1
	for client := range p.pairs {
		p.drop(client)
	}
}

// drop closes both ends of a connection. Callers hold p.mu.
func (p *CutProxy) drop(client net.Conn) {
	server, ok := p.pairs[client]
	if !ok {
		return
	}
	delete(p.pairs, client)
	if tcp, ok := client.(*net.TCPConn); ok && p.Reset.Load() {
		_ = tcp.SetLinger(0)
	}
	_ = client.Close()
	_ = server.Close()
}

func (p *CutProxy) pipe(dst, src net.Conn, fromServer bool) {
	client := src
	if fromServer {
		client = dst
	}
	defer func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.drop(client)
	}()

	buf := make([]byte, 64<<10)
	for {
		n, err := src.Read(buf)
		if err != nil {
			return
		}
		cut := false
		if fromServer {
			n, cut = p.take(n)
			p.Sent.Add(int64(n))
		}
		if _, err := dst.Write(buf[:n]); err != nil || cut {
			return
		}
	}
}

// take counts n bytes against the pending cut and returns how many pass.
func (p *CutProxy) take(n int) (pass int, cut bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.left < 0 {
		return n, false
	}
	if int64(n) < p.left {
		p.left -= int64(n)
		return n, false
	}
	pass, p.left = int(p.left), -1
	return pass, true
}

package fbtest

import (
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// SlowProxy forwards TCP connections to a server and delivers every chunk
// of data in either direction after a delay: a network with a round trip
// of twice the delay and unlimited bandwidth.
type SlowProxy struct {
	Addr string // host:port to connect to instead of the server
	// Requests counts the chunks read from clients: roughly the round trips.
	// TCP may join packets sent in a row, so it varies from run to run: log
	// it, but compare Sent.
	Requests atomic.Int64
	Sent     atomic.Int64 // bytes sent by clients
	Received atomic.Int64 // bytes sent by the server
	// Mute, while set, drops what the server sends: a server that does not
	// answer, as one in a lock wait that ignores a cancel.
	Mute atomic.Bool
}

// NewSlowProxy starts a proxy to addr; it stops with the test.
func NewSlowProxy(t testing.TB, addr string, delay time.Duration) *SlowProxy {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	p := &SlowProxy{Addr: ln.Addr().String()}

	var wg sync.WaitGroup
	t.Cleanup(func() {
		_ = ln.Close()
		wg.Wait()
	})
	wg.Go(func() {
		for {
			client, err := ln.Accept()
			if err != nil {
				return
			}
			server, err := net.Dial("tcp", addr)
			if err != nil {
				_ = client.Close()
				continue
			}
			wg.Go(func() { p.pipe(server, client, delay, true) })
			wg.Go(func() { p.pipe(client, server, delay, false) })
		}
	})
	return p
}

type chunk struct {
	data []byte
	due  time.Time
}

// pipe copies src to dst, holding each chunk back for delay.
func (p *SlowProxy) pipe(dst, src net.Conn, delay time.Duration, fromClient bool) {
	defer func() { _ = dst.Close() }()

	queue := make(chan chunk, 1024)
	go func() {
		defer close(queue)
		buf := make([]byte, 64<<10)
		for {
			n, err := src.Read(buf)
			if n > 0 {
				if fromClient {
					p.Requests.Add(1)
					p.Sent.Add(int64(n))
				} else {
					p.Received.Add(int64(n))
				}
				queue <- chunk{data: append([]byte(nil), buf[:n]...), due: time.Now().Add(delay)}
			}
			if err != nil {
				return
			}
		}
	}()
	for c := range queue {
		time.Sleep(time.Until(c.due))
		if !fromClient && p.Mute.Load() {
			continue
		}
		if _, err := dst.Write(c.data); err != nil {
			_, _ = io.Copy(io.Discard, src)
			return
		}
	}
}

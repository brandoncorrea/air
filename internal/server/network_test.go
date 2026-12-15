package server_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/server"
)

// TestMain stops the run at once if Serve ignores cfg.Listen. Inside a synctest bubble
// such a Serve would bind a real socket, and the test waiting to dial the pipe would hang
// until the test timeout, since a socket never blocks durably.
func TestMain(m *testing.M) {
	listened := false
	cfg := config()
	cfg.Address = "127.0.0.1:0"
	cfg.Listen = func(string) (net.Listener, error) {
		listened = true
		return newPipeListener(), nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // so a Serve that binds a real socket instead returns at once
	err := server.Serve(ctx, cfg)
	if !listened {
		fmt.Fprintln(os.Stderr, "server.Serve did not open its listener with Config.Listen:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// pipeListener is an in-memory network, so a server can run in a synctest bubble, where
// a socket would keep the fake clock from advancing.
type pipeListener struct {
	address   string // what Serve asked to listen on
	conns     chan net.Conn
	closed    chan struct{}
	closeOnce sync.Once
}

func newPipeListener() *pipeListener {
	return &pipeListener{conns: make(chan net.Conn), closed: make(chan struct{})}
}

func (l *pipeListener) listen(address string) (net.Listener, error) {
	l.address = address
	return l, nil
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.conns:
		return conn, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.closeOnce.Do(func() { close(l.closed) })
	return nil
}

func (l *pipeListener) Addr() net.Addr { return pipeAddress{} }

type pipeAddress struct{}

func (pipeAddress) Network() string { return "pipe" }
func (pipeAddress) String() string  { return "pipe" }

// running is a server that Serve runs on a pipeListener, in a synctest bubble.
type running struct {
	network *pipeListener
	clients []net.Conn
	stop    context.CancelFunc
	served  chan error
}

// start runs Serve with cfg on a pipeListener. Call it inside a synctest bubble, and stop
// the server before the test returns: once the test's goroutine returns, the bubble's
// clock stops, and a server waiting on it would never stop.
func start(t *testing.T, cfg server.Config) *running {
	t.Helper()
	network := newPipeListener()
	cfg.Listen = network.listen
	ctx, stop := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- server.Serve(ctx, cfg) }()
	return &running{network: network, stop: stop, served: served}
}

// dial opens a connection to the server.
func (r *running) dial() net.Conn {
	serverEnd, clientEnd := net.Pipe()
	r.network.conns <- serverEnd
	r.clients = append(r.clients, clientEnd)
	return clientEnd
}

// shutdown cancels Serve's context and returns what Serve returned.
func (r *running) shutdown() error {
	r.stop()
	return <-r.served
}

// finish hangs up every connection the test opened, then shuts the server down.
func (r *running) finish(t *testing.T) {
	t.Helper()
	for _, conn := range r.clients {
		require.NoError(t, conn.Close())
	}
	require.NoError(t, r.shutdown())
}

// aRequest is the simplest request a client can send.
const aRequest = "GET / HTTP/1.1\r\nHost: air\r\n\r\n"

// send writes text to conn, as a client would.
func send(t *testing.T, conn net.Conn, text string) {
	t.Helper()
	_, err := io.WriteString(conn, text)
	require.NoError(t, err)
}

// config returns a Config that sets only what Serve requires.
func config() server.Config {
	return server.Config{Handler: http.NewServeMux(), Logger: slog.New(slog.DiscardHandler)}
}

var errBrokenListener = errors.New("listener broken")

// brokenListener fails every Accept, as a listener closed under the server would.
type brokenListener struct{}

func (brokenListener) Accept() (net.Conn, error) { return nil, errBrokenListener }
func (brokenListener) Close() error              { return nil }
func (brokenListener) Addr() net.Addr            { return pipeAddress{} }

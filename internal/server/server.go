// Package server serves HTTP with bounded timeouts, tells search engines not to index
// what it serves, and drains on shutdown.
package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// defaultAddress is loopback, so a server nobody configured isn't reachable from the
// network. A deploy names the address it must listen on.
const defaultAddress = "localhost:8080"

// How long a client may take, unless Config says otherwise.
const (
	defaultReadHeaderTimeout = 5 * time.Second
	defaultReadTimeout       = 10 * time.Second
	defaultWriteTimeout      = 30 * time.Second
	defaultIdleTimeout       = 2 * time.Minute
)

// drainTimeout is how long shutdown waits on requests in flight before hanging up on them.
const drainTimeout = 10 * time.Second

// Config sets up Serve. Handler and Logger are required, and the zero value of every
// other field means its default.
type Config struct {
	Address string // host:port, localhost:8080 by default
	// Handler answers every request. Without one, net/http would answer from
	// http.DefaultServeMux, where any package can add a route.
	Handler http.Handler
	Logger  *slog.Logger
	// Listen opens what Serve answers on: a TCP listener by default. Tests replace it.
	Listen func(address string) (net.Listener, error)

	// Each bounds a client as http.Server's field of the same name does.
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

// Serve answers requests with cfg.Handler until ctx is done, then drains: it takes no
// more, waits up to drainTimeout for those in flight, and hangs up on any left. It
// returns the error that stops it sooner, or the drain's if time ran out.
func Serve(ctx context.Context, cfg Config) error {
	if cfg.Handler == nil || cfg.Logger == nil {
		return errors.New("server: Config needs a Handler and a Logger")
	}
	address := cmp.Or(cfg.Address, defaultAddress)
	listener, err := cfg.listen(address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", address, err)
	}
	cfg.Logger.Info("serving", "address", listener.Addr().String())

	srv := newHTTPServer(cfg)
	served := make(chan error, 1)
	go func() { served <- srv.Serve(listener) }()
	select {
	case err := <-served:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	cfg.Logger.Info("draining")
	return drain(context.WithoutCancel(ctx), srv)
}

func (cfg Config) listen(address string) (net.Listener, error) {
	if cfg.Listen == nil {
		return net.Listen("tcp", address)
	}
	return cfg.Listen(address)
}

// newHTTPServer returns an http.Server for cfg, with a default for each timeout cfg
// leaves unset.
func newHTTPServer(cfg Config) *http.Server {
	return &http.Server{
		Handler:           noIndex(cfg.Handler),
		ReadHeaderTimeout: cmp.Or(cfg.ReadHeaderTimeout, defaultReadHeaderTimeout),
		ReadTimeout:       cmp.Or(cfg.ReadTimeout, defaultReadTimeout),
		WriteTimeout:      cmp.Or(cfg.WriteTimeout, defaultWriteTimeout),
		IdleTimeout:       cmp.Or(cfg.IdleTimeout, defaultIdleTimeout),
		ErrorLog:          slog.NewLogLogger(netHTTPErrors{cfg.Logger.Handler()}, slog.LevelError),
	}
}

// noIndex tells search engines not to index any answer of next (DECISIONS.md, R15).
func noIndex(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
		next.ServeHTTP(w, r)
	})
}

// drain shuts srv down, and hangs up on any request still in flight after drainTimeout.
func drain(ctx context.Context, srv *http.Server) error {
	ctx, cancel := context.WithTimeout(ctx, drainTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		return errors.Join(fmt.Errorf("drain within %s: %w", drainTimeout, err), srv.Close())
	}
	return nil
}

// netHTTPErrors logs each line net/http writes to its ErrorLog, every one an error, under
// "error".
type netHTTPErrors struct{ slog.Handler }

func (h netHTTPErrors) Handle(ctx context.Context, record slog.Record) error {
	moved := slog.NewRecord(record.Time, record.Level, "net/http reported an error", record.PC)
	moved.AddAttrs(slog.String("error", record.Message))
	return h.Handler.Handle(ctx, moved)
}

package server_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/server"
)

func TestListensOnLocalhostPort8080ByDefault(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := start(t, config())

		require.NoError(t, r.shutdown())
		require.Equal(t, "localhost:8080", r.network.address)
	})
}

func TestListensOnTheConfiguredAddress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := config()
		cfg.Address = ":9090"
		r := start(t, cfg)

		require.NoError(t, r.shutdown())
		require.Equal(t, ":9090", r.network.address)
	})
}

func TestListensOnTCPUnlessTheConfigSaysOtherwise(t *testing.T) {
	var log logs
	cfg := config()
	cfg.Logger = log.logger()
	cfg.Address = "127.0.0.1:0"

	require.NoError(t, server.Serve(shutDown(t), cfg))

	host, port, err := net.SplitHostPort(log.line(t, "serving").Address)
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1", host)
	require.NotEqual(t, "0", port)
}

func TestReturnsTheErrorWhenItCannotListen(t *testing.T) {
	refused := errors.New("address already in use")
	cfg := config()
	cfg.Listen = func(string) (net.Listener, error) { return nil, refused }

	err := server.Serve(t.Context(), cfg)

	require.ErrorIs(t, err, refused)
	require.EqualError(t, err, "listen on localhost:8080: address already in use")
}

func TestReturnsTheErrorThatStopsItServing(t *testing.T) {
	cfg := config()
	cfg.Listen = func(string) (net.Listener, error) { return brokenListener{}, nil }

	err := server.Serve(t.Context(), cfg)

	require.ErrorIs(t, err, errBrokenListener)
	require.EqualError(t, err, "serve: listener broken")
}

func TestRefusesToServeWithoutAHandler(t *testing.T) {
	cfg := config()
	cfg.Listen = newPipeListener().listen // so a Serve that didn't refuse binds no port
	cfg.Handler = nil

	err := server.Serve(shutDown(t), cfg)

	require.EqualError(t, err, "server: Config needs a Handler and a Logger")
}

func TestRefusesToServeWithoutALogger(t *testing.T) {
	cfg := config()
	cfg.Listen = newPipeListener().listen // so a Serve that didn't refuse binds no port
	cfg.Logger = nil

	err := server.Serve(shutDown(t), cfg)

	require.EqualError(t, err, "server: Config needs a Handler and a Logger")
}

// shutDown returns a context already done, so Serve drains as soon as it serves.
func shutDown(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

// White-box, since a command's package can't be imported.
package main

import (
	"context"
	"encoding/json/v2"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExitsOneAndLogsTheErrorWhenAirCannotListenAtAIR_ADDRESS(t *testing.T) {
	var stderr strings.Builder

	code := run(shutDown(t), environment("127.0.0.1:65536"), &stderr)

	require.Equal(t, 1, code)
	var line struct {
		Level string `json:"level"`
		Msg   string `json:"msg"`
		Error string `json:"error"`
	}
	require.NoError(t, json.Unmarshal([]byte(stderr.String()), &line), stderr.String())
	require.Equal(t, "ERROR", line.Level)
	require.Equal(t, "air stopped", line.Msg)
	require.Contains(t, line.Error, "127.0.0.1:65536")
}

func TestStopsOnSIGTERM(t *testing.T) {
	ctx, stop := untilStopped()
	defer stop()

	require.NoError(t, syscall.Kill(syscall.Getpid(), syscall.SIGTERM))

	<-ctx.Done() // a signal untilStopped didn't catch would kill the test binary
}

func TestStopsOnAnInterrupt(t *testing.T) {
	ctx, stop := untilStopped()
	defer stop()

	require.NoError(t, syscall.Kill(syscall.Getpid(), syscall.SIGINT))

	<-ctx.Done() // a signal untilStopped didn't catch would kill the test binary
}

func TestExitsZeroOnceAirHasDrained(t *testing.T) {
	var stderr strings.Builder

	code := run(shutDown(t), environment("127.0.0.1:0"), &stderr)

	require.Equal(t, 0, code, stderr.String())
}

// environment returns a getenv that finds only AIR_ADDRESS, set to address.
func environment(address string) func(string) string {
	return func(name string) string {
		if name == "AIR_ADDRESS" {
			return address
		}
		return ""
	}
}

// shutDown returns a context already done, so run drains as soon as it serves.
func shutDown(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

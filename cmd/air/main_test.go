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

	code := run(shutDown(t), environment(map[string]string{"AIR_ADDRESS": "127.0.0.1:65536"}), &stderr)

	require.Equal(t, 1, code)
	line := stopped(t, stderr.String())
	require.Contains(t, line.Error, "127.0.0.1:65536")
}

func TestExitsOneAndLogsTheErrorWhenAIR_ALLOWED_ORIGINSHoldsSomethingButOrigins(t *testing.T) {
	var stderr strings.Builder

	code := run(shutDown(t), environment(map[string]string{
		"AIR_ADDRESS":         "127.0.0.1:0",
		"AIR_ALLOWED_ORIGINS": "*",
	}), &stderr)

	require.Equal(t, 1, code)
	line := stopped(t, stderr.String())
	require.True(t, strings.HasPrefix(line.Error, "AIR_ALLOWED_ORIGINS: "), line.Error)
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

	code := run(shutDown(t), environment(map[string]string{"AIR_ADDRESS": "127.0.0.1:0"}), &stderr)

	require.Equal(t, 0, code, stderr.String())
}

// environment returns a getenv that finds only vars.
func environment(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

// stoppedLine is the line air logs as it stops.
type stoppedLine struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
	Error string `json:"error"`
}

// stopped reads the one line air logged, and checks it says air stopped.
func stopped(t *testing.T, logged string) stoppedLine {
	t.Helper()
	var line stoppedLine
	require.NoError(t, json.Unmarshal([]byte(logged), &line), logged)
	require.Equal(t, "ERROR", line.Level)
	require.Equal(t, "air stopped", line.Msg)
	return line
}

// shutDown returns a context already done, so run drains as soon as it serves.
func shutDown(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

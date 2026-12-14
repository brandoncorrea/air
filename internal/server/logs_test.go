package server_test

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/require"
)

func TestLogsWhereItServesAndWhenItBeginsToDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var log logs
		cfg := config()
		cfg.Logger = log.logger()

		require.NoError(t, start(t, cfg).shutdown())

		require.Equal(t, []logLine{
			{Level: "INFO", Msg: "serving", Address: "pipe"},
			{Level: "INFO", Msg: "draining"},
		}, log.lines(t))
	})
}

func TestLogsWhatNetHTTPReportsAsAnError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var log logs
		cfg := config()
		cfg.Logger = log.logger()
		cfg.Handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
		r := start(t, cfg)
		conn := r.dial()
		send(t, conn, aRequest)
		_, err := io.ReadAll(conn)
		require.NoError(t, err)
		r.finish(t)

		reported := log.line(t, "net/http reported an error")

		require.Equal(t, "ERROR", reported.Level)
		require.True(t, strings.HasPrefix(reported.Error, "http: panic serving pipe: boom\n"), reported.Error)
	})
}

// logLine holds the fields the tests read from a line logged as JSON.
type logLine struct {
	Level   string `json:"level"`
	Msg     string `json:"msg"`
	Error   string `json:"error"`
	Address string `json:"address"`
}

// logs records what a logger writes. Read it only once the server has stopped.
type logs struct{ buffer bytes.Buffer }

func (l *logs) logger() *slog.Logger { return slog.New(slog.NewJSONHandler(&l.buffer, nil)) }

// lines decodes every line logged.
func (l *logs) lines(t *testing.T) []logLine {
	t.Helper()
	var lines []logLine
	for text := range strings.Lines(l.buffer.String()) {
		var line logLine
		require.NoError(t, json.Unmarshal([]byte(text), &line))
		lines = append(lines, line)
	}
	return lines
}

// line returns the line logged with msg, and fails the test unless there is exactly one.
func (l *logs) line(t *testing.T, msg string) logLine {
	t.Helper()
	var found []logLine
	for _, line := range l.lines(t) {
		if line.Msg == msg {
			found = append(found, line)
		}
	}
	require.Len(t, found, 1, "lines logged with msg %q in:\n%s", msg, l.buffer.String())
	return found[0]
}

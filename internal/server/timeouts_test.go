package server_test

import (
	"bufio"
	"io"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHangsUpOnAClientThatTakesTooLongToSendItsHeaders(t *testing.T) {
	forEach(t, []duration{
		{name: "after 5 seconds by default", want: 5 * time.Second},
		{name: "after the ReadHeaderTimeout configured", set: time.Second, want: time.Second},
	}, func(t *testing.T, c duration) {
		cfg := config()
		cfg.ReadHeaderTimeout = c.set
		r := start(t, cfg)
		conn := r.dial()
		began := time.Now()

		send(t, conn, "GET / HTTP/1.1\r\nHost: air\r\n")
		_, err := io.ReadAll(conn)

		require.NoError(t, err)
		require.Equal(t, c.want, time.Since(began))
		r.finish(t)
	})
}

func TestStopsWaitingForARequestBodyAfterTheReadTimeout(t *testing.T) {
	forEach(t, []duration{
		{name: "after 10 seconds by default", want: 10 * time.Second},
		{name: "after the ReadTimeout configured", set: 2 * time.Second, want: 2 * time.Second},
	}, func(t *testing.T, c duration) {
		began := time.Now()
		waited := make(chan time.Duration, 1)
		cfg := config()
		cfg.ReadTimeout = c.set
		cfg.Handler = http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			_, err := io.ReadAll(r.Body)
			assert.Error(t, err)
			waited <- time.Since(began)
		})
		r := start(t, cfg)

		send(t, r.dial(), "POST / HTTP/1.1\r\nHost: air\r\nContent-Length: 1\r\n\r\n")

		require.Equal(t, c.want, <-waited)
		r.finish(t)
	})
}

func TestStopsWritingAResponseAfterTheWriteTimeout(t *testing.T) {
	forEach(t, []duration{
		{name: "after 30 seconds by default", want: 30 * time.Second},
		{name: "after the WriteTimeout configured", set: 3 * time.Second, want: 3 * time.Second},
	}, func(t *testing.T, c duration) {
		began := time.Now()
		waited := make(chan time.Duration, 1)
		cfg := config()
		cfg.WriteTimeout = c.set
		cfg.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			err := http.NewResponseController(w).Flush()
			assert.Error(t, err)
			waited <- time.Since(began)
		})
		r := start(t, cfg)

		send(t, r.dial(), aRequest)

		require.Equal(t, c.want, <-waited)
		r.finish(t)
	})
}

func TestHangsUpOnAnIdleConnectionAfterTheIdleTimeout(t *testing.T) {
	forEach(t, []duration{
		{name: "after 2 minutes by default", want: 2 * time.Minute},
		{name: "after the IdleTimeout configured", set: 4 * time.Second, want: 4 * time.Second},
	}, func(t *testing.T, c duration) {
		cfg := config()
		cfg.IdleTimeout = c.set
		r := start(t, cfg)
		conn := r.dial()
		send(t, conn, aRequest)
		reader := bufio.NewReader(conn)
		response, err := http.ReadResponse(reader, nil)
		require.NoError(t, err)
		_, err = io.Copy(io.Discard, response.Body)
		require.NoError(t, err)
		began := time.Now()

		_, err = reader.ReadByte()

		require.ErrorIs(t, err, io.EOF)
		require.Equal(t, c.want, time.Since(began))
		r.finish(t)
	})
}

// duration is a case for a test of one of Config's durations.
type duration struct {
	name string
	set  time.Duration // what the test sets in Config; zero leaves the default
	want time.Duration // how long the test should find the server waits
}

// forEach runs test once for each case, each in a synctest bubble of its own.
func forEach(t *testing.T, cases []duration, test func(t *testing.T, c duration)) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { test(t, c) })
		})
	}
}

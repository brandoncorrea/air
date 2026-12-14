package server_test

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAnswersARequestInFlightWhenShutdownBegins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		cfg := config()
		cfg.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			<-release
			w.Write([]byte("answered"))
		})
		r := start(t, cfg)
		conn := r.dial()
		send(t, conn, aRequest)
		synctest.Wait()

		r.stop()
		synctest.Wait()
		close(release)

		response, err := http.ReadResponse(bufio.NewReader(conn), nil)
		require.NoError(t, err)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.Equal(t, "answered", string(body))
		require.NoError(t, <-r.served)
	})
}

func TestHangsUpOnARequestStillInFlight10SecondsAfterShutdownBegins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		cfg := config()
		cfg.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			<-release
			w.Write([]byte("too late"))
		})
		r := start(t, cfg)
		conn := r.dial()
		send(t, conn, aRequest)
		synctest.Wait()
		began := time.Now()

		err := r.shutdown()

		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorContains(t, err, "drain within 10s: ")
		require.Equal(t, 10*time.Second, time.Since(began))
		close(release)
		answer, err := io.ReadAll(conn)
		require.NoError(t, err)
		require.Empty(t, string(answer))
	})
}

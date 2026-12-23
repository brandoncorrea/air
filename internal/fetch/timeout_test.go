package fetch_test

import (
	"context"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/fetch"
)

func TestGivesUpOnASourceThatTakesTooLong(t *testing.T) {
	for _, c := range []struct {
		name    string
		timeout time.Duration
		stall   http.HandlerFunc
		want    time.Duration
	}{
		{"to answer, after a minute by default", 0, stallBeforeAnswering, time.Minute},
		{"to answer, after the Timeout configured", time.Second, stallBeforeAnswering, time.Second},
		{"to send its body", time.Second, stallPartWayThroughTheBody, time.Second},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := config(t, c.stall)
				cfg.Timeout = c.timeout
				client := newClient(t, cfg)
				began := time.Now()

				_, err := getBody(t, client, fetch.Request{})

				require.ErrorIs(t, err, context.DeadlineExceeded)
				require.Equal(t, c.want, time.Since(began))
			})
		})
	}
}

func TestGivesUpWhenTheCallerDoes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := newClient(t, config(t, stallBeforeAnswering))
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		began := time.Now()

		_, err := client.Get(ctx, fetch.Request{}, unread(t))

		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.Equal(t, time.Second, time.Since(began))
	})
}

// tooLong is longer than any request may take, and ends, so that a client which never
// gives up fails its test instead of hanging it.
const tooLong = time.Hour

func stallBeforeAnswering(_ http.ResponseWriter, r *http.Request) {
	select {
	case <-r.Context().Done():
		panic(http.ErrAbortHandler) // returning would end the answer as if it were whole
	case <-time.After(tooLong):
	}
}

func stallPartWayThroughTheBody(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Class"))
	if err := http.NewResponseController(w).Flush(); err != nil {
		panic(err)
	}
	stallBeforeAnswering(w, r)
}

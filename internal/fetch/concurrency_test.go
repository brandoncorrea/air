package fetch_test

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/fetch"
)

func TestCapsHowManyRequestsRunAtOnce(t *testing.T) {
	for _, c := range []struct {
		name       string
		configured int
		want       int64
	}{
		{"at 4 by default", 0, 4},
		{"at the MaxConcurrentRequests configured", 2, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var running atomic.Int64
				cfg := config(t, func(w http.ResponseWriter, _ *http.Request) {
					running.Add(1)
					defer running.Add(-1)
					assert.NoError(t, http.NewResponseController(w).Flush())
					time.Sleep(time.Second)
				})
				cfg.MaxConcurrentRequests = c.configured
				client := newClient(t, cfg)

				var callers sync.WaitGroup
				for range c.want + 1 {
					callers.Go(func() {
						_, err := getBody(t, client, fetch.Request{})
						assert.NoError(t, err)
					})
				}

				synctest.Wait()
				require.Equal(t, c.want, running.Load())
				time.Sleep(time.Second)
				synctest.Wait()
				require.Equal(t, int64(1), running.Load(), "the request that waited")
				callers.Wait()
			})
		})
	}
}

func TestTimeSpentWaitingForATurnIsNotPartOfTheTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := busyClient(t, 40*time.Second)
		began := time.Now()

		_, err := getBody(t, client, fetch.Request{})

		require.NoError(t, err)
		require.Equal(t, 80*time.Second, time.Since(began), "over the default Timeout, a minute")
	})
}

func TestStopsWaitingForATurnWhenTheCallerGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := busyClient(t, 40*time.Second)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		_, err := client.Get(ctx, fetch.Request{}, unread(t))

		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorContains(t, err, "wait for a turn to fetch from https://source.example")

		time.Sleep(40 * time.Second)
		synctest.Wait() // for the request that had the turn to end
	})
}

// busyClient returns a client that runs one request at a time, each of which takes
// duration, and is running one.
func busyClient(t *testing.T, duration time.Duration) *fetch.Client {
	t.Helper()
	cfg := config(t, func(http.ResponseWriter, *http.Request) { time.Sleep(duration) })
	cfg.MaxConcurrentRequests = 1
	client := newClient(t, cfg)
	go func() {
		_, err := getBody(t, client, fetch.Request{})
		assert.NoError(t, err)
	}()
	synctest.Wait()
	return client
}

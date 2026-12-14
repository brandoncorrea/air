package mutationlock_test

import (
	"io"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/mutationlock"
)

// slowWriter takes a tenth of a second over each write, so a wait in a bubble isn't a whole
// number of seconds, as on a real clock.
type slowWriter struct{ strings.Builder }

func (w *slowWriter) Write(p []byte) (int, error) {
	time.Sleep(100 * time.Millisecond)
	return w.Builder.Write(p)
}

// The second run's name is the shorter, so what the first wrote mustn't outlast it.
//
// Not parallel: a process a parallel test starts holds a copy of each descriptor until
// it execs, keeping the lock past its Close while the bubble's clock runs on.
func TestNamesEachRunItWaitsForThenSaysHowLongItWaited(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "mutation.lock")
		first, err := mutationlock.Take(path, "make mutate-all (pid 1, in air-a)", io.Discard)
		require.NoError(t, err)
		// Each lands between two of the waiting run's tries.
		go func() {
			time.Sleep(10*time.Second + 300*time.Millisecond)
			assert.NoError(t, first.Close())
			second, err := mutationlock.Take(path, "make mutate (pid 2, in air-b)", io.Discard)
			assert.NoError(t, err)
			time.Sleep(10 * time.Second)
			assert.NoError(t, second.Close())
		}()

		var out slowWriter
		lock, err := mutationlock.Take(path, "make mutate (pid 3, in air-c)", &out)

		require.NoError(t, err)
		require.NoError(t, lock.Close())
		require.Equal(t, "Waiting for the mutation lock, held by make mutate-all (pid 1, in air-a)\n"+
			"Waiting for the mutation lock, held by make mutate (pid 2, in air-b)\n"+
			"Waited 21s for the mutation lock.\n", out.String())
	})
}

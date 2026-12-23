package postgistest_test

import (
	"errors"
	"fmt"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/postgis/postgistest"
)

func TestATestThatCannotReachTheServerFailsAndSaysHowToStartIt(t *testing.T) {
	t.Setenv("AIR_TEST_DATABASE", t.TempDir())
	test := &failingTest{TB: t}

	done := make(chan struct{})
	go func() {
		defer close(done)
		postgistest.NewDatabase(test)
	}()
	<-done

	require.True(t, test.hasFailed)
	require.Contains(t, test.message, "can't reach the test server: start it with make test-database")
}

func TestADatabaseIsDroppedWhenItsTestEnds(t *testing.T) {
	var database string
	t.Run("a test with a database", func(t *testing.T) {
		database = postgistest.NewDatabase(t)
	})

	_, err := pgx.Connect(t.Context(), database)

	refusal, isRefusal := errors.AsType[*pgconn.PgError](err)
	require.True(t, isRefusal, "%v", err)
	require.Equal(t, "3D000", refusal.Code) // invalid_catalog_name: no such database
}

// failingTest is a test expected to fail, so its failure isn't the test's that runs it.
type failingTest struct {
	testing.TB
	message   string
	hasFailed bool
}

func (f *failingTest) Errorf(format string, args ...any) { f.message += fmt.Sprintf(format, args...) }

func (f *failingTest) FailNow() {
	f.hasFailed = true
	runtime.Goexit()
}

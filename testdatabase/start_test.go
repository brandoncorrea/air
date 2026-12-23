package testdatabase_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/postgis/postgistest"
)

// start runs start.sh for the database in directory, with env added to its environment, and
// returns what it printed to standard error.
func start(t *testing.T, directory string, env ...string) (string, error) {
	t.Helper()
	if err := readScripts(); err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "start.sh")
	cmd.Env = append(os.Environ(), "AIR_TEST_DATABASE="+directory, "CI=", "CLAUDE_CODE_REMOTE=")
	cmd.Env = append(cmd.Env, env...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stderr.String(), err
}

// readScripts reads every script the tests run. They run in child processes, which go test's
// cache can't see, and a file the test reads invalidates a cached result when it changes.
func readScripts() error {
	standIns, err := filepath.Glob(filepath.Join("testdata", "*", "*"))
	if err != nil {
		return err
	}
	for _, path := range append(standIns, "start.sh") {
		if _, err := os.ReadFile(path); err != nil {
			return err
		}
	}
	return nil
}

// newDirectory is short, unlike t.TempDir's: a Unix socket's path may be no longer than 103
// bytes on a Mac.
func newDirectory(t *testing.T) string {
	t.Helper()
	parent, err := os.MkdirTemp("/tmp", "air")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(parent)) })
	// When root runs the tests, the server runs as another user.
	require.NoError(t, os.Chmod(parent, 0o755))
	return filepath.Join(parent, "database")
}

// stopAfter stops the server in directory, if one started, when the test ends.
func stopAfter(t *testing.T, directory string) {
	t.Helper()
	t.Cleanup(func() {
		if _, err := os.Stat(lockFile(directory)); os.IsNotExist(err) {
			return
		}
		stop := exec.CommandContext(context.Background(), "kill", "-INT", serverPID(t, directory))
		require.NoError(t, stop.Run())
		require.Eventually(t, func() bool {
			_, err := os.Stat(lockFile(directory))
			return os.IsNotExist(err)
		}, 10*time.Second, 10*time.Millisecond)
	})
}

// lockFile is the one Postgres keeps beside its socket while it runs.
func lockFile(directory string) string {
	return filepath.Join(directory, ".s.PGSQL.5432.lock")
}

func serverPID(t *testing.T, directory string) string {
	t.Helper()
	lock, err := os.ReadFile(lockFile(directory))
	require.NoError(t, err)
	pid, _, _ := strings.Cut(string(lock), "\n")
	return pid
}

func TestStartsOneDatabaseHoweverOftenItRuns(t *testing.T) {
	directory := newDirectory(t)
	stopAfter(t, directory)

	// Where the developer's own server is, say.
	t.Setenv("PGPORT", "1")

	out, err := start(t, directory)
	require.NoError(t, err, out)
	pid := serverPID(t, directory)

	out, err = start(t, directory)

	require.NoError(t, err, out)
	require.Equal(t, pid, serverPID(t, directory))
}

func TestTheServerIsForTheTestsOfItsUserAlone(t *testing.T) {
	directory := newDirectory(t)
	stopAfter(t, directory)
	out, err := start(t, directory)
	require.NoError(t, err, out)

	t.Setenv("AIR_TEST_DATABASE", directory)
	database := postgistest.Connect(t, postgistest.NewDatabase(t))

	var encoding, addresses string
	require.NoError(t, database.QueryRow(t.Context(), "SHOW server_encoding").Scan(&encoding))
	require.NoError(t, database.QueryRow(t.Context(), "SHOW listen_addresses").Scan(&addresses))
	require.Equal(t, "UTF8", encoding)
	require.Empty(t, addresses)
	folder, err := os.Stat(directory)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), folder.Mode().Perm())
}

func TestAServerThatDoesNotStartSaysWhy(t *testing.T) {
	t.Parallel()
	directory := newDirectory(t)
	require.NoError(t, os.MkdirAll(filepath.Join(directory, "data"), 0o700))
	machine := newMachine(t)

	out, err := start(t, directory, machine.path(t), "FAKE_STATE="+machine.state)

	require.Error(t, err)
	require.Contains(t, out, "testdatabase/start.sh: Postgres didn't start. "+
		"To start again from nothing, delete "+directory+". Its log ends:\n")
	require.Contains(t, out, filepath.Join(directory, "data"))
	require.Empty(t, machine.calls(t, "sleep"), "it waited for a server that had stopped")
}

func TestWaitsForAServerAnotherRunIsStarting(t *testing.T) {
	t.Parallel()
	machine := newMachine(t)
	machine.addPostGIS(t)
	machine.addPrograms(t)

	out, err := start(t, newDirectory(t), append(machine.env(t), "FAKE_CHECKS_UNTIL_READY=2")...)

	require.NoError(t, err, out)
	require.Equal(t, "1\n", machine.calls(t, "sleep"))
}

func TestGivesUpOnAServerThatNeverAnswers(t *testing.T) {
	t.Parallel()
	machine := newMachine(t)
	machine.addPostGIS(t)
	machine.addPrograms(t)

	out, err := start(t, newDirectory(t), append(machine.env(t), "FAKE_CHECKS_UNTIL_READY=1000")...)

	require.Error(t, err)
	require.Contains(t, out, "testdatabase/start.sh: Postgres didn't start. ")
	require.Equal(t, strings.Repeat("1\n", 30), machine.calls(t, "sleep"))
}

func TestRunsThatStartADatabaseAtOnceShareIt(t *testing.T) {
	directory := newDirectory(t)
	stopAfter(t, directory)

	var runs sync.WaitGroup
	for range 4 {
		runs.Go(func() {
			out, err := start(t, directory)
			assert.NoError(t, err, out)
		})
	}
	runs.Wait()

	clusters, err := filepath.Glob(filepath.Join(directory, "data.*"))
	require.NoError(t, err)
	require.Len(t, clusters, 1)
}

func TestFindsThePostgresOnThePath(t *testing.T) {
	t.Parallel()
	machine := newMachine(t)
	machine.addPostGIS(t)
	directory := newDirectory(t)
	stopAfter(t, directory) // it starts only if the script finds a real Postgres instead

	out, err := start(t, directory, machine.path(t), "FAKE_STATE="+machine.state, "PG_CONFIG=")

	// The stand-in has no programs, so the script stops at the first.
	require.Error(t, err)
	require.Contains(t, out, filepath.Join(machine.state, "bin", "initdb"))
}

func TestSaysWhatToInstallWithoutPostGIS(t *testing.T) {
	t.Parallel()
	machine := newMachine(t)

	out, err := start(t, newDirectory(t), machine.env(t)...)

	require.Error(t, err)
	require.Equal(t, "testdatabase/start.sh: found no Postgres with PostGIS. "+
		"Install both (brew install postgresql@18 postgis, or apt install postgresql-postgis), "+
		"or set PG_CONFIG to the pg_config of one that has it.\n", out)
	require.Empty(t, machine.calls(t, "sudo"))
}

func TestInstallsPostGISOnAMachineThatIsThrownAway(t *testing.T) {
	t.Parallel()
	for name, variable := range map[string]string{
		"a GitHub Actions runner": "CI=true",
		"a cloud session":         "CLAUDE_CODE_REMOTE=true",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			machine := newMachine(t)

			out, err := start(t, newDirectory(t), append(machine.env(t), variable)...)

			require.Equal(t, "apt-get update -qq\n"+
				"apt-get install -y -qq --no-install-recommends postgresql-postgis\n",
				machine.calls(t, "sudo"))
			// What the stand-in installs has no programs, so the script stops at the first.
			require.Error(t, err)
			require.Contains(t, out, "testdatabase/start.sh: initdb failed. Its log ends:\n")
			require.Contains(t, out, "/bin/initdb")
		})
	}
}

func TestInstallsNothingWhereAPostgresHasPostGIS(t *testing.T) {
	t.Parallel()
	machine := newMachine(t)
	machine.addPostGIS(t)

	out, err := start(t, newDirectory(t), append(machine.env(t), "CI=true")...)

	require.Error(t, err)
	require.Contains(t, out, "/bin/initdb")
	require.Empty(t, machine.calls(t, "sudo"))
}

func TestAFailedInstallationSaysWhy(t *testing.T) {
	t.Parallel()
	machine := newMachine(t)

	out, err := start(t, newDirectory(t), append(machine.env(t), "CI=true", "FAKE_FAILURE=no such package")...)

	require.Error(t, err)
	require.Equal(t, "testdatabase/start.sh: can't install PostGIS: no such package\n", out)
}

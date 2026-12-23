package testdatabase_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// machine is a stand-in for one whose Postgres lacks PostGIS, and its programs too, until a
// test adds them. The files that make it up are in state.
type machine struct {
	state string
}

func newMachine(t *testing.T) machine {
	t.Helper()
	m := machine{state: newDirectory(t)}
	require.NoError(t, os.Mkdir(m.state, 0o700))
	// When root runs the tests, the stand-ins write here as another user.
	require.NoError(t, os.Chmod(m.state, 0o777))
	return m
}

func (m machine) env(t *testing.T) []string {
	t.Helper()
	return []string{
		m.path(t),
		"FAKE_STATE=" + m.state,
		"PG_CONFIG=" + standIn(t, filepath.Join("bin", "pg_config")),
	}
}

// path puts the stand-ins for sudo and sleep first.
func (m machine) path(t *testing.T) string {
	t.Helper()
	return "PATH=" + standIn(t, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")
}

func (m machine) addPostGIS(t *testing.T) {
	t.Helper()
	extensions := filepath.Join(m.state, "extension")
	require.NoError(t, os.Mkdir(extensions, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(extensions, "postgis.control"), nil, 0o600))
}

// addPrograms copies them, since when root runs the tests they run as a user who may not be
// able to read the checkout.
func (m machine) addPrograms(t *testing.T) {
	t.Helper()
	require.NoError(t, os.CopyFS(filepath.Join(m.state, "bin"), os.DirFS(standIn(t, "postgres"))))
}

// calls are the arguments of each call to a stand-in, one call a line.
func (m machine) calls(t *testing.T, program string) string {
	t.Helper()
	calls, err := os.ReadFile(filepath.Join(m.state, program))
	if os.IsNotExist(err) {
		return ""
	}
	require.NoError(t, err)
	return string(calls)
}

func standIn(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("testdata", name))
	require.NoError(t, err)
	return path
}

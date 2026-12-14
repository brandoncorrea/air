package supervisor_test

import (
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakes stands in for the commands the supervisor runs, from testdata/bin, and holds
// their state in a directory a test can read and change. home stands in for $HOME.
type fakes struct {
	state string
	home  string
}

type session struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Name      string `json:"name"`
	PID       *int   `json:"pid"`
	Cwd       string `json:"cwd,omitempty"`
	Status    string `json:"status,omitempty"`
	Stopped   bool   `json:"stopped,omitempty"`
}

type call struct {
	Cwd  string   `json:"cwd"`
	Args []string `json:"args"`
}

func newFakes(t *testing.T) *fakes {
	t.Helper()
	return &fakes{state: t.TempDir(), home: t.TempDir()}
}

func (f *fakes) env(t *testing.T) []string {
	t.Helper()
	bin, err := filepath.Abs(filepath.Join("testdata", "bin"))
	require.NoError(t, err)
	return []string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + f.home,
		"FAKE_STATE=" + f.state,
	}
}

func (f *fakes) sessions(t *testing.T) []session {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.state, "sessions.json"))
	require.NoError(t, err)
	var sessions []session
	require.NoError(t, json.Unmarshal(data, &sessions))
	return sessions
}

// stopSessions stops every session, as claude stops one that has been idle for an hour.
func (f *fakes) stopSessions(t *testing.T) {
	t.Helper()
	sessions := f.sessions(t)
	for i := range sessions {
		sessions[i].PID = nil
		sessions[i].Stopped = true
	}
	f.setSessions(t, sessions...)
}

func (f *fakes) setSessions(t *testing.T, sessions ...session) {
	t.Helper()
	data, err := json.Marshal(sessions)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(f.state, "sessions.json"), data, 0o600))
}

func (f *fakes) claudeCalls(t *testing.T) []call {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.state, "claude.calls"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	var calls []call
	for line := range strings.Lines(string(data)) {
		var c call
		require.NoError(t, json.Unmarshal([]byte(line), &c))
		calls = append(calls, c)
	}
	return calls
}

// run runs a script from this directory with the fakes first on its path, and
// returns what it printed.
func run(t *testing.T, env []string, script string) (string, error) {
	t.Helper()
	readScripts(t)
	cmd := exec.CommandContext(t.Context(), "sh", script)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// newCheckout makes a checkout whose path holds a backslash, as a session's cwd may: the
// JSON the scripts read must reach jq unchanged.
func newCheckout(t *testing.T) string {
	t.Helper()
	checkout := filepath.Join(t.TempDir(), `air\checkout`)
	require.NoError(t, os.Mkdir(checkout, 0o700))
	return checkout
}

// touch creates a file in the fakes' state that changes how one behaves.
func (f *fakes) touch(t *testing.T, name string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(f.state, name), nil, 0o600))
}

// readScripts reads every script the tests run. They run in child processes, which go
// test's cache can't see, and a file the test reads invalidates a cached result when
// it changes.
func readScripts(t *testing.T) {
	t.Helper()
	scripts, err := filepath.Glob("*.sh")
	require.NoError(t, err)
	standIns, err := filepath.Glob(filepath.Join("testdata", "bin", "*"))
	require.NoError(t, err)
	for _, path := range append(scripts, standIns...) {
		_, err := os.ReadFile(path)
		require.NoError(t, err)
	}
}

// read returns a file from the fakes' state, or nothing if it isn't there yet.
func (f *fakes) read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.state, name))
	if os.IsNotExist(err) {
		return ""
	}
	require.NoError(t, err)
	return string(data)
}

package supervisor_test

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	// ListingsWithoutPID is how many more times claude lists it without its pid, as it
	// lists a session still coming up.
	ListingsWithoutPID int `json:"listingsWithoutPid,omitempty"`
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

// What the scripts take by default: the supervisor that keeps the real mayor running, and
// that mayor (O1 for air-tq7.11).
const (
	realLabel         = "air.supervisor"
	realMayor         = "air-mayor"
	realPrompt        = "/mayor"
	realRemoteControl = "claude remote-control --permission-mode bypassPermissions"
	realCatchUp       = "The supervisor resumed you after you stopped while idle. " +
		"Read what changed while you were stopped: the beads in flight, each one's phase, " +
		"and the mailbox files newer than your last turn. Act on what is new, restart the " +
		"stall watcher if agents are working, then end your turn."
)

// refuseRealLabel refuses a label under which install.sh or uninstall.sh would act on the
// real supervisor: they take an empty one to mean it, macOS finds its plist and logs by a
// name in any case, and they build those paths from the label, so one with a "/" may too.
func refuseRealLabel(label string) error {
	if label == "" || strings.EqualFold(label, realLabel) || strings.Contains(label, "/") {
		return fmt.Errorf("a test may not act under AIR_SUPERVISOR_LABEL %q: the real supervisor is %s",
			label, realLabel)
	}
	return nil
}

// refuseRealMayor refuses settings under which install.sh would install the real mayor, or
// run the real Remote Control: it takes an empty one to mean the real value.
func refuseRealMayor(settings map[string]string) error {
	return cmp.Or(
		refuseRealValue(settings, "AIR_MAYOR_NAME", equals(realMayor)),
		refuseRealValue(settings, "AIR_MAYOR_PROMPT", runsMayor),
		refuseRealValue(settings, "AIR_REMOTE_CONTROL", runsClaude),
		refuseRealValue(settings, "AIR_MAYOR_CATCH_UP_PROMPT", actsAsMayor),
	)
}

func equals(real string) func(string) bool {
	return func(value string) bool { return value == real }
}

// runsMayor is true of any prompt that runs the mayor skill, with arguments too.
func runsMayor(prompt string) bool {
	words := strings.Fields(prompt)
	return len(words) > 0 && words[0] == realPrompt
}

// actsAsMayor is true of a catch-up prompt that sets a resumed session to the mayor's work.
func actsAsMayor(prompt string) bool {
	return strings.Contains(prompt, realCatchUp) || runsMayor(prompt)
}

// runsClaude is true of any command that names claude, by a path too.
func runsClaude(command string) bool {
	return slices.ContainsFunc(strings.Fields(command), func(word string) bool {
		return filepath.Base(word) == "claude"
	})
}

func refuseRealValue(settings map[string]string, name string, isReal func(string) bool) error {
	if value := settings[name]; value == "" || isReal(value) {
		return fmt.Errorf("a test may not install with %s %q: it would be the real mayor's", name, value)
	}
	return nil
}

// environment maps the variables cmd would run with, where a later setting wins.
func environment(cmd *exec.Cmd) map[string]string {
	variables := map[string]string{}
	for _, variable := range cmd.Environ() {
		name, value, _ := strings.Cut(variable, "=")
		variables[name] = value
	}
	return variables
}

// scriptCommand is how a test runs a script by name. It refuses to run install.sh or
// uninstall.sh under the real label, and install.sh with the real mayor's settings.
func scriptCommand(ctx context.Context, env []string, script string) (*exec.Cmd, error) {
	cmd := exec.CommandContext(ctx, "sh", script)
	cmd.Env = env
	settings := environment(cmd)
	var err error
	switch filepath.Base(script) {
	case "install.sh":
		err = cmp.Or(refuseRealLabel(settings["AIR_SUPERVISOR_LABEL"]), refuseRealMayor(settings))
	case "uninstall.sh":
		err = refuseRealLabel(settings["AIR_SUPERVISOR_LABEL"])
	}
	if err != nil {
		return nil, err
	}
	return cmd, nil
}

// run runs a script from this directory with the fakes first on its path, and
// returns what it printed.
func run(t *testing.T, env []string, script string) (string, error) {
	t.Helper()
	readScripts(t)
	cmd, err := scriptCommand(t.Context(), env, script)
	if err != nil {
		return "", err
	}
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

// read returns a file from the fakes' state, or nothing if it isn't there yet. It takes a
// require.TestingT so a wait can call it with its *assert.CollectT: require off the test
// goroutine fails nothing.
func (f *fakes) read(t require.TestingT, name string) string {
	data, err := os.ReadFile(filepath.Join(f.state, name))
	if os.IsNotExist(err) {
		return ""
	}
	require.NoError(t, err)
	return string(data)
}

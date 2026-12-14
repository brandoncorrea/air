//go:build live

package supervisor_test

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// This test runs the supervisor under launchd on this Mac, beside the live mayor, so
// every name in it is a stand-in and it touches only what it started (O1). It starts
// real sessions on Haiku, so it stays out of make check. Run it by hand:
//
//	go test -tags live -run TestLive -v -timeout 20m ./supervisor
const (
	liveLabel = "air.supervisor.live-test"
	liveMayor = "air-supervisor-live-test-mayor"
	// The session writes what its commands see of the variable to the file named.
	livePrompt = `Run this with the Bash tool, then reply ok: ` +
		`echo "watchdog=$CLAUDE_CODE_RETRY_WATCHDOG" >%q`
	// Two mayor checks, two minutes apart, and a margin.
	liveWait = 5 * time.Minute
)

type liveSupervisor struct {
	env      []string
	logs     string
	plist    string
	service  string
	watchdog string    // the file its mayor writes the variable to
	sessions []session // every mayor it started, for the cleanup
}

func TestLiveSupervisorStartsItsMayorWithTheRetryWatchdogReplacesItWhenKilledAndUninstallsCleanly(t *testing.T) {
	s := newLiveSupervisor(t)

	s.run(t, "install.sh")
	group := s.supervisorPID(t)
	t.Logf("the supervisor is running as pid %d", group)
	first := s.waitForMayor(t, nil)
	t.Logf("it started mayor session %s, pid %d", first.SessionID, *first.PID)
	s.requireCaffeinateHeldBy(t, group)
	s.requireRetryWatchdog(t)

	require.NoError(t, syscall.Kill(*first.PID, syscall.SIGKILL))
	killed := time.Now()
	replacement := s.waitForMayor(t, first.PID)
	t.Logf("mayor session %s, pid %d, was running %v after the kill",
		replacement.SessionID, *replacement.PID, time.Since(killed).Round(time.Second))

	s.run(t, "uninstall.sh")
	require.Error(t, exec.CommandContext(t.Context(), "launchctl", "print", s.service).Run(),
		"the agent was still loaded")
	require.NoFileExists(t, s.plist)
	require.Eventually(t, func() bool {
		return exec.CommandContext(t.Context(), "pgrep", "-g", strconv.Itoa(group)).Run() != nil
	}, time.Minute, time.Second, "a process the supervisor started was still running")
	for _, mayor := range s.sessions {
		_, running := liveSession(t, mayor.SessionID)
		require.False(t, running, "mayor session %s was still running", mayor.SessionID)
	}
}

func newLiveSupervisor(t *testing.T) *liveSupervisor {
	t.Helper()
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	checkout, err := exec.CommandContext(t.Context(), "git", "rev-parse", "--show-toplevel").Output()
	require.NoError(t, err)
	watchdog := filepath.Join(t.TempDir(), "watchdog")
	prompt := fmt.Sprintf(livePrompt, watchdog)
	s := &liveSupervisor{
		watchdog: watchdog,
		env: append(os.Environ(),
			"AIR_SUPERVISOR_LABEL="+liveLabel,
			"AIR_CHECKOUT="+strings.TrimSpace(string(checkout)),
			"AIR_MAYOR_NAME="+liveMayor,
			"AIR_MAYOR_PROMPT="+prompt,
			"AIR_MAYOR_CATCH_UP_PROMPT="+prompt,
			"AIR_MAYOR_MODEL=haiku",
			"AIR_REMOTE_CONTROL=/bin/sleep 86400",
		),
		logs:    filepath.Join(home, "Library", "Logs", liveLabel),
		plist:   filepath.Join(home, "Library", "LaunchAgents", liveLabel+".plist"),
		service: fmt.Sprintf("gui/%d/%s", os.Getuid(), liveLabel),
	}
	require.NoFileExists(t, s.plist, "another live test's agent is installed")
	// A killed run reaches no cleanup, and launchd would keep the supervisor running.
	// Before cleanUp is registered, which boots out liveLabel: this refuses the real one.
	require.NoError(t, guardInstallation(t, s.env, liveLabel))
	t.Cleanup(func() { s.cleanUp(t) })
	return s
}

func (s *liveSupervisor) run(t *testing.T, script string) {
	t.Helper()
	cmd, err := scriptCommand(t.Context(), s.env, script)
	require.NoError(t, err)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func (s *liveSupervisor) supervisorPID(t *testing.T) int {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "launchctl", "print", s.service).Output()
	require.NoError(t, err)
	match := regexp.MustCompile(`(?m)^\s*pid = (\d+)$`).FindStringSubmatch(string(out))
	require.NotNil(t, match, "launchctl print gave no pid:\n%s", out)
	pid, err := strconv.Atoi(match[1])
	require.NoError(t, err)
	return pid
}

// waitForMayor waits for the mayor the supervisor recorded to be running under a pid
// other than the one given, and returns it.
func (s *liveSupervisor) waitForMayor(t *testing.T, notPID *int) session {
	t.Helper()
	var mayor session
	require.Eventually(t, func() bool {
		record, err := os.ReadFile(filepath.Join(s.logs, "mayor"))
		if err != nil {
			return false
		}
		running, ok := liveSession(t, strings.Fields(string(record))[0])
		if !ok || (notPID != nil && *running.PID == *notPID) {
			return false
		}
		mayor = running
		return true
	}, liveWait, 5*time.Second, "no mayor was running")
	require.Equal(t, liveMayor, mayor.Name)
	if !slices.ContainsFunc(s.sessions, func(known session) bool { return known.ID == mayor.ID }) {
		s.sessions = append(s.sessions, mayor)
	}
	return mayor
}

func (s *liveSupervisor) requireCaffeinateHeldBy(t *testing.T, group int) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "pgrep", "-g", strconv.Itoa(group), "caffeinate").Output()
	require.NoError(t, err, "no caffeinate in the supervisor's process group")
	assertions, err := exec.CommandContext(t.Context(), "pmset", "-g", "assertions").Output()
	require.NoError(t, err)
	holder := fmt.Sprintf("pid %s(caffeinate)", strings.TrimSpace(string(out)))
	for line := range strings.Lines(string(assertions)) {
		if strings.Contains(line, holder) && strings.Contains(line, "PreventSystemSleep") {
			return
		}
	}
	t.Fatalf("%s held no PreventSystemSleep assertion:\n%s", holder, assertions)
}

func (s *liveSupervisor) requireRetryWatchdog(t *testing.T) {
	t.Helper()
	var written []byte
	require.Eventually(t, func() bool {
		data, err := os.ReadFile(s.watchdog)
		written = data
		return err == nil && len(data) > 0
	}, liveWait, 5*time.Second, "the mayor wrote nothing")
	require.Equal(t, "watchdog=1\n", string(written))
}

// liveSession finds a session claude lists with a process.
func liveSession(t *testing.T, sessionID string) (session, bool) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "claude", "agents", "--json").Output()
	require.NoError(t, err)
	var sessions []session
	require.NoError(t, json.Unmarshal(out, &sessions))
	for _, listed := range sessions {
		if listed.SessionID == sessionID && listed.PID != nil {
			return listed, true
		}
	}
	return session{}, false
}

// cleanUp unloads the agent and removes what the test made, then stops and removes
// each mayor the supervisor started, by the session it recorded.
func (s *liveSupervisor) cleanUp(t *testing.T) {
	t.Helper()
	if log, err := os.ReadFile(filepath.Join(s.logs, "supervisor.log")); err == nil {
		t.Logf("the supervisor's log:\n%s", log)
	}
	if exec.Command("launchctl", "print", s.service).Run() == nil {
		require.NoError(t, exec.Command("launchctl", "bootout", s.service).Run())
	}
	if recorded, ok := s.recordedMayor(t); ok {
		s.sessions = append(s.sessions, recorded)
	}
	for _, path := range []string{s.plist, s.logs} {
		require.NoError(t, os.RemoveAll(path))
	}
	for _, mayor := range s.sessions {
		for _, command := range []string{"stop", "rm"} {
			if out, err := exec.Command("claude", command, mayor.ID).CombinedOutput(); err != nil {
				t.Logf("claude %s %s: %s", command, mayor.ID, out)
			}
		}
	}
}

// recordedMayor finds the mayor in the supervisor's record among every session claude
// knows, stopped ones included, if the test has not seen it yet.
func (s *liveSupervisor) recordedMayor(t *testing.T) (session, bool) {
	t.Helper()
	record, err := os.ReadFile(filepath.Join(s.logs, "mayor"))
	if err != nil {
		return session{}, false
	}
	sessionID := strings.Fields(string(record))[0]
	out, err := exec.Command("claude", "agents", "--json", "--all").Output()
	require.NoError(t, err)
	var sessions []session
	require.NoError(t, json.Unmarshal(out, &sessions))
	for _, known := range sessions {
		seen := slices.ContainsFunc(s.sessions, func(mayor session) bool { return mayor.ID == known.ID })
		if known.SessionID == sessionID && !seen {
			return known, true
		}
	}
	return session{}, false
}

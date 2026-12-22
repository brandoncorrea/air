//go:build live

package supervisor_test

import (
	"context"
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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This test runs the supervisor under launchd on this Mac, beside the live mayor, so
// every name in it is a stand-in and it touches only what it started (O1). It starts
// real sessions on Haiku, so make check lints it but never runs it. Run it by hand:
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

func TestLiveSupervisorStartsItsMayorWithTheRetryWatchdogResumesItKilledBetweenTurnsAndUninstallsCleanly(t *testing.T) {
	s := newLiveSupervisor(t)

	s.run(t, "install.sh")
	group := s.supervisorPID(t)
	t.Logf("the supervisor is running as pid %d", group)
	first := s.waitForMayor(t, nil)
	t.Logf("it started mayor session %s, pid %d", first.SessionID, *first.PID)
	s.requireCaffeinateHeldBy(t, group)
	s.requireRetryWatchdog(t)
	waitForTurnToEnd(t, first)

	resumes, err := s.resumes(first)
	require.NoError(t, err)
	require.NoError(t, syscall.Kill(*first.PID, syscall.SIGKILL))
	killed := time.Now()
	s.waitForResume(t, first, resumes)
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
		_, running, err := liveSession(t.Context(), mayor.SessionID)
		require.NoError(t, err)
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
			"AIR_MAYOR_EFFORT=low",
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
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		record, err := os.ReadFile(filepath.Join(s.logs, "mayor"))
		require.NoError(c, err)
		running, ok, err := liveSession(t.Context(), strings.Fields(string(record))[0])
		require.NoError(c, err)
		require.True(c, ok)
		require.False(c, notPID != nil && *running.PID == *notPID)
		mayor = running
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

// resumes counts the lines in which the supervisor logged that it resumed the mayor given.
func (s *liveSupervisor) resumes(mayor session) (int, error) {
	log, err := os.ReadFile(filepath.Join(s.logs, "supervisor.log"))
	resumed := fmt.Sprintf("resumed mayor %s (session %s) ", liveMayor, mayor.SessionID)
	return strings.Count(string(log), resumed), err
}

// waitForResume waits for the supervisor to log a resume of the mayor given, beyond the
// count of them given: claude restarting the mayor itself would log none.
func (s *liveSupervisor) waitForResume(t *testing.T, mayor session, before int) {
	t.Helper()
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		after, err := s.resumes(mayor)
		require.NoError(c, err)
		require.Greater(c, after, before)
	}, liveWait, 5*time.Second, "the supervisor logged no resume of mayor session %s", mayor.SessionID)
}

// waitForTurnToEnd waits for claude to list the mayor idle. claude restarts a session
// killed partway through a turn itself, which leaves the supervisor nothing to resume.
func waitForTurnToEnd(t *testing.T, mayor session) {
	t.Helper()
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		sessions, err := listSessions(t.Context())
		require.NoError(c, err)
		require.True(c, slices.ContainsFunc(sessions, func(listed session) bool {
			return listed.SessionID == mayor.SessionID && listed.Status == "idle"
		}))
	}, liveWait, time.Second, "mayor session %s never ended its turn", mayor.SessionID)
}

// listSessions lists the sessions claude agents --json does, with the flags given.
func listSessions(ctx context.Context, flags ...string) ([]session, error) {
	out, err := exec.CommandContext(ctx, "claude", append([]string{"agents", "--json"}, flags...)...).Output()
	if err != nil {
		return nil, err
	}
	var sessions []session
	err = json.Unmarshal(out, &sessions)
	return sessions, err
}

// liveSession finds a session claude lists with a process.
func liveSession(ctx context.Context, sessionID string) (session, bool, error) {
	sessions, err := listSessions(ctx)
	if err != nil {
		return session{}, false, err
	}
	for _, listed := range sessions {
		if listed.SessionID == sessionID && listed.PID != nil {
			return listed, true, nil
		}
	}
	return session{}, false, nil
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
	sessions, err := listSessions(context.Background(), "--all")
	require.NoError(t, err)
	for _, known := range sessions {
		seen := slices.ContainsFunc(s.sessions, func(mayor session) bool { return mayor.ID == known.ID })
		if known.SessionID == sessionID && !seen {
			return known, true
		}
	}
	return session{}, false
}

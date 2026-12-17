package supervisor_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// soon bounds a wait for the supervisor to act. The longest, for five runs of Remote
	// Control, took 42 s with the package's tests running at once, as a Mac's load rose
	// from 53 to 98 (air-zdp).
	soon = time.Minute
	// exitTimeout is how long launchd waits after SIGTERM before it kills a job
	// (air-tq7.11 D8).
	exitTimeout = 20 * time.Second
	tick        = 20 * time.Millisecond
)

// runningRemoteControl stands in for Remote Control that outlasts any wait, so one a stop
// leaves behind is still running when a test looks for it.
const runningRemoteControl = "remote-control 600"

// supervisor is supervise.sh running against the fakes, under stand-in settings.
type supervisor struct {
	*fakes

	checkout string
	settings map[string]string
	cmd      *exec.Cmd
	exited   chan error
	stopped  bool
}

// startSupervisor starts supervise.sh with remoteControl standing in for Remote Control,
// offline unless prepare brings it online, after prepare has set the fakes' state.
func startSupervisor(t *testing.T, remoteControl string, prepare ...func(*testing.T, *fakes)) *supervisor {
	t.Helper()
	readScripts(t)
	s := &supervisor{
		fakes:    newFakes(t),
		checkout: t.TempDir(),
		settings: standInSettings(t),
		exited:   make(chan error, 1),
	}
	// Offline, each check of the mayor ends at once. A stop waits for the check in
	// progress, and the first online starts the mayor in some 50 processes: a stop that
	// came during one took 33 s on a busy Mac (air-zdp).
	s.touch(t, "offline")
	for _, change := range prepare {
		change(t, s.fakes)
	}
	env := append(s.env(t), "AIR_CHECKOUT="+s.checkout, "AIR_REMOTE_CONTROL="+remoteControl)
	for key, value := range s.settings {
		env = append(env, key+"="+value)
	}
	log, err := os.Create(filepath.Join(s.state, "supervisor.log"))
	require.NoError(t, err)
	defer log.Close()
	// Registered before the stop, so it ends what that leaves behind.
	group := guard(t, nil, `read -r group; read -r _; kill -s KILL -- "-$group"`)

	// Not CommandContext: its SIGKILL at the test's end would beat the SIGTERM in stop.
	s.cmd = exec.Command("sh", "supervise.sh")
	s.cmd.Env = env
	s.cmd.Stdout = log
	s.cmd.Stderr = log
	// Its own process group, so the guard can end all of it.
	s.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, s.cmd.Start())
	go func() { s.exited <- s.cmd.Wait() }()
	t.Cleanup(func() { s.stop(t) })
	_, err = fmt.Fprintln(group, s.cmd.Process.Pid)
	require.NoError(t, err)
	return s
}

// stop stops the supervisor as launchd does, with SIGTERM, and waits for it to exit.
func (s *supervisor) stop(t *testing.T) {
	t.Helper()
	if s.stopped {
		return
	}
	s.stopped = true
	select {
	case err := <-s.exited:
		t.Logf("the supervisor had exited: %v", err)
		return
	default:
	}
	require.NoError(t, s.cmd.Process.Signal(syscall.SIGTERM))
	select {
	case err := <-s.exited:
		t.Logf("the supervisor exited: %v", err)
	case <-time.After(exitTimeout):
		require.NoError(t, s.cmd.Process.Kill())
		t.Fatalf("the supervisor was still running %v after SIGTERM, when launchd would kill it", exitTimeout)
	}
}

func (s *supervisor) log(t require.TestingT) string {
	return s.read(t, "supervisor.log")
}

// remoteControlRuns are the lines the Remote Control stand-in logged, its directory, its pid
// and its parent's, one for each time it started.
func (s *supervisor) remoteControlRuns(t require.TestingT) []string {
	return slices.Collect(strings.Lines(s.read(t, "remote-control.runs")))
}

func TestSuperviseHoldsTheMacAwakeOnACPowerWhileItRuns(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, runningRemoteControl)

	want := fmt.Sprintf("-s -w %d\n", s.cmd.Process.Pid)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.Equal(c, want, s.read(c, "caffeinate.calls"))
	}, soon, tick)
}

// online lets the supervisor's checks reach the mayor.
func online(t *testing.T, f *fakes) {
	t.Helper()
	require.NoError(t, os.Remove(filepath.Join(f.state, "offline")))
}

func TestSuperviseChecksTheMayorEveryTwoMinutes(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, runningRemoteControl, online)

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, strings.Count(s.read(c, "sleep.calls"), "\n"), 2)
	}, soon, tick)
	for pause := range strings.Lines(s.read(t, "sleep.calls")) {
		require.Equal(t, "120\n", pause)
	}
	require.Equal(t, standInMayor, s.sessions(t)[0].Name)
}

func TestSuperviseRestartsRemoteControlInTheCheckoutAfterItExits(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, "remote-control")

	// Wait for both: it logs the restart after the run begins, so either may come first.
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, len(s.remoteControlRuns(t)), 2)
		require.Contains(c, s.log(t), "): it exited with status 0")
	}, soon, tick)
	for _, run := range s.remoteControlRuns(t) {
		require.True(t, strings.HasPrefix(run, s.checkout+" "), run)
	}
	require.Contains(t, s.log(t), "): the supervisor started")
}

func TestSuperviseLeavesNothingRunningOnceStopped(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, runningRemoteControl)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.Len(c, s.remoteControlRuns(c), 1)
	}, soon, tick)

	s.stop(t)

	require.Eventually(t, func() bool {
		return errors.Is(syscall.Kill(-s.cmd.Process.Pid, 0), syscall.ESRCH)
	}, soon, tick, "a process the supervisor started was still running")
}

func TestSuperviseKeepsCheckingTheMayorAfterACheckFails(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, runningRemoteControl, online)
	s.touch(t, "agents-fails")

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, strings.Count(s.log(c), "could not list the sessions"), 2)
	}, soon, tick)
}

func TestSuperviseWritesRemoteControlsOutputToItsOwnLog(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, runningRemoteControl)
	remoteControlLog := filepath.Join(s.settings["AIR_SUPERVISOR_DIR"], "remote-control.log")

	require.Eventually(t, func() bool {
		output, err := os.ReadFile(remoteControlLog)
		return err == nil && string(output) == "Remote Control is ready\n"
	}, soon, tick)
	require.NotContains(t, s.log(t), "Remote Control is ready")
}

func TestSupervisePausesBeforeRestartingRemoteControl(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, "remote-control")

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, len(s.remoteControlRuns(c)), 5)
	}, soon, tick)
	runs := s.remoteControlRuns(t)
	// Only the pauses of Remote Control's parent count. The mayor loop's are as long, and came
	// often enough on a busy Mac to pass a supervisor that never paused here (air-hkh).
	fields := strings.Fields(runs[0])
	remoteControlKeeper := fields[len(fields)-1]
	// Read after the runs: a pause is logged before the restart it precedes.
	pauses := strings.Count(s.read(t, "sleep.calls."+remoteControlKeeper), "120\n")
	require.LessOrEqual(t, len(runs), pauses+1)
}

// terminalServes makes the Remote Control stand-in refuse, as one does while a terminal one
// serves the folder.
func terminalServes(t *testing.T, f *fakes) { f.touch(t, "remote-control-served") }

func TestSuperviseDoesNotLogARestartWhileATerminalRemoteControlServesTheCheckout(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, runningRemoteControl, terminalServes)

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, len(s.remoteControlRuns(c)), 3)
	}, soon, tick)
	assert.Equal(t, 1, strings.Count(s.log(t), "started remote control"))
	assert.NotContains(t, s.log(t), "it exited")
	assert.Equal(t, 1, strings.Count(s.log(t), "a terminal remote control serves the checkout; trying again every 120s"))
	// Each start waits a minute to see whether it is refused again.
	assert.Contains(t, s.read(t, "sleep.calls"), "60\n")
}

func TestSuperviseStartsRemoteControlOnceNoTerminalOneServesTheCheckout(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, runningRemoteControl, terminalServes)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, len(s.remoteControlRuns(c)), 2)
	}, soon, tick)

	require.NoError(t, os.Remove(filepath.Join(s.state, "remote-control-served")))

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.Contains(c, s.log(c), "): no terminal remote control serves the folder now")
	}, soon, tick)
	runs := len(s.remoteControlRuns(t))
	// It runs on: no run follows the one that started.
	// On the test's goroutine, as require.Never's condition runs elsewhere.
	for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end); time.Sleep(tick) {
		require.LessOrEqual(t, len(s.remoteControlRuns(t)), runs+1)
	}
}

func TestSuperviseLogsTheStatusRemoteControlExitsWith(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, "false")

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.Contains(c, s.log(c), "it exited with status 1")
	}, soon, tick)
}

func TestSuperviseStopsWaitingToSeeIfRemoteControlIsRefusedOnceItIsNot(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, "remote-control", terminalServes)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, len(s.remoteControlRuns(c)), 2)
	}, soon, tick)
	require.NoError(t, os.Remove(filepath.Join(s.state, "remote-control-served")))
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.Contains(c, s.log(c), "it exited with status 0")
	}, soon, tick)

	waits := strings.Count(s.read(t, "sleep.calls"), "60\n")
	runs := len(s.remoteControlRuns(t))
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, len(s.remoteControlRuns(c)), runs+3)
	}, soon, tick)

	// One wait may have begun before the run that showed it was no longer refused.
	require.LessOrEqual(t, strings.Count(s.read(t, "sleep.calls"), "60\n"), waits+1)
}

func TestSuperviseDoesNotLogAStartForARunThatFailsAfterARefusal(t *testing.T) {
	t.Parallel()
	s := startSupervisor(t, "remote-control", terminalServes)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.GreaterOrEqual(c, len(s.remoteControlRuns(c)), 2)
	}, soon, tick)
	s.touch(t, "remote-control-fails")
	require.NoError(t, os.Remove(filepath.Join(s.state, "remote-control-served")))

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.Contains(c, s.log(c), "it exited with status 1")
	}, soon, tick)
	require.NotContains(t, s.log(t), "no terminal remote control serves the folder now")
}

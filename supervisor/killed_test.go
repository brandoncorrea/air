package supervisor_test

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// guard runs script in a shell that outlives this test binary however it dies, having a
// process group of its own. The script's reads see the end of its stdin, which is what is
// returned, when the test ends or the binary dies.
func guard(t *testing.T, env []string, script string, args ...string) io.Writer {
	t.Helper()
	// A script's last command may find nothing left to do.
	cmd := exec.Command("sh", append([]string{"-c", script + " || :", "sh"}, args...)...)
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		require.NoError(t, stdin.Close())
		require.NoError(t, cmd.Wait())
	})
	return stdin
}

// uninstallOnceReleased uninstalls the supervisor under the label it is given, removes
// the mayor it recorded from claude's list, by that mayor's session id, and then removes
// its logs. It keeps the logs, and so the record, of a mayor it could not stop.
const uninstallOnceReleased = `read -r _
AIR_SUPERVISOR_LABEL=$1 sh uninstall.sh || exit 0
logs=$HOME/Library/Logs/$1
if [ -f "$logs/mayor" ]; then
  read -r session _ <"$logs/mayor"
  id=$(claude agents --json --all | jq -r --arg session "$session" \
    '.[] | select(.sessionId == $session) | .id')
  [ -z "$id" ] || claude rm "$id"
fi
rm -rf "$logs"`

// guardInstallation uninstalls the supervisor under label, which stops the mayor it
// started, and removes that mayor and the logs, once the test ends or its binary dies. It
// refuses the real label before it starts anything.
func guardInstallation(t *testing.T, env []string, label string) error {
	t.Helper()
	if err := refuseRealLabel(label); err != nil {
		return err
	}
	guard(t, env, uninstallOnceReleased, label)
	return nil
}

// hangs is set in a test binary that is to start a supervisor and wait to be killed.
const hangs = "AIR_TEST_HANGS_WITH_A_SUPERVISOR"

func TestKillingTheTestBinaryLeavesNothingItsSupervisorStartedRunning(t *testing.T) {
	t.Parallel()
	if os.Getenv(hangs) != "" {
		hangWithASupervisor(t)
		return
	}
	binary := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	// The killed binary removes no temporary directory, so they go in one this test removes.
	binary.Env = append(os.Environ(), hangs+"=1", "TMPDIR="+t.TempDir())
	// Its own group, to kill as Ctrl-C or a timeout would: with all that is in it.
	binary.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// Never written to: the binary exits, and cleans up, if this test dies first.
	_, err := binary.StdinPipe()
	require.NoError(t, err)
	stdout, err := binary.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, binary.Start())
	line, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err, line)
	var group int
	_, err = fmt.Sscanf(line, "supervisor %d\n", &group)
	require.NoError(t, err, line)
	// Only a guard that failed leaves the group anything to kill.
	t.Cleanup(func() {
		if err := syscall.Kill(-group, syscall.SIGKILL); !errors.Is(err, syscall.ESRCH) {
			require.NoError(t, err)
		}
	})

	require.NoError(t, syscall.Kill(-group, 0), "the supervisor led no process group")
	require.NoError(t, syscall.Kill(-binary.Process.Pid, syscall.SIGKILL))
	require.Error(t, binary.Wait())

	require.Eventually(t, func() bool {
		return errors.Is(syscall.Kill(-group, 0), syscall.ESRCH)
	}, soon, tick, "process group "+strconv.Itoa(group)+" was still running")
}

// hangWithASupervisor starts a supervisor, says which once Remote Control is up, and
// waits for its stdin to close.
func hangWithASupervisor(t *testing.T) {
	t.Helper()
	s := startSupervisor(t, runningRemoteControl)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		require.Len(c, s.remoteControlRuns(c), 1)
	}, soon, tick)
	fmt.Println("supervisor", s.cmd.Process.Pid)
	_, err := io.Copy(io.Discard, os.Stdin)
	require.NoError(t, err)
}

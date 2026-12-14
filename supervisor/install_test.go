package supervisor_test

import (
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const standInLabel = "test.air.supervisor"

// launchAgent is what a launchd agent's property list says.
type launchAgent struct {
	Label                string
	ProgramArguments     []string
	EnvironmentVariables map[string]string
	RunAtLoad            bool
	KeepAlive            bool
	StandardOutPath      string
	StandardErrorPath    string
}

// plistNode is an element of a property list.
type plistNode struct {
	XMLName xml.Name
	Text    string      `xml:",chardata"`
	Nodes   []plistNode `xml:",any"`
}

// entries maps a dict's keys to their values, which follow them.
func (n plistNode) entries() map[string]plistNode {
	entries := map[string]plistNode{}
	for i := 0; i+1 < len(n.Nodes); i += 2 {
		entries[n.Nodes[i].Text] = n.Nodes[i+1]
	}
	return entries
}

func readLaunchAgent(t *testing.T, path string) launchAgent {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var plist plistNode
	require.NoError(t, xml.Unmarshal(data, &plist))
	require.Len(t, plist.Nodes, 1)
	dict := plist.Nodes[0].entries()

	agent := launchAgent{
		Label:                dict["Label"].Text,
		EnvironmentVariables: map[string]string{},
		RunAtLoad:            dict["RunAtLoad"].XMLName.Local == "true",
		KeepAlive:            dict["KeepAlive"].XMLName.Local == "true",
		StandardOutPath:      dict["StandardOutPath"].Text,
		StandardErrorPath:    dict["StandardErrorPath"].Text,
	}
	for _, argument := range dict["ProgramArguments"].Nodes {
		agent.ProgramArguments = append(agent.ProgramArguments, argument.Text)
	}
	for key, value := range dict["EnvironmentVariables"].entries() {
		agent.EnvironmentVariables[key] = value.Text
	}
	return agent
}

// installation runs install.sh and uninstall.sh against the fakes.
type installation struct {
	*fakes

	settings map[string]string
}

// newInstallation sets every setting to a stand-in, as O1 asks.
func newInstallation(t *testing.T) *installation {
	t.Helper()
	return &installation{fakes: newFakes(t), settings: map[string]string{
		"AIR_SUPERVISOR_LABEL":      standInLabel,
		"AIR_CHECKOUT":              newCheckout(t),
		"AIR_MAYOR_NAME":            standInMayor,
		"AIR_MAYOR_PROMPT":          "Reply ok.",
		"AIR_MAYOR_CATCH_UP_PROMPT": "Reply caught up.",
		"AIR_MAYOR_MODEL":           "haiku",
		"AIR_REMOTE_CONTROL":        "remote-control 60",
	}}
}

func (i *installation) install(t *testing.T) {
	t.Helper()
	out, err := i.runScript(t, "install.sh")
	require.NoError(t, err, out)
}

func (i *installation) uninstall(t *testing.T) {
	t.Helper()
	out, err := i.runScript(t, "uninstall.sh")
	require.NoError(t, err, out)
}

func (i *installation) runScript(t *testing.T, script string) (string, error) {
	t.Helper()
	return run(t, i.environ(t), script)
}

// environ is what the scripts run with: the fakes and the settings.
func (i *installation) environ(t *testing.T) []string {
	t.Helper()
	env := i.env(t)
	for key, value := range i.settings {
		env = append(env, key+"="+value)
	}
	return env
}

// keepMayor runs keep-mayor.sh as the installed agent would, with its environment.
func (i *installation) keepMayor(t *testing.T) {
	t.Helper()
	env := []string{"FAKE_STATE=" + i.state}
	for key, value := range readLaunchAgent(t, i.plist()).EnvironmentVariables {
		env = append(env, key+"="+value)
	}
	out, err := run(t, env, "keep-mayor.sh")
	require.NoError(t, err, out)
}

func (i *installation) plist() string {
	return filepath.Join(i.home, "Library", "LaunchAgents", standInLabel+".plist")
}

// path is the PATH the scripts run with.
func (i *installation) path(t *testing.T) string {
	t.Helper()
	for _, variable := range i.env(t) {
		if path, ok := strings.CutPrefix(variable, "PATH="); ok {
			return path
		}
	}
	t.Fatal("the fakes set no PATH")
	return ""
}

func TestInstallLoadsAnAgentThatKeepsTheSupervisorRunningFromLogin(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)

	i.install(t)

	logs := filepath.Join(i.home, "Library", "Logs", standInLabel)
	require.Equal(t, launchAgent{
		Label:            standInLabel,
		ProgramArguments: []string{"/bin/sh", resolved(t, "supervise.sh")},
		EnvironmentVariables: map[string]string{
			"PATH":                      i.path(t),
			"AIR_CHECKOUT":              i.settings["AIR_CHECKOUT"],
			"AIR_SUPERVISOR_DIR":        logs,
			"AIR_MAYOR_NAME":            standInMayor,
			"AIR_MAYOR_PROMPT":          "Reply ok.",
			"AIR_MAYOR_CATCH_UP_PROMPT": "Reply caught up.",
			"AIR_MAYOR_MODEL":           "haiku",
			"AIR_MAYOR_MAX_AGE_SECONDS": "86400",
			"AIR_REMOTE_CONTROL":        "remote-control 60",
		},
		RunAtLoad:         true,
		KeepAlive:         true,
		StandardOutPath:   filepath.Join(logs, "supervisor.log"),
		StandardErrorPath: filepath.Join(logs, "supervisor.log"),
	}, readLaunchAgent(t, i.plist()))
	require.DirExists(t, logs)
	require.Contains(t, i.read(t, "launchctl.calls"),
		fmt.Sprintf("bootstrap gui/%d %s\n", os.Getuid(), i.plist()))
}

// resolved is a file's absolute path with no symlink in it.
func resolved(t *testing.T, path string) string {
	t.Helper()
	absolute, err := filepath.Abs(path)
	require.NoError(t, err)
	real, err := filepath.EvalSymlinks(absolute)
	require.NoError(t, err)
	return real
}

func TestInstallGivesTheAgentTheResolvedPathOfAScriptRunThroughASymlink(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	link := filepath.Join(t.TempDir(), "supervisor")
	require.NoError(t, os.Symlink(resolved(t, "."), link))

	out, err := i.runScript(t, filepath.Join(link, "install.sh"))

	require.NoError(t, err, out)
	require.Equal(t, []string{"/bin/sh", resolved(t, "supervise.sh")},
		readLaunchAgent(t, i.plist()).ProgramArguments)
}

func TestInstallKeepsSettingsThatXMLWouldReadAsMarkup(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.settings["AIR_MAYOR_PROMPT"] = "Reply <ok> & stop."

	i.install(t)

	require.Equal(t, "Reply <ok> & stop.",
		readLaunchAgent(t, i.plist()).EnvironmentVariables["AIR_MAYOR_PROMPT"])
}

// standInService is the stand-in agent's name in launchctl.
func standInService() string {
	return fmt.Sprintf("gui/%d/%s", os.Getuid(), standInLabel)
}

// stoppedAfterTheLongestWait are the launchctl calls that find the agent, boot it out, and
// wait as long as the scripts do for it to stop: 15 prints that list it, then one that
// doesn't.
func stoppedAfterTheLongestWait() string {
	return "print " + standInService() + "\nbootout " + standInService() + "\n" +
		strings.Repeat("print "+standInService()+"\n", 16)
}

func TestInstallReplacesTheAgentOnceItHasStopped(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.touch(t, "loaded")
	i.agentTakesPrintsToStop(t, 15)

	i.install(t)

	require.Equal(t, stoppedAfterTheLongestWait()+
		fmt.Sprintf("bootstrap gui/%d %s\n", os.Getuid(), i.plist()), i.read(t, "launchctl.calls"))
	require.Equal(t, strings.Repeat("2\n", 15), i.read(t, "sleep.calls"))
}

// agentTakesPrintsToStop keeps the agent listed for so many prints after its bootout.
func (i *installation) agentTakesPrintsToStop(t *testing.T, prints int) {
	t.Helper()
	path := filepath.Join(i.state, "stop-prints")
	require.NoError(t, os.WriteFile(path, []byte(strconv.Itoa(prints)), 0o600))
}

// 16 prints outlast the 15 pauses of two seconds install.sh waits.
func TestInstallGivesUpOnAnAgentThatTakesOver30SecondsToStop(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.touch(t, "loaded")
	i.agentTakesPrintsToStop(t, 16)

	out, err := i.runScript(t, "install.sh")

	require.Error(t, err)
	require.Contains(t, out,
		standInLabel+" had not stopped 30 s after bootout; install again once it has")
	require.NotContains(t, i.read(t, "launchctl.calls"), "bootstrap")
}

func TestInstallRunsTheRealMayorFromTheMainCheckoutByDefault(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.settings = nil
	// These are the real names, so only the stand-in launchctl may see them (O1).
	launchctl := exec.CommandContext(t.Context(), "sh", "-c", "command -v launchctl")
	launchctl.Env = i.env(t)
	found, err := launchctl.Output()
	require.NoError(t, err)
	standIn, err := filepath.Abs(filepath.Join("testdata", "bin", "launchctl"))
	require.NoError(t, err)
	require.Equal(t, standIn+"\n", string(found))

	i.install(t)

	worktrees, err := exec.CommandContext(t.Context(), "git", "worktree", "list", "--porcelain").Output()
	require.NoError(t, err)
	mainCheckout := strings.TrimPrefix(strings.SplitN(string(worktrees), "\n", 2)[0], "worktree ")
	settings := readLaunchAgent(t,
		filepath.Join(i.home, "Library", "LaunchAgents", "air.supervisor.plist")).EnvironmentVariables
	require.Equal(t, mainCheckout, settings["AIR_CHECKOUT"])
	require.Equal(t, "air-mayor", settings["AIR_MAYOR_NAME"])
	require.Equal(t, "/mayor", settings["AIR_MAYOR_PROMPT"])
	require.Equal(t, "The supervisor resumed you after you stopped while idle. "+
		"Read what changed while you were stopped: the beads in flight, each one's phase, "+
		"and the mailbox files newer than your last turn. Act on what is new, restart the "+
		"stall watcher if agents are working, then end your turn.",
		settings["AIR_MAYOR_CATCH_UP_PROMPT"])
	require.Empty(t, settings["AIR_MAYOR_MODEL"])
	require.Equal(t, "86400", settings["AIR_MAYOR_MAX_AGE_SECONDS"])
	require.Equal(t, "claude remote-control --permission-mode bypassPermissions",
		settings["AIR_REMOTE_CONTROL"])
}

func TestUninstallStopsTheAgentAndOnlyTheMayorItStarted(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.install(t)
	i.keepMayor(t)
	started := i.sessions(t)[0]
	i.setSessions(t, append(i.sessions(t), mayorTheOwnerStarted())...)

	i.uninstall(t)

	require.Contains(t, i.read(t, "launchctl.calls"),
		"bootout "+standInService()+"\n")
	var stops [][]string
	for _, c := range i.claudeCalls(t) {
		if c.Args[0] == "stop" {
			stops = append(stops, c.Args)
		}
	}
	require.Equal(t, [][]string{{"stop", started.ID}}, stops)
	require.NoFileExists(t, i.plist())
}

func TestUninstallGivesUpOnAnAgentThatTakesOver30SecondsToStop(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.install(t)
	i.keepMayor(t)
	i.agentTakesPrintsToStop(t, 16)

	out, err := i.runScript(t, "uninstall.sh")

	require.Error(t, err)
	require.Contains(t, out,
		standInLabel+" had not stopped 30 s after bootout; uninstall again once it has")
	require.NotContains(t, i.read(t, "claude.calls"), `"stop"`)
	require.FileExists(t, i.plist(), "so that uninstalling again finishes")
}

func TestUninstallWaitsForTheAgentToStopBeforeReadingWhichMayorItStarted(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.install(t)
	require.NoError(t, os.Remove(filepath.Join(i.state, "launchctl.calls")))
	i.agentTakesPrintsToStop(t, 15)

	i.uninstall(t)

	require.Equal(t, stoppedAfterTheLongestWait(), i.read(t, "launchctl.calls"))
	require.Equal(t, strings.Repeat("2\n", 15), i.read(t, "sleep.calls"))
}

func TestUninstallFinishesWhenWhatItWouldStopHasStopped(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.install(t)
	i.keepMayor(t)
	i.stopSessions(t)
	i.uninstall(t)

	i.uninstall(t)

	require.NoFileExists(t, i.plist())
}

func TestUninstallReportsAMayorItCouldNotStop(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.install(t)
	i.keepMayor(t)
	started := i.sessions(t)[0]
	i.touch(t, "agents-fails")

	out, err := i.runScript(t, "uninstall.sh")

	require.Error(t, err)
	require.Contains(t, out, "could not stop the mayor (session "+started.SessionID+")")
}

// A test guards what it installs, so that a killed run leaves no mayor for the next to
// take as its own.
func TestTheGuardOfAnInstallationStopsItsMayorAndRemovesItsLogs(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)

	t.Run("a test that guards, then installs", func(t *testing.T) {
		// With no label set, so only the one it is given can name what it uninstalls.
		guardInstallation(t, i.env(t), standInLabel)
		i.install(t)
		i.keepMayor(t)
	})

	require.Nil(t, i.sessions(t)[0].PID, "the mayor was still running")
	require.NoFileExists(t, i.plist())
	require.NoDirExists(t, filepath.Join(i.home, "Library", "Logs", standInLabel))
}

func TestTheGuardOfAnInstallationKeepsTheRecordOfAMayorItCouldNotStop(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.install(t)
	i.keepMayor(t)
	i.touch(t, "agents-fails")

	t.Run("a test that guards", func(t *testing.T) {
		guardInstallation(t, i.environ(t), standInLabel)
	})

	require.FileExists(t, filepath.Join(i.home, "Library", "Logs", standInLabel, "mayor"))
}

// uninstall.sh takes no label to mean the real supervisor's (O1).
func TestTheGuardOfAnInstallationWithNoLabelUninstallsNothing(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	readScripts(t)
	cmd := exec.CommandContext(t.Context(), "sh", "-c", uninstallOnceReleased, "sh", "")
	cmd.Env = i.env(t)

	out, err := cmd.CombinedOutput()

	require.Error(t, err, string(out))
	require.Empty(t, i.read(t, "launchctl.calls"))
}

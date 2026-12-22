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
		"AIR_MAYOR_EFFORT":          "low",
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
			"AIR_MAYOR_EFFORT":          "low",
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

func TestInstallRunsTheMayorFromTheMainCheckoutByDefault(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	delete(i.settings, "AIR_CHECKOUT")

	i.install(t)

	worktrees, err := exec.CommandContext(t.Context(), "git", "worktree", "list", "--porcelain").Output()
	require.NoError(t, err)
	mainCheckout := strings.TrimPrefix(strings.SplitN(string(worktrees), "\n", 2)[0], "worktree ")
	settings := readLaunchAgent(t, i.plist()).EnvironmentVariables
	require.Equal(t, mainCheckout, settings["AIR_CHECKOUT"])
	require.Equal(t, "86400", settings["AIR_MAYOR_MAX_AGE_SECONDS"])
}

func TestInstallHasTheMayorStartedOnOpusAtHighEffortByDefault(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	delete(i.settings, "AIR_MAYOR_MODEL")
	delete(i.settings, "AIR_MAYOR_EFFORT")
	i.install(t)

	i.keepMayor(t)

	require.Equal(t, []string{
		"--bg", "-n", standInMayor, "--permission-mode", "bypassPermissions",
		"--model", "opus", "--effort", "high", "Reply ok.",
	}, i.startOfTheMayor(t))
}

func TestInstallKeepsAnEmptyModelAndEffortWhichLeaveOutTheirFlags(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	i.settings["AIR_MAYOR_MODEL"] = ""
	i.settings["AIR_MAYOR_EFFORT"] = ""
	i.install(t)

	i.keepMayor(t)

	require.Equal(t, []string{
		"--bg", "-n", standInMayor, "--permission-mode", "bypassPermissions", "Reply ok.",
	}, i.startOfTheMayor(t))
}

// startOfTheMayor is the arguments of the one call that started a session.
func (i *installation) startOfTheMayor(t *testing.T) []string {
	t.Helper()
	var starts [][]string
	for _, c := range i.claudeCalls(t) {
		if c.Args[0] == "--bg" {
			starts = append(starts, c.Args)
		}
	}
	require.Len(t, starts, 1)
	return starts[0]
}

func TestNoTestRunsInstallOrUninstallUnderTheRealLabel(t *testing.T) {
	t.Parallel()
	for _, script := range []string{"install.sh", "uninstall.sh"} {
		for name, settings := range map[string][]string{
			"with no label":            nil,
			"with an empty label":      {"AIR_SUPERVISOR_LABEL="},
			"under the real label":     {"AIR_SUPERVISOR_LABEL=" + realLabel},
			"under it in another case": {"AIR_SUPERVISOR_LABEL=Air.Supervisor"},
			"under a path to it":       {"AIR_SUPERVISOR_LABEL=./" + realLabel},
			"under its log directory":  {"AIR_SUPERVISOR_LABEL=" + realLabel + "/"},
		} {
			t.Run(script+" "+name, func(t *testing.T) {
				t.Parallel()
				i := newInstallation(t)

				_, err := run(t, append(i.env(t), settings...), script)

				require.ErrorContains(t, err, "a test may not act under AIR_SUPERVISOR_LABEL")
				require.Empty(t, i.read(t, "launchctl.calls"))
			})
		}
	}
}

func TestNoTestInstallsWithTheRealMayorsSettings(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ setting, value string }{
		"under no name":                      {"AIR_MAYOR_NAME", ""},
		"under the mayor's name":             {"AIR_MAYOR_NAME", realMayor},
		"with no prompt":                     {"AIR_MAYOR_PROMPT", ""},
		"with the mayor's prompt":            {"AIR_MAYOR_PROMPT", realPrompt},
		"with the mayor's prompt and more":   {"AIR_MAYOR_PROMPT", " " + realPrompt + " take over"},
		"with no Remote Control command":     {"AIR_REMOTE_CONTROL", ""},
		"with the real Remote Control":       {"AIR_REMOTE_CONTROL", realRemoteControl},
		"with the real one by its path":      {"AIR_REMOTE_CONTROL", "/opt/bin/claude remote-control"},
		"with the real one wrapped":          {"AIR_REMOTE_CONTROL", "caffeinate -i claude remote-control"},
		"with no catch-up prompt":            {"AIR_MAYOR_CATCH_UP_PROMPT", ""},
		"with the default catch-up and more": {"AIR_MAYOR_CATCH_UP_PROMPT", "Note this. " + realCatchUp},
		"with a catch-up that runs /mayor":   {"AIR_MAYOR_CATCH_UP_PROMPT", realPrompt + " take over"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			i := newInstallation(t)
			i.settings[c.setting] = c.value

			_, err := i.runScript(t, "install.sh")

			require.ErrorContains(t, err, "a test may not install with "+c.setting)
			require.Empty(t, i.read(t, "launchctl.calls"))
		})
	}
}

// copyNamingStandIns copies a script, naming each stand-in where it names a real value, so
// that its defaults can be watched without running anything under them.
func copyNamingStandIns(t *testing.T, script string, standIns map[string]string) string {
	t.Helper()
	readScripts(t)
	original, err := os.ReadFile(script)
	require.NoError(t, err)
	renamed := string(original)
	for value, standIn := range standIns {
		require.Contains(t, renamed, value)
		renamed = strings.ReplaceAll(renamed, value, standIn)
	}
	copied := filepath.Join(t.TempDir(), script)
	require.NoError(t, os.WriteFile(copied, []byte(renamed), 0o600))
	return copied
}

// runCopy runs a copy from copyNamingStandIns, which names no real value to refuse.
func (i *installation) runCopy(t *testing.T, path string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "sh", path)
	cmd.Env = i.environ(t)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestInstallAndUninstallDefaultToTheRealSupervisorAndMayor(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)
	for _, setting := range []string{
		"AIR_SUPERVISOR_LABEL", "AIR_MAYOR_NAME", "AIR_MAYOR_PROMPT", "AIR_REMOTE_CONTROL",
		"AIR_MAYOR_CATCH_UP_PROMPT",
	} {
		delete(i.settings, setting)
	}

	out, err := i.runCopy(t, copyNamingStandIns(t, "install.sh", map[string]string{
		realLabel:         standInLabel,
		realMayor:         standInMayor,
		realPrompt:        "Reply ok.",
		realRemoteControl: "remote-control 60",
		// What the default tells a resumed mayor to do.
		"Act on what is new, restart the stall watcher": "Do nothing",
	}))

	require.NoError(t, err, out)
	agent := readLaunchAgent(t, i.plist())
	require.Equal(t, standInLabel, agent.Label)
	require.Equal(t, standInMayor, agent.EnvironmentVariables["AIR_MAYOR_NAME"])
	require.Equal(t, "Reply ok.", agent.EnvironmentVariables["AIR_MAYOR_PROMPT"])
	require.Equal(t, "remote-control 60", agent.EnvironmentVariables["AIR_REMOTE_CONTROL"])
	require.Equal(t, strings.Replace(realCatchUp,
		"Act on what is new, restart the stall watcher", "Do nothing", 1),
		agent.EnvironmentVariables["AIR_MAYOR_CATCH_UP_PROMPT"])

	out, err = i.runCopy(t, copyNamingStandIns(t, "uninstall.sh",
		map[string]string{realLabel: standInLabel}))

	require.NoError(t, err, out)
	require.Contains(t, i.read(t, "launchctl.calls"), "bootout "+standInService()+"\n")
	require.NoFileExists(t, i.plist())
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
func TestTheGuardOfAnInstallationRemovesOnlyItsMayorAndItsLogs(t *testing.T) {
	t.Parallel()
	i := newInstallation(t)

	t.Run("a test that guards, then installs", func(t *testing.T) {
		// With no label set, so only the one it is given can name what it uninstalls.
		require.NoError(t, guardInstallation(t, i.env(t), standInLabel))
		i.install(t)
		i.keepMayor(t)
		i.setSessions(t, append(i.sessions(t), mayorTheOwnerStarted())...)
	})

	require.Equal(t, []session{mayorTheOwnerStarted()}, i.sessions(t))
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
		require.NoError(t, guardInstallation(t, i.environ(t), standInLabel))
	})

	require.FileExists(t, filepath.Join(i.home, "Library", "Logs", standInLabel, "mayor"))
}

func TestNoTestGuardsAnInstallationUnderTheRealLabel(t *testing.T) {
	t.Parallel()
	for name, label := range map[string]string{
		"with no label":            "",
		"under the real label":     realLabel,
		"under it in another case": "Air.Supervisor",
		"under a path to it":       "./" + realLabel,
		"under its log directory":  realLabel + "/",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			i := newInstallation(t)

			t.Run("a test that guards", func(t *testing.T) {
				err := guardInstallation(t, i.env(t), label)

				require.ErrorContains(t, err, "a test may not act under AIR_SUPERVISOR_LABEL")
			})

			require.Empty(t, i.read(t, "launchctl.calls"))
		})
	}
}

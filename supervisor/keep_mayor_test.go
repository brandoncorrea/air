package supervisor_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const standInMayor = "stand-in-mayor"

// keeper runs keep-mayor.sh against the fakes, under stand-in settings.
type keeper struct {
	*fakes

	checkout string
	settings map[string]string
}

func newKeeper(t *testing.T) *keeper {
	t.Helper()
	return &keeper{
		fakes:    newFakes(t),
		checkout: newCheckout(t),
		settings: standInSettings(t),
	}
}

// standInSettings are the settings a test runs the supervisor's mayor under, never
// the real mayor's.
func standInSettings(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"AIR_SUPERVISOR_DIR":        t.TempDir(),
		"AIR_MAYOR_NAME":            standInMayor,
		"AIR_MAYOR_PROMPT":          "Reply ok.",
		"AIR_MAYOR_CATCH_UP_PROMPT": "Reply caught up.",
		"AIR_MAYOR_MODEL":           "haiku",
		"AIR_MAYOR_EFFORT":          "low",
		"AIR_MAYOR_MAX_AGE_SECONDS": "86400",
	}
}

func (k *keeper) keepMayor(t *testing.T) (string, error) {
	t.Helper()
	env := append(k.env(t), "AIR_CHECKOUT="+k.checkout)
	for key, value := range k.settings {
		env = append(env, key+"="+value)
	}
	return run(t, env, "keep-mayor.sh")
}

func (k *keeper) mustKeepMayor(t *testing.T) string {
	t.Helper()
	log, err := k.keepMayor(t)
	require.NoError(t, err, log)
	return log
}

// startArgs are the arguments that start the stand-in mayor.
func startArgs() []string {
	return []string{
		"--bg", "-n", standInMayor, "--permission-mode", "bypassPermissions",
		"--model", "haiku", "--effort", "low", "Reply ok.",
	}
}

// actions are the calls that change a session: all but listing them.
func (k *keeper) actions(t *testing.T) []call {
	t.Helper()
	var calls []call
	for _, c := range k.claudeCalls(t) {
		if c.Args[0] != "agents" {
			calls = append(calls, c)
		}
	}
	return calls
}

func TestKeepMayorStartsAMayorInTheCheckoutWhenNoneIsRunning(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)

	log := k.mustKeepMayor(t)

	require.Equal(t, []call{{Cwd: k.checkout, Args: startArgs()}}, k.actions(t))
	require.Contains(t, log,
		"started mayor stand-in-mayor (session 00010000-0000-4000-8000-000000000000): none was running")
}

// mayorTheOwnerStarted is a live mayor the supervisor has no record of starting.
func mayorTheOwnerStarted() session {
	pid := 4242
	return session{
		ID:        "0000beef",
		SessionID: "0000beef-0000-4000-8000-000000000000",
		Name:      standInMayor,
		PID:       &pid,
		Status:    "idle",
	}
}

func TestKeepMayorLeavesARunningMayorItDidNotStartAlone(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.aMayorAgesADay()
	k.mustKeepMayor(t)
	k.stopSessions(t)
	k.setSessions(t, append(k.sessions(t), mayorTheOwnerStarted())...)

	log := k.mustKeepMayor(t)

	require.Len(t, k.actions(t), 1)
	require.Empty(t, log)
}

func TestKeepMayorStartsNoMayorWhenItCannotListTheSessions(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.touch(t, "agents-fails")

	log, err := k.keepMayor(t)

	require.Error(t, err)
	require.Empty(t, k.actions(t))
	require.Contains(t, log, "Error: daemon unreachable")
	require.Contains(t, log, "could not list the sessions")
}

func TestKeepMayorStartsNoMayorWhileOffline(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.touch(t, "offline")

	log := k.mustKeepMayor(t)

	require.Empty(t, k.actions(t))
	require.Empty(t, log)
}

func TestKeepMayorStartsNoMayorWhenItCannotListTheSessionsAfterAResume(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	k.mustKeepMayor(t)
	k.stopSessions(t)
	k.touch(t, "agents-fail-after-resume")

	log, err := k.keepMayor(t)

	require.Error(t, err)
	require.Contains(t, log, "could not list the sessions")
	require.NotContains(t, log, "could not resume", "it cannot tell whether the resume worked")
	actions := k.actions(t)
	require.Len(t, actions, 2, "the first start and the resume")
	require.Equal(t, "--resume", actions[1].Args[0])
}

func TestKeepMayorStartsNoMayorWhenItCannotListTheSessionsAfterStoppingOne(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	k.aMayorAgesADay()
	k.mustKeepMayor(t)
	k.touch(t, "agents-fail-after-stop")

	log, err := k.keepMayor(t)

	require.Error(t, err)
	require.Contains(t, log, "could not list the sessions")
	actions := k.actions(t)
	require.Len(t, actions, 2, "the first start and the stop")
	require.Equal(t, "stop", actions[1].Args[0])
}

func TestKeepMayorStartsNoMayorWhileOneRunsUnderItsName(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	owners := mayorTheOwnerStarted()
	owners.ListingsWithoutPID = 1 // it comes up after the check first lists the sessions
	k.setSessions(t, owners)

	log := k.mustKeepMayor(t)

	require.Empty(t, k.actions(t))
	require.Contains(t, log,
		"did not start mayor stand-in-mayor: session "+owners.SessionID+" is running under that name")
}

func TestKeepMayorStartsAFreshMayorWhenItsMayorCannotBeResumed(t *testing.T) {
	t.Parallel()
	for name, knobs := range map[string][]string{
		"once the resume returns": nil,
		"once the resume fails":   {"resume-fails"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newKeeper(t)
			k.mustKeepMayor(t)
			lost := k.sessions(t)[0]
			k.setSessions(t) // claude no longer knows it, so resuming it starts nothing
			for _, knob := range knobs {
				k.touch(t, knob)
			}

			log := k.mustKeepMayor(t)

			actions := k.actions(t)
			require.Len(t, actions, 3)
			require.Equal(t, startArgs(), actions[2].Args)
			require.Contains(t, log,
				"could not resume mayor stand-in-mayor (session "+lost.SessionID+")")
			require.Contains(t, log, "): its last one could not be resumed")
			require.Equal(t, strings.Repeat("10\n", 6), k.read(t, "sleep.calls"),
				"it waits a minute for the session to come up, looking every 10s")
		})
	}
}

func TestKeepMayorWaitsForTheMayorItResumesToComeUp(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	k.mustKeepMayor(t)
	k.stopSessions(t)
	late := k.sessions(t)[0]
	late.ListingsWithoutPID = 1 // claude lists it once without its pid after the resume
	k.setSessions(t, late)

	log := k.mustKeepMayor(t)

	require.Len(t, k.actions(t), 2, "the first start and the resume")
	require.Contains(t, log, "resumed mayor stand-in-mayor (session "+late.SessionID+") ")
	require.Equal(t, "10\n", k.read(t, "sleep.calls"), "it stops looking once it sees the pid")
}

func TestKeepMayorKeepsTheMayorItResumedWhenTheResumeFailsYetWakesIt(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	k.mustKeepMayor(t)
	k.stopSessions(t)
	woken := k.sessions(t)[0]
	k.touch(t, "resume-fails")

	log := k.mustKeepMayor(t)

	require.Len(t, k.actions(t), 2, "the first start and the resume")
	require.Contains(t, log, "resumed mayor stand-in-mayor (session "+woken.SessionID+") ")
}

func TestKeepMayorStartsAMayorWhenTheOneUnderItsNameHasNoProcess(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	blocked := mayorTheOwnerStarted()
	blocked.PID = nil
	k.setSessions(t, blocked)

	k.mustKeepMayor(t)

	require.Equal(t, []call{{Cwd: k.checkout, Args: startArgs()}}, k.actions(t))
}

func TestKeepMayorStartsAMayorWhileOnlySessionsUnderOtherNamesRun(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	implementer := mayorTheOwnerStarted()
	implementer.Name = "impl-air-1"
	k.setSessions(t, implementer)

	k.mustKeepMayor(t)

	require.Equal(t, []call{{Cwd: k.checkout, Args: startArgs()}}, k.actions(t))
}

// aMayorAgesADay makes any mayor the supervisor started count as having run a day.
func (k *keeper) aMayorAgesADay() {
	k.settings["AIR_MAYOR_MAX_AGE_SECONDS"] = "0"
}

func TestKeepMayorReplacesTheMayorItStartedOnceItHasRunADay(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.aMayorAgesADay()
	k.mustKeepMayor(t)
	old := k.sessions(t)[0]

	log := k.mustKeepMayor(t)

	actions := k.actions(t)
	require.Len(t, actions, 3)
	require.Equal(t, []string{"stop", old.ID}, actions[1].Args)
	require.Equal(t, startArgs(), actions[2].Args)
	require.Contains(t, log, "stopped mayor stand-in-mayor (session "+old.SessionID+"): it had run a day")
	require.Contains(t, log, "): its last one had run a day")
}

func TestKeepMayorWaitsForTheMayorToEndItsTurnBeforeReplacingIt(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.aMayorAgesADay()
	k.mustKeepMayor(t)
	busy := k.sessions(t)
	busy[0].Status = "busy"
	k.setSessions(t, busy...)

	log := k.mustKeepMayor(t)

	require.Len(t, k.actions(t), 1)
	require.Empty(t, log)
}

func TestKeepMayorKeepsTheMayorItStartedForADay(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.mustKeepMayor(t)

	log := k.mustKeepMayor(t)

	require.Len(t, k.actions(t), 1)
	require.Empty(t, log)
}

func TestKeepMayorStartsAFreshMayorRatherThanResumeOneThatHasRunADay(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.aMayorAgesADay()
	k.mustKeepMayor(t)
	k.stopSessions(t)

	log := k.mustKeepMayor(t)

	actions := k.actions(t)
	require.Len(t, actions, 2)
	require.Equal(t, startArgs(), actions[1].Args)
	require.Contains(t, log, "): its last one had run a day")
}

func TestKeepMayorReportsAMayorItCouldNotStart(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.touch(t, "start-fails")

	log, err := k.keepMayor(t)

	require.Error(t, err)
	require.Contains(t, log, "Error: not logged in")
	require.True(t, strings.HasSuffix(log, " could not start mayor stand-in-mayor\n"), log)
}

func TestKeepMayorReportsAMayorItCouldNotResume(t *testing.T) {
	t.Parallel()

	k := newKeeper(t)
	k.mustKeepMayor(t)
	stopped := k.sessions(t)[0]
	k.stopSessions(t)
	k.touch(t, "start-fails")

	log, err := k.keepMayor(t)

	require.Error(t, err)
	require.Contains(t, log, "could not resume mayor stand-in-mayor (session "+stopped.SessionID+")")
}

func TestKeepMayorLeavesOutTheFlagOfAnEmptySetting(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		setting string
		kept    []string
	}{
		"no model":  {"AIR_MAYOR_MODEL", []string{"--effort", "low"}},
		"no effort": {"AIR_MAYOR_EFFORT", []string{"--model", "haiku"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newKeeper(t)
			k.settings[c.setting] = ""

			k.mustKeepMayor(t)

			require.Equal(t, slices.Concat(
				[]string{"--bg", "-n", standInMayor, "--permission-mode", "bypassPermissions"},
				c.kept, []string{"Reply ok."},
			), k.actions(t)[0].Args)
		})
	}
}

func TestKeepMayorRecordsNoMayorWhoseSessionItCannotFind(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	k.touch(t, "start-unlisted")

	log, err := k.keepMayor(t)

	require.Error(t, err)
	require.Contains(t, log, "could not find the session of mayor stand-in-mayor (id 00010000)")
	require.NoError(t, os.Remove(filepath.Join(k.state, "start-unlisted")))
	require.Contains(t, k.mustKeepMayor(t), "): none was running")
}

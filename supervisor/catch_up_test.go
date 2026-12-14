package supervisor_test

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// stoppedWithNothingToCatchUpOn starts the mayor and stops it with no bead in flight
// and no mail since its last turn, and returns its session id.
func (k *keeper) stoppedWithNothingToCatchUpOn(t *testing.T) string {
	t.Helper()
	k.mustKeepMayor(t)
	session := k.sessions(t)[0].SessionID
	k.stopSessions(t)
	k.setBeads(t, "open")
	out, err := exec.CommandContext(t.Context(), "git", "init", "--quiet", k.checkout).CombinedOutput()
	require.NoError(t, err, string(out))
	k.mail(t, time.Now().Add(-time.Hour))
	k.writeTranscript(t, session, time.Now().Add(-time.Minute))
	return session
}

// setBeads sets the beads in the checkout, one with each status.
func (k *keeper) setBeads(t *testing.T, statuses ...string) {
	t.Helper()
	type bead struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	beads := make([]bead, len(statuses))
	for i, status := range statuses {
		beads[i] = bead{ID: fmt.Sprintf("air-%d", i+1), Status: status}
	}
	data, err := json.Marshal(beads)
	require.NoError(t, err)
	dir := filepath.Join(k.checkout, ".beads")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "issues.json"), data, 0o600))
}

// mail writes a file to a mailbox, as an agent writes to the mayor, at the given time.
func (k *keeper) mail(t *testing.T, at time.Time) {
	t.Helper()
	mailbox := filepath.Join(k.checkout, ".git", "mail", "air-1")
	require.NoError(t, os.MkdirAll(mailbox, 0o700))
	path := filepath.Join(mailbox, at.UTC().Format("20060102T150405Z")+"-implementer-handover.md")
	require.NoError(t, os.WriteFile(path, nil, 0o600))
	require.NoError(t, os.Chtimes(path, at, at))
}

// writeTranscript writes the mayor's transcript where claude keeps it, as of its last
// turn.
func (k *keeper) writeTranscript(t *testing.T, session string, lastTurn time.Time) {
	t.Helper()
	path := k.transcript(session)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, nil, 0o600))
	require.NoError(t, os.Chtimes(path, lastTurn, lastTurn))
}

// transcript is where claude keeps a session's transcript, in a folder named after the
// checkout.
func (k *keeper) transcript(session string) string {
	return filepath.Join(k.home, ".claude", "projects", "-checkout", session+".jsonl")
}

func TestKeepMayorResumesTheMayorItStartedWithNoPromptWhenItHasNothingToCatchUpOn(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	session := k.stoppedWithNothingToCatchUpOn(t)

	log := k.mustKeepMayor(t)

	require.Equal(t, []call{{Cwd: k.checkout, Args: []string{"--resume", session, "--bg"}}},
		k.actions(t)[1:])
	require.Contains(t, log, "resumed mayor stand-in-mayor (session "+session+") with no prompt: it had stopped")
}

// requireResumedToCatchUp requires that the check resumed the mayor with the catch-up
// prompt.
func (k *keeper) requireResumedToCatchUp(t *testing.T, session string) {
	t.Helper()
	require.Equal(t, []call{{Cwd: k.checkout, Args: []string{
		"--resume", session, "--bg", "Reply caught up.",
	}}}, k.actions(t)[1:])
}

func TestKeepMayorTellsTheMayorItResumesToCatchUpOnABeadInFlight(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"in_progress", "in_review"} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			k := newKeeper(t)
			session := k.stoppedWithNothingToCatchUpOn(t)
			k.setBeads(t, "open", status, "closed")

			k.mustKeepMayor(t)

			k.requireResumedToCatchUp(t, session)
		})
	}
}

func TestKeepMayorTellsTheMayorItResumesToCatchUpOnMailSinceItsLastTurn(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	session := k.stoppedWithNothingToCatchUpOn(t)
	k.mail(t, time.Now())

	k.mustKeepMayor(t)

	k.requireResumedToCatchUp(t, session)
}

func TestKeepMayorTellsTheMayorItResumesToCatchUpWhenItCannotTell(t *testing.T) {
	t.Parallel()
	for name, hide := range map[string]func(k *keeper) error{
		"the beads cannot be listed": func(k *keeper) error {
			return os.RemoveAll(filepath.Join(k.checkout, ".beads"))
		},
		"the mailboxes cannot be found": func(k *keeper) error {
			return os.RemoveAll(filepath.Join(k.checkout, ".git", "mail"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newKeeper(t)
			session := k.stoppedWithNothingToCatchUpOn(t)
			require.NoError(t, hide(k))

			log := k.mustKeepMayor(t)

			k.requireResumedToCatchUp(t, session)
			require.Contains(t, log, "resumed mayor stand-in-mayor (session "+session+") to catch up: it had stopped")
		})
	}
}

// Unlike bd and find, nothing reports a missing transcript, so the check logs only the
// resume.
func TestKeepMayorTellsTheMayorItResumesToCatchUpWhenItCannotFindItsTranscript(t *testing.T) {
	t.Parallel()
	k := newKeeper(t)
	session := k.stoppedWithNothingToCatchUpOn(t)
	require.NoError(t, os.Remove(k.transcript(session)))

	log := k.mustKeepMayor(t)

	k.requireResumedToCatchUp(t, session)
	require.Regexp(t,
		`^\S+ resumed mayor stand-in-mayor \(session `+session+`\) to catch up: it had stopped\n$`, log)
}

package mutationlock_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	"bwawan.com/air/internal/mutationlock"
)

// asCommand, set in its environment, has this test binary run as the command does, so
// a test can start runs as processes of their own.
const asCommand = "MUTATIONLOCK_TEST_AS_COMMAND"

func TestMain(m *testing.M) {
	if os.Getenv(asCommand) != "" {
		err := mutationlock.Run(context.Background(), os.Args[1:], os.Stderr)
		slog.Error("cannot run the command", "error", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// gitEnv isolates git from this machine's configuration.
func gitEnv() []string {
	return []string{
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	}
}

// newRepo returns a git repository with a commit, so a worktree can be added to it.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "start")
	return dir
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), gitEnv()...)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

// run returns a run of the command in dir that runs args, not yet started. The test's
// end kills it.
func run(t *testing.T, dir string, args ...string) *exec.Cmd {
	t.Helper()
	self, err := os.Executable()
	require.NoError(t, err)
	cmd := exec.CommandContext(t.Context(), self, args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), asCommand+"=1"), gitEnv()...)
	return cmd
}

// startHolder starts a run of cat in dir and returns once it holds the lock: the cat
// has echoed a line. Its argument, -, is there for the holder's name to carry.
func startHolder(t *testing.T, dir string) *exec.Cmd {
	t.Helper()
	holder := run(t, dir, "cat", "-")
	stdin, err := holder.StdinPipe()
	require.NoError(t, err)
	stdout, err := holder.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, holder.Start())

	_, err = io.WriteString(stdin, "held\n")
	require.NoError(t, err)
	line, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "held\n", line)
	return holder
}

// reap waits for a run that was killed.
func reap(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	var exitErr *exec.ExitError
	assert.ErrorAs(t, cmd.Wait(), &exitErr)
}

func TestARunInAnotherWorktreeWaitsForTheRunThatHoldsTheLock(t *testing.T) {
	t.Parallel()
	repo := newRepo(t)
	worktree := filepath.Join(t.TempDir(), "other")
	git(t, repo, "worktree", "add", "-q", "--detach", worktree)
	holder := startHolder(t, repo)
	t.Cleanup(func() { reap(t, holder) })

	waiter := run(t, worktree, "true")
	stderr, err := waiter.StderrPipe()
	require.NoError(t, err)
	require.NoError(t, waiter.Start())
	t.Cleanup(func() { reap(t, waiter) })
	line, err := bufio.NewReader(stderr).ReadString('\n')

	require.NoError(t, err)
	require.Equal(t, fmt.Sprintf("Waiting for the mutation lock, held by cat - (pid %d, in %s)\n",
		holder.Process.Pid, filepath.Base(repo)), line)
}

func TestTakesAtOnceTheLockOfARunThatWasKilled(t *testing.T) {
	t.Parallel()
	repo := newRepo(t)
	holder := startHolder(t, repo)
	require.NoError(t, holder.Process.Kill())
	reap(t, holder)

	next := run(t, repo, "true")
	stderr, err := next.StderrPipe()
	require.NoError(t, err)
	require.NoError(t, next.Start())
	line, err := bufio.NewReader(stderr).ReadString('\n')

	require.ErrorIs(t, err, io.EOF)
	require.Empty(t, line)
	require.NoError(t, next.Wait())
}

func TestRefusesARunWithNoCommand(t *testing.T) {
	t.Parallel()

	err := mutationlock.Run(t.Context(), nil, io.Discard)

	require.EqualError(t, err, "usage: mutationlock <command> [<argument>...]")
}

// A run that can't find the lock mustn't run without it.
func TestRefusesToRunOutsideAGitRepository(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	cmd := run(t, dir, "touch", "ran")
	cmd.Env = append(cmd.Env, "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))

	out, err := cmd.CombinedOutput()

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	require.Contains(t, string(out), "find the repository's git directory")
	require.NoFileExists(t, filepath.Join(dir, "ran"))
}

// In this process, unlike the tests that start runs, so that mutation testing, which
// counts only what a package's tests run themselves, sees what Run does up to the exec.
// Not parallel: it changes to the repository it runs in.
func TestSaysWhyItCannotRunACommandTheSystemCannotExecute(t *testing.T) {
	repo := newRepo(t)
	junk := filepath.Join(repo, "junk")
	require.NoError(t, os.WriteFile(junk, []byte("not a program\n"), 0o700))
	t.Chdir(repo)

	err := mutationlock.Run(t.Context(), []string{junk}, io.Discard)

	require.ErrorIs(t, err, unix.ENOEXEC)
	require.ErrorContains(t, err, "run "+junk)
}

func TestRunsTheCommandWithItsArgumentsAndThisRunsEnvironment(t *testing.T) {
	t.Parallel()
	repo := newRepo(t)

	out, err := run(t, repo, "printenv", asCommand).Output()

	require.NoError(t, err)
	require.Equal(t, "1\n", string(out))
}

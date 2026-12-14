package mutationlock

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/sys/unix"
)

// repository is where a run is: the git directory every worktree of the repository
// shares, and the top of the run's worktree.
type repository struct {
	gitDir   string
	worktree string
}

// Run takes the mutation lock of the repository it runs in, which every worktree of the
// repository shares, and then runs the command args name in place of this process. The
// command, and every process it starts, holds the lock until they have all ended. Run
// returns only when it can't run the command, saying why.
func Run(ctx context.Context, args []string, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: mutationlock <command> [<argument>...]")
	}
	command, err := exec.LookPath(args[0])
	if err != nil {
		return err
	}
	repo, err := locate(ctx, stderr)
	if err != nil {
		return err
	}

	holder := fmt.Sprintf("%s (pid %d, in %s)",
		strings.Join(args, " "), os.Getpid(), filepath.Base(repo.worktree))
	lock, err := Take(filepath.Join(repo.gitDir, "mutation.lock"), holder, stderr)
	if err != nil {
		return err
	}
	// Go opens a file to close on exec, and the command must keep this one. Left open
	// if exec fails, it closes as this process exits.
	if _, err := unix.FcntlInt(lock.Fd(), unix.F_SETFD, 0); err != nil {
		return fmt.Errorf("pass the mutation lock to the command: %w", err)
	}
	err = unix.Exec(command, args, os.Environ())
	// Past the exec, or the collector may finalize lock, unused since Fd, and close the
	// descriptor the command was to hold the lock by.
	runtime.KeepAlive(lock)
	return fmt.Errorf("run %s: %w", command, err)
}

func locate(ctx context.Context, stderr io.Writer) (repository, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--path-format=absolute",
		"--git-common-dir", "--show-toplevel")
	cmd.Stderr = stderr
	out, err := cmd.Output()
	if err != nil {
		return repository{}, fmt.Errorf("find the repository's git directory: %w", err)
	}
	gitDir, worktree, _ := strings.Cut(strings.TrimSuffix(string(out), "\n"), "\n")
	return repository{gitDir: gitDir, worktree: worktree}, nil
}

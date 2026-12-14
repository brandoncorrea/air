package protectedpaths

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// regularFile is how git ls-tree -z begins a regular file's entry. A symlink, an
// executable, a folder or a submodule at the path begins otherwise.
const regularFile = "100644 blob "

// Read reads what the branch at head changes from where it left base. Git only reads the
// branch's commits: nothing in them runs.
func Read(ctx context.Context, base, head string) (Change, error) {
	baseCommit, err := commitOf(ctx, base)
	if err != nil {
		return Change{}, err
	}
	headCommit, err := commitOf(ctx, head)
	if err != nil {
		return Change{}, err
	}
	mergeBase, err := git(ctx, "merge-base", baseCommit, headCommit)
	if err != nil {
		return Change{}, err
	}
	mergeBase = strings.TrimSpace(mergeBase)

	// -z prints each path raw; without it, git quotes one that isn't plain ASCII.
	names, err := git(ctx, "diff-tree", "-r", "-z", "--name-only", mergeBase, headCommit)
	if err != nil {
		return Change{}, err
	}
	before, err := pendingAt(ctx, mergeBase)
	if err != nil {
		return Change{}, err
	}
	after, err := pendingAt(ctx, headCommit)
	if err != nil {
		return Change{}, err
	}
	// --full-tree: the path is from the repository's root, whatever folder this runs in.
	settings, err := git(ctx, "ls-tree", "--full-tree", "-z", headCommit, "--", sharedSettings)
	if err != nil {
		return Change{}, err
	}
	return Change{
		SettingsReplaced: isNotOneRegularFile(settings),
		Paths:            strings.FieldsFunc(names, func(r rune) bool { return r == 0 }),
		Pending:          Versions{Before: before, After: after},
	}, nil
}

// isNotOneRegularFile reports whether git ls-tree -z lists, at one path, anything but
// nothing or one regular file. A tree can hold a path twice, and a merge keeps the last.
func isNotOneRegularFile(listing string) bool {
	entries := strings.Count(listing, "\x00")
	return entries > 1 || entries == 1 && !strings.HasPrefix(listing, regularFile)
}

// commitOf resolves a revision to its commit's id once, so every later read sees the same
// commit, and one that looks like an option is refused rather than run as one.
func commitOf(ctx context.Context, revision string) (string, error) {
	commit, err := git(ctx, "rev-parse", "--verify", revision+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("%q names no commit: %w", revision, err)
	}
	return strings.TrimSpace(commit), nil
}

func pendingAt(ctx context.Context, commit string) (Version, error) {
	entry, err := git(ctx, "ls-tree", "-z", commit, "--", pendingList)
	if err != nil {
		return Version{}, err
	}
	blobAndPath, isRegularFile := strings.CutPrefix(entry, regularFile)
	if !isRegularFile {
		return Version{}, nil
	}
	blob, _, _ := strings.Cut(blobAndPath, "\t")
	// cat-file prints the blob as stored: no filter or textconv runs on it.
	text, err := git(ctx, "cat-file", "blob", blob)
	if err != nil {
		return Version{}, err
	}
	return Version{Text: text, IsRegularFile: true}, nil
}

func git(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

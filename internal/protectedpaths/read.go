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
	settings, err := lsTree(ctx, headCommit, "--", sharedSettings)
	if err != nil {
		return Change{}, err
	}
	duplicates, err := duplicatesAt(ctx, headCommit)
	if err != nil {
		return Change{}, err
	}
	return Change{
		SettingsReplaced: firstEntryIsNotARegularFile(settings),
		Paths:            strings.FieldsFunc(names, func(r rune) bool { return r == 0 }),
		Pending:          Versions{Before: before, After: after},
		Duplicates:       duplicates,
	}, nil
}

// firstEntryIsNotARegularFile reports whether git ls-tree -z lists an entry at one path,
// the first of which isn't a regular file. Judge refuses a second as a duplicate
// (air-tq7.19 D1).
func firstEntryIsNotARegularFile(listing string) bool {
	return listing != "" && !strings.HasPrefix(listing, regularFile)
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
	entry, err := lsTree(ctx, commit, "--", pendingList)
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

// duplicatesAt lists each path at which the commit's tree holds more than one entry, a
// file and a folder with one name included.
func duplicatesAt(ctx context.Context, commit string) ([]string, error) {
	// -t lists each folder as well as what it holds.
	listing, err := lsTree(ctx, "-r", "-t", "--name-only", commit)
	if err != nil {
		return nil, err
	}
	entries := map[string]int{}
	var duplicates []string
	for _, path := range strings.FieldsFunc(listing, func(r rune) bool { return r == 0 }) {
		entries[path]++
		if entries[path] == 2 {
			duplicates = append(duplicates, path)
		}
	}
	return duplicates, nil
}

// lsTree runs git ls-tree -z from the repository's root: without --full-tree, Git reads
// a path as relative to the folder this runs in, and lists only that folder.
func lsTree(ctx context.Context, args ...string) (string, error) {
	return git(ctx, append([]string{"ls-tree", "--full-tree", "-z"}, args...)...)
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

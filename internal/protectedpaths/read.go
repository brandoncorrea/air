package protectedpaths

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// regularFile is how git ls-tree -z begins a regular file's entry. A symlink, an
// executable, a folder or a submodule at the path begins otherwise.
const regularFile = "100644 blob "

// gitlinkMode is the mode of a submodule's entry.
const gitlinkMode = "160000"

// fsckReportLine is how Git writes what git fsck finds wrong with an object, after a
// prefix Git may translate: "object <id>: <message id>: <message>".
var fsckReportLine = regexp.MustCompile(`object ([0-9a-f]+): (\w+): `)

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
	// --ignore-submodules=none: else a .gitmodules in this checkout hides a gitlink it marks ignore = all.
	changes, err := git(ctx, "diff-tree", "-r", "-z", "--raw", "--no-abbrev", "--ignore-submodules=none", mergeBase, headCommit)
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
	reports, err := fsckReportsOfWhatHeadAdds(ctx, mergeBase, headCommit)
	if err != nil {
		return Change{}, err
	}
	paths, gitlinks := pathsOf(changes)
	return Change{
		SettingsReplaced: firstEntryIsNotARegularFile(settings),
		Paths:            paths,
		Gitlinks:         gitlinks,
		Pending:          Versions{Before: before, After: after},
		FsckReports:      reports,
	}, nil
}

// pathsOf splits git diff-tree -r -z --raw into the paths it lists and those it lists
// as a gitlink now: each ":<old mode> <new mode> <old id> <new id> <status>" is followed
// by its path.
func pathsOf(raw string) (paths, gitlinks []string) {
	fields := strings.FieldsFunc(raw, func(r rune) bool { return r == 0 })
	for pair := range slices.Chunk(fields, 2) {
		meta, path := pair[0], pair[1]
		paths = append(paths, path)
		if strings.Fields(meta)[1] == gitlinkMode {
			gitlinks = append(gitlinks, path)
		}
	}
	return paths, gitlinks
}

// firstEntryIsNotARegularFile reports whether git ls-tree -z lists an entry at one path,
// the first of which isn't a regular file. git fsck rejects a tree holding a second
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

// fsckReportsOfWhatHeadAdds runs git fsck's checks on each object head holds that mergeBase
// lacks, and returns what they report if they reject one. git fsck itself would check every
// object in the repository, which every worktree shares (air-tq7.19 D2).
func fsckReportsOfWhatHeadAdds(ctx context.Context, mergeBase, head string) ([]FsckReport, error) {
	// --revs reads from stdin the commits whose objects to pack, and those to leave out.
	pack, err := gitWithInput(ctx, head+"\n^"+mergeBase+"\n", "pack-objects", "--revs", "--stdout", "-q")
	if err != nil {
		return nil, err
	}
	// From a subfolder, git index-pack finds none of the repository's objects.
	root, err := git(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	return indexStrictly(ctx, strings.TrimSpace(root), pack)
}

// indexStrictly runs git index-pack --strict on pack, in root, and returns what git fsck
// reports of the first object it rejects, if it rejects one.
func indexStrictly(ctx context.Context, root, pack string) (reports []FsckReport, err error) {
	folder, err := os.MkdirTemp("", "protectedpaths-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(folder)) }()

	packFile := filepath.Join(folder, "branch.pack")
	cmd := exec.CommandContext(ctx, "git", "index-pack", "--strict", "--stdin", packFile)
	cmd.Dir, cmd.Stdin = root, strings.NewReader(pack)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	failure := cmd.Run()
	if failure == nil {
		return nil, nil
	}
	matches := fsckReportLine.FindAllStringSubmatch(stderr.String(), -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("git index-pack: %w: %s", failure, strings.TrimSpace(stderr.String()))
	}
	for _, match := range matches {
		reports = append(reports, FsckReport{Object: match[1], MessageID: match[2]})
	}
	return reports, nil
}

// lsTree runs git ls-tree -z from the repository's root: without --full-tree, Git reads
// a path as relative to the folder this runs in, and lists only that folder.
func lsTree(ctx context.Context, args ...string) (string, error) {
	return git(ctx, append([]string{"ls-tree", "--full-tree", "-z"}, args...)...)
}

func git(ctx context.Context, args ...string) (string, error) {
	return gitWithInput(ctx, "", args...)
}

func gitWithInput(ctx context.Context, input string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Stdin = strings.NewReader(input)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

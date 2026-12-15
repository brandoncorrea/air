package protectedpaths_test

import (
	"encoding/hex"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// repo is a Git repository in a temporary folder, which the test runs in. It builds
// commits with Git's plumbing, so each path is recorded exactly as written: on this Mac,
// git add records a file written under Docs/ as docs/ once docs/ is tracked.
type repo struct {
	t     *testing.T
	index string
}

// tree maps each path of a commit to its entry.
type tree map[string]entry

type entry struct {
	mode string
	text string
}

// held is an entry at a path, in a tree that may hold the path more than once.
type held struct {
	path string
	entry
}

// stored is an entry as a tree stores it: a folder's mode is 40000.
type stored struct {
	mode, id, name string
}

func file(text string) entry      { return entry{mode: "100644", text: text} }
func symlink(target string) entry { return entry{mode: "120000", text: target} }

// gitlink is a submodule's entry, which names a commit instead of holding a blob.
func gitlink(commit string) entry { return entry{mode: "160000", text: commit} }

func (r repo) objectOf(e entry) string {
	if e.mode == "160000" {
		return e.text
	}
	return r.blob(e.text)
}

// newRepo makes a repository and runs the rest of the test in it, so the test can't run
// in parallel.
func newRepo(t *testing.T) repo {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, role := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+role+"_NAME", "Test")
		t.Setenv("GIT_"+role+"_EMAIL", "test@example.com")
	}
	r := repo{t: t, index: filepath.Join(t.TempDir(), "index")}
	r.git("", "init", "-q")
	return r
}

// commit commits the tree on parents and returns the commit's id.
func (r repo) commit(files tree, parents ...string) string {
	r.t.Helper()
	require.NoError(r.t, os.RemoveAll(r.index))
	var entries strings.Builder
	for _, path := range slices.Sorted(maps.Keys(files)) {
		entries.WriteString(files[path].mode + " " + r.objectOf(files[path]) + "\t" + path + "\n")
	}
	r.git(entries.String(), "update-index", "--add", "--index-info")
	return r.commitTree(r.git("", "write-tree"), parents)
}

// commitHolding commits entries, which may hold a path more than once, on parents. Git's
// index keeps one entry at a path, so this builds each folder with git mktree instead.
func (r repo) commitHolding(entries []held, parents ...string) string {
	r.t.Helper()
	return r.commitTree(r.mktree(entries), parents)
}

// mktree writes a tree of entries, each folder a tree of its own, and returns its id.
func (r repo) mktree(entries []held) string {
	r.t.Helper()
	var lines strings.Builder
	folders := map[string][]held{}
	for _, e := range entries {
		folder, rest, isInFolder := strings.Cut(e.path, "/")
		if isInFolder {
			folders[folder] = append(folders[folder], held{rest, e.entry})
			continue
		}
		lines.WriteString(e.mode + " blob " + r.blob(e.text) + "\t" + e.path + "\n")
	}
	for folder, inside := range folders {
		lines.WriteString("040000 tree " + r.mktree(inside) + "\t" + folder + "\n")
	}
	return r.git(lines.String(), "mktree")
}

// treeInOrder writes a tree holding entries in the order given, which Git would sort, and
// returns its id. Git doesn't check that it holds their objects.
func (r repo) treeInOrder(entries ...stored) string {
	r.t.Helper()
	var raw strings.Builder
	for _, e := range entries {
		id, err := hex.DecodeString(e.id)
		require.NoError(r.t, err)
		raw.WriteString(e.mode + " " + e.name + "\x00" + string(id))
	}
	return r.git(raw.String(), "hash-object", "-t", "tree", "-w", "--literally", "--stdin")
}

func (r repo) blob(text string) string {
	r.t.Helper()
	return r.git(text, "hash-object", "-w", "--stdin")
}

func (r repo) commitTree(root string, parents []string) string {
	r.t.Helper()
	args := []string{"commit-tree", "-m", "commit", root}
	for _, parent := range parents {
		args = append(args, "-p", parent)
	}
	return r.git("", args...)
}

// git runs git on stdin, with the repository's own index, and returns what it prints,
// trimmed.
func (r repo) git(stdin string, args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+r.index)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	require.NoError(r.t, err, string(out))
	return strings.TrimSpace(string(out))
}

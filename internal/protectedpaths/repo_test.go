package protectedpaths_test

import (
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

func file(text string) entry      { return entry{mode: "100644", text: text} }
func symlink(target string) entry { return entry{mode: "120000", text: target} }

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
		blob := r.git(files[path].text, "hash-object", "-w", "--stdin")
		entries.WriteString(files[path].mode + " " + blob + "\t" + path + "\n")
	}
	r.git(entries.String(), "update-index", "--add", "--index-info")
	args := []string{"commit-tree", "-m", "commit", r.git("", "write-tree")}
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

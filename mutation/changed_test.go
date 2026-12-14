package mutation_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// repo is a git repository whose branch, work, left the branch base holding two
// packages, a and b, each with its code and its tests.
type repo struct {
	dir   string
	state string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	r := &repo{dir: t.TempDir(), state: t.TempDir()}
	r.git(t, "init", "-q", "-b", "base")
	for _, pkg := range []string{"a", "b"} {
		r.write(t, pkg+"/"+pkg+".go", "package "+pkg+"\n")
		r.write(t, pkg+"/"+pkg+"_test.go", "package "+pkg+"_test\n")
	}
	r.commit(t)
	r.git(t, "checkout", "-q", "-b", "work")
	return r
}

// env isolates git from this machine's configuration, and puts the stand-in for go
// first on the path.
func (r *repo) env(t *testing.T) []string {
	t.Helper()
	bin, err := filepath.Abs(filepath.Join("testdata", "bin"))
	require.NoError(t, err)
	return []string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_STATE=" + r.state,
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	}
}

func (r *repo) git(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = r.dir
	cmd.Env = r.env(t)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func (r *repo) write(t *testing.T, path, content string) {
	t.Helper()
	path = filepath.Join(r.dir, path)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func (r *repo) commit(t *testing.T) {
	t.Helper()
	r.git(t, "add", "-A")
	r.git(t, "commit", "-q", "-m", "change")
}

// mutate runs changed.sh in the repository against base, with env added to its
// environment, and returns what it printed.
func (r *repo) mutate(t *testing.T, base string, env ...string) (string, error) {
	t.Helper()
	readScripts(t)
	script, err := filepath.Abs("changed.sh")
	require.NoError(t, err)
	cmd := exec.CommandContext(t.Context(), "sh", script, base)
	cmd.Dir = r.dir
	cmd.Env = append(r.env(t), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// gremlinsRuns returns the arguments of each call to the stand-in for go, in order.
func (r *repo) gremlinsRuns(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.state, "calls"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// read returns a file the stand-in for go wrote.
func (r *repo) read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(r.state, name))
	require.NoError(t, err)
	return string(data)
}

// readScripts reads every script the tests run. They run in child processes, which go
// test's cache can't see, and a file the test reads invalidates a cached result when
// it changes.
func readScripts(t *testing.T) {
	t.Helper()
	for _, path := range []string{"changed.sh", filepath.Join("testdata", "bin", "go")} {
		_, err := os.ReadFile(path)
		require.NoError(t, err)
	}
}

func TestMutatesOnlyTheChangedLinesOfAPackageWhoseTestsDidNotChange(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a.go", "package a // changed\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash --diff base a"}, r.gremlinsRuns(t))
}

func TestMutatesWholeAPackageWhoseTestsChanged(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a_test.go", "package a_test // an assertion deleted\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash a"}, r.gremlinsRuns(t))
}

func TestMutatesAPackageWhoseCodeAndTestsChangedOnlyWhole(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a.go", "package a // changed\n")
	r.write(t, "a/a_test.go", "package a_test // changed\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash a"}, r.gremlinsRuns(t))
}

// Deep in its testdata, as in a fixture module with a testdata of its own.
func TestMutatesWholeAPackageWhoseTestdataChanged(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/testdata/module/testdata/expected.json", "{}\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash a"}, r.gremlinsRuns(t))
}

func TestMutatesWholeBothPackagesATestMovedBetween(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.git(t, "mv", "a/a_test.go", "b/a_test.go")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash a b"}, r.gremlinsRuns(t))
}

func TestIgnoresWhatChangedOnTheBaseSinceTheBranchLeftIt(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.git(t, "checkout", "-q", "base")
	r.write(t, "b/b_test.go", "package b_test // changed on the base\n")
	r.commit(t)
	r.git(t, "checkout", "-q", "work")
	r.write(t, "a/a.go", "package a // changed\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash --diff base a"}, r.gremlinsRuns(t))
}

func TestCountsATestChangeNotYetCommitted(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a_test.go", "package a_test // an assertion deleted\n")

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash a"}, r.gremlinsRuns(t))
}

func TestCountsATestFileGitDoesNotTrackYet(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/new_test.go", "package a_test\n")

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash a"}, r.gremlinsRuns(t))
}

func TestFailsWithoutMutatingWhenTheBaseIsUnknown(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a_test.go", "package a_test // an assertion deleted\n")

	out, err := r.mutate(t, "no-such-base")

	require.Error(t, err)
	require.Contains(t, out, "no-such-base")
	require.Empty(t, r.gremlinsRuns(t))
}

// gremlins fails on a directory that holds no package.
func TestLeavesOutAPackageWhoseGoFilesTheChangeDeleted(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.git(t, "rm", "-q", "a/a.go", "a/a_test.go")
	r.write(t, "a/README.md", "# a, moved to b\n")
	r.write(t, "b/b.go", "package b // changed\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash --diff base b"}, r.gremlinsRuns(t))
}

func TestMutatesNothingWhenNoGoFileChanged(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/README.md", "# a\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Empty(t, r.gremlinsRuns(t))
}

func TestStillMutatesWholeAndFailsWhenTheDiffRunFails(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a.go", "package a // changed\n")
	r.write(t, "b/b_test.go", "package b_test // an assertion deleted\n")
	r.commit(t)

	out, err := r.mutate(t, "base", "FAKE_DIFF_EXIT=10")

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, out)
	require.Equal(t, 10, exitErr.ExitCode())
	require.Equal(t, []string{
		"tool gremlins unleash --diff base a",
		"tool gremlins unleash b",
	}, r.gremlinsRuns(t))
}

// A log reader sees what each run mutated, and can run it again.
func TestPrintsTheCommandOfEachRun(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a.go", "package a // changed\n")
	r.write(t, "b/b_test.go", "package b_test // an assertion deleted\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, "go tool gremlins unleash --diff base a\ngo tool gremlins unleash b\n", out)
}

// gremlins runs git diff itself, and a rename it detected would show code moved into a
// package as only the lines its move edited.
func TestTurnsOffRenameDetectionForGremlins(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a.go", "package a // changed\n")
	r.write(t, "b/b_test.go", "package b_test // changed\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, "false\nfalse\n", r.read(t, "renames"))
}

func TestIgnoresATestFileGitIgnores(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, ".gitignore", "local_test.go\n")
	r.commit(t)
	r.write(t, "a/local_test.go", "package a_test\n")

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Empty(t, r.gremlinsRuns(t))
}

func TestNamesEachPackageOnce(t *testing.T) {
	t.Parallel()
	r := newRepo(t)
	r.write(t, "a/a.go", "package a // changed\n")
	r.write(t, "a/more.go", "package a\n")
	r.commit(t)

	out, err := r.mutate(t, "base")

	require.NoError(t, err, out)
	require.Equal(t, []string{"tool gremlins unleash --diff base a"}, r.gremlinsRuns(t))
}

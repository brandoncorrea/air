package mutation_test

import (
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// newModuleWithDependency is a module set up as this one is, holding a package of its
// own, app, and a Go file that a package manager installed under web/node_modules.
func newModuleWithDependency(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(path, content string) {
		path = filepath.Join(dir, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}
	for _, name := range []string{"go.mod", "go.sum", ".gremlins.yaml"} {
		data, err := os.ReadFile(filepath.Join("..", name))
		require.NoError(t, err)
		write(name, string(data))
	}
	write("app/app.go", "package app\n\nfunc Positive(n int) bool { return n > 0 }\n")
	dependency := "package dep\n\nfunc Positive(n int) bool { return n > 0 }\n"
	write("web/node_modules/dep/dep.go", dependency)
	return dir
}

func goIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return string(out)
}

// go test and golangci-lint load the packages these patterns match.
func TestGoPackagePatternsSkipDependencies(t *testing.T) {
	t.Parallel()
	dir := newModuleWithDependency(t)

	out := goIn(t, dir, "list", "./...")

	require.Equal(t, "bwawan.com/air/app\n", out)
}

// gremlins finds files to mutate by walking the tree, which go.mod's ignore doesn't reach.
func TestGremlinsSkipsDependencies(t *testing.T) {
	t.Parallel()
	dir := newModuleWithDependency(t)

	out := goIn(t, dir, "tool", "gremlins", "unleash", "--dry-run")

	require.Contains(t, out, "app/app.go")
	require.NotContains(t, out, "node_modules")
}

// A mutant whose test run reaches no verdict, because it ends by a signal or hangs, fails
// the run: gremlins' own exit code for that is 12, and .gremlins.yaml asks for it. The other
// mutant is killed, since a run with no verdict on any mutant fails whatever the config says.
func TestGremlinsFailsOnAMutantWithNoVerdict(t *testing.T) {
	t.Parallel()
	for name, noVerdict := range map[string]string{
		"errored":   "syscall.Kill(os.Getpid(), syscall.SIGKILL)",
		"timed out": "time.Sleep(time.Hour)",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := newModuleWithDependency(t)
			test := `package app_test

import (
	"os"
	"syscall"
	"testing"
	"time"

	"bwawan.com/air/app"
)

var _, _, _ = os.Getpid, syscall.Kill, time.Sleep

func TestPositive(t *testing.T) {
	if !app.Positive(1) {
		t.Fatal("1 is positive") // kills the <= mutant
	}
	if app.Positive(0) {
		` + noVerdict + ` // the >= mutant's run reaches no verdict
	}
}
`
			require.NoError(t, os.WriteFile(filepath.Join(dir, "app/app_test.go"), []byte(test), 0o600))
			cmd := exec.CommandContext(t.Context(), "go", "tool", "gremlins", "unleash", "--timeout-min", "1s", "--timeout-max", "1s")
			cmd.Dir = dir

			out, err := cmd.CombinedOutput()

			var exit *exec.ExitError
			require.ErrorAs(t, err, &exit, string(out))
			require.Equal(t, 12, exit.ExitCode(), string(out))
		})
	}
}

// A quick coverage run on a quiet machine sets a timeout the mutants miss once their workers
// share a busy one: the limit never drops below the floor .gremlins.yaml sets. The dry run's
// report gives the limit, in seconds, without a mutant having to take that long.
func TestGremlinsTimeoutHasAFloorOfTwoMinutes(t *testing.T) {
	t.Parallel()
	dir := newModuleWithDependency(t)
	report := filepath.Join(t.TempDir(), "report.json")

	goIn(t, dir, "tool", "gremlins", "unleash", "--dry-run", "--output", report)

	data, err := os.ReadFile(report)
	require.NoError(t, err)
	var got struct {
		Timeout float64 `json:"timeout"`
	}
	require.NoError(t, json.Unmarshal(data, &got))
	require.InDelta(t, 120, got.Timeout, 0, "a coverage run under a second must still get the floor")
}

package mutation_test

import (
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

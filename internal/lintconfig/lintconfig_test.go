package lintconfig_test

import (
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

// golangci-lint skips a file its build tags leave out, and so does every other gate.
func TestGolangciLintBuildsEveryGoFileInTheRepository(t *testing.T) {
	root := filepath.Join("..", "..")
	data, err := os.ReadFile(filepath.Join(root, ".golangci.yml"))
	require.NoError(t, err)
	var config struct {
		Run struct {
			BuildTags []string `yaml:"build-tags"`
		}
	}
	require.NoError(t, yaml.Unmarshal(data, &config))
	linted := build.Default
	linted.BuildTags = config.Run.BuildTags

	var skipped []string
	// Walked here, not listed by git, so that go test's cache sees a new file.
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		// The root's own name, "..", would skip the whole tree.
		if err != nil || path == root {
			return err
		}
		if isOutsideOurCode(entry.Name()) {
			return skip(entry)
		}
		if entry.IsDir() || filepath.Ext(path) != ".go" {
			return nil
		}
		isBuilt, err := linted.MatchFile(filepath.Dir(path), entry.Name())
		if !isBuilt {
			skipped = append(skipped, path)
		}
		return err
	})

	require.NoError(t, err)
	require.Empty(t, skipped, "add each file's build tag to run.build-tags in .golangci.yml")
}

// Go ignores names starting with . or _ and testdata, and node_modules holds the UI's
// dependencies.
func isOutsideOurCode(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
		name == "testdata" || name == "node_modules"
}

func skip(entry fs.DirEntry) error {
	if entry.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

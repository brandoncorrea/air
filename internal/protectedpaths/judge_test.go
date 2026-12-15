package protectedpaths_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/protectedpaths"
)

func TestRefusesAChangeToAProcessDoc(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"a brief", "docs/briefs/merger.md"},
		{"the orchestration doc", "docs/orchestration.md"},
		{"the mail doc", "docs/mail.md"},
		{"the review protocol", "docs/review-protocol.md"},
		{"the mayor skill", ".claude/skills/mayor/SKILL.md"},
		{"the acceptance skill", ".claude/skills/acceptance/SKILL.md"},
		{"the readme of the judgment calls", "decisions/README.md"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path)

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.ProcessDoc}},
				verdict.Refusals)
		})
	}
}

// This Mac's filesystem takes each of these for a process doc on checkout (harvest J108).
func TestRefusesAProcessDocUnderANameThisMacTakesForIt(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"in another letter case", "Docs/Mail.md"},
		{"with a long s", ".claude/ſkills/mayor/SKILL.md"},
		{"with an st ligature", "docs/orcheﬆration.md"},
		{"as a file where its folder is", "docs/briefs"},
		{"as a folder where the doc is", "docs/mail.md/x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path)

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.ProcessDoc}},
				verdict.Refusals)
		})
	}
}

// The go command reads a go.work in the folder it runs in or any above, and its replace
// directives override go.mod's.
func TestRefusesAGoWorkFile(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"at the root", "go.work"},
		{"its sums", "go.work.sum"},
		{"in a folder", "cmd/go.work"},
		{"its sums in a folder", "cmd/go.work.sum"},
		{"in another letter case", "Go.Work"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.ModuleOverride}},
				judgePath(c.path).Refusals)
		})
	}
}

// With a vendor/modules.txt the go command builds from vendor/, unchecked against go.sum.
func TestRefusesAnythingUnderAVendorFolder(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"its list of modules", "vendor/modules.txt"},
		{"a vendored file", "vendor/golang.org/x/vuln/main.go"},
		{"in a folder", "internal/vendor/modules.txt"},
		{"in another letter case", "Vendor/modules.txt"},
		{"as a file in the folder's place", "vendor"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.ModuleOverride}},
				judgePath(c.path).Refusals)
		})
	}
}

// Git records a file, symlink or submodule at each of these, and this Mac puts it in the
// folder's place on checkout.
func TestRefusesAPathWhereAFolderOfProtectedPathsIs(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		labels []string
	}{
		{"the docs folder, in another letter case", "Docs", nil},
		{"the skills folder, in another letter case", ".claude/Skills", nil},
		{"a folder two above a process doc", ".claude", nil},
		{"the judgment calls' folder", "Decisions", nil},
		{"acceptance, with the acceptance-change label", "Acceptance", []string{"acceptance-change"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path, c.labels...)

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.InPlaceOfAFolder}},
				verdict.Refusals)
		})
	}
}

func TestLeavesADocBesideTheProcessDocs(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"a standard", "docs/standards/testing.md"},
		{"another skill", ".claude/skills/testing/SKILL.md"},
		{"a bead's judgment calls", "decisions/air-tq7.5.md"},
		{"a folder whose name starts with a process doc's", "docs/briefs-old/merger.md"},
		{"a file whose name begins a process doc's", "docs/mail"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Empty(t, judgePath(c.path).Refusals)
		})
	}
}

func TestRefusesAChangeUnderAcceptanceWithoutItsLabel(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"a step", "acceptance/steps/coverage.py"},
		{"in another letter case", "Acceptance/steps/coverage.py"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path, "steps")

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.Acceptance}},
				verdict.Refusals)
		})
	}
}

func TestLetsABeadWithTheAcceptanceChangeLabelChangeAcceptance(t *testing.T) {
	verdict := judgePath("acceptance/steps/coverage.py", "steps", "acceptance-change")

	require.Empty(t, verdict.Refusals)
}

func TestRefusesAChangeToAScenarioFileWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		labels []string
	}{
		{"with the acceptance-change label", "acceptance/coverage.feature", []string{"acceptance-change"}},
		{"with its suffix in another letter case", "acceptance/coverage.Feature", []string{"acceptance-change"}},
		{"without the label", "acceptance/coverage.feature", nil},
		{"outside acceptance/", "steps/coverage.feature", []string{"acceptance-change"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path, c.labels...)

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.ScenarioFile}},
				verdict.Refusals)
		})
	}
}

func TestLetsAnyBeadRemoveIDsFromThePendingList(t *testing.T) {
	cases := []struct {
		name   string
		before string
		after  string
	}{
		{"some of several", "COVERAGE-1\nCOVERAGE-2\nCOVERAGE-3\n", "COVERAGE-2\n"},
		{"the last", "COVERAGE-1\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			change := protectedpaths.Change{
				Paths:   []string{"acceptance/pending"},
				Pending: protectedpaths.Versions{Before: listed(c.before), After: listed(c.after)},
			}

			verdict := protectedpaths.Judge(change, nil)

			require.Empty(t, verdict.Refusals)
		})
	}
}

func TestRefusesAnyOtherChangeToThePendingListWithoutTheLabel(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		before protectedpaths.Version
		after  protectedpaths.Version
	}{
		{"an id added", "acceptance/pending", listed("COVERAGE-1\n"), listed("COVERAGE-1\nCOVERAGE-2\n")},
		{"ids reordered", "acceptance/pending", listed("COVERAGE-1\nCOVERAGE-2\n"), listed("COVERAGE-2\nCOVERAGE-1\n")},
		{"a line that is no id removed", "acceptance/pending", listed("COVERAGE-1\n# waiting\n"), listed("COVERAGE-1\n")},
		{"an id removed with a note beside it", "acceptance/pending", listed("COVERAGE-1 slow\n"), listed("")},
		{"made other than a regular file", "acceptance/pending", listed("COVERAGE-1\n"), protectedpaths.Version{}},
		{"made a regular file, empty", "acceptance/pending", protectedpaths.Version{}, listed("")},
		{"under another letter case", "Acceptance/pending", listed("COVERAGE-1\n"), listed("COVERAGE-1\n")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			change := protectedpaths.Change{
				Paths:   []string{c.path},
				Pending: protectedpaths.Versions{Before: c.before, After: c.after},
			}

			verdict := protectedpaths.Judge(change, nil)

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.Acceptance}},
				verdict.Refusals)
		})
	}
}

// This Mac's filesystem writes each of these over CLAUDE.md or DECISIONS.md on checkout,
// and the merging agent's diff of those two files never shows it.
func TestRefusesAnotherNameForAFileOfRules(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"in another letter case", "claude.md"},
		{"with a long s", "DECIſIONS.md"},
		{"as a folder", "DECISIONS.md/x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path)

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.RulesUnderAnotherName}},
				verdict.Refusals)
		})
	}
}

func TestLeavesAChangeToCLAUDEOrDECISIONSToTheMergingAgentsDiff(t *testing.T) {
	change := protectedpaths.Change{Paths: []string{"CLAUDE.md", "DECISIONS.md"}}

	verdict := protectedpaths.Judge(change, nil)

	require.Empty(t, verdict.Refusals)
}

func TestListsAChangeToAGateWithoutRefusingIt(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"the Makefile", "Makefile"},
		{"a makefile make reads first, on Linux", "makefile"},
		{"a makefile make reads first anywhere", "GNUmakefile"},
		{"the lint config", ".golangci.yml"},
		{"the lint config in another format", ".golangci.toml"},
		{"the mutation config", ".gremlins.yaml"},
		{"a workflow", ".github/workflows/check.yml"},
		{"the mutation run's script", "mutation/changed.sh"},
		{"the versions of the mutation and vulnerability tools", "go.mod"},
		{"a module in a folder, which takes the folder out of ./...", "cmd/tool/go.mod"},
		{"the sums of a module in a folder", "cmd/tool/go.sum"},
		{"the command make mutate runs through", "cmd/mutationlock/main.go"},
		{"the lock that passes on the mutation run's exit code", "internal/mutationlock/run.go"},
		{"the command that runs the protected-paths check", "cmd/protectedpaths/main.go"},
		{"the code that decides what the protected-paths check refuses and lists", "internal/protectedpaths/judge.go"},
		{"the test that keeps lint building every Go file", "internal/lintconfig/lintconfig_test.go"},
		{"air's image", "Dockerfile"},
		{"what air's image is built from", ".dockerignore"},
		{"the attributes Git reads", ".gitattributes"},
		{"attributes Git reads in a folder, in another letter case", "ui/src/.GitAttributes"},
		{"a makefile make -C ui reads first anywhere", "ui/GNUmakefile"},
		{"the UI's Makefile", "ui/Makefile"},
		{"the UI's scripts", "ui/package.json"},
		{"the versions of the UI's linter, type checker and test runner", "ui/package-lock.json"},
		{"a lock npm ci reads before package-lock.json", "ui/npm-shrinkwrap.json"},
		{"the UI's npm config", "ui/.npmrc"},
		{"a package npm in ui/ takes for its project, as its workspace root", "package.json"},
		{"the workspace root's lock", "package-lock.json"},
		{"the workspace root's lock that npm ci reads first", "npm-shrinkwrap.json"},
		{"the workspace root's npm config", ".npmrc"},
		{"the UI's type check config", "ui/tsconfig.app.json"},
		{"a type config the UI's linter takes for a folder", "ui/src/tsconfig.json"},
		{"a JavaScript config the UI's linter takes for a folder", "ui/src/jsconfig.json"},
		{"the UI's test config", "ui/vite.config.ts"},
		{"a test config vitest reads before vite's", "ui/vitest.config.ts"},
		{"the UI's browser test config", "ui/playwright.config.ts"},
		{"the UI's browser test config, as JavaScript", "ui/playwright.config.mjs"},
		{"the UI's build settings, which set the address the deployed page calls", "ui/.env.production"},
		{"the UI's settings for every mode", "ui/.env"},
		{"the page the browser tests build as the bake-off", "ui/vite.preview.config.ts"},
		{"the files the UI's linter skips", "ui/.eslintignore"},
		{"the UI's lint config", "ui/.oxlintrc.json"},
		{"a lint config for a folder of the UI", "ui/src/oxlint.config.ts"},
		{"files the UI's linter skips in a folder", "ui/src/.gitignore"},
		{"the UI's image", "ui/Dockerfile"},
		{"what the UI's image is built from", "ui/.dockerignore"},
		{"the headers the UI's image sends", "ui/nginx.conf"},
		{"what the UI's mutation run checks", "ui/mutation/targets.ts"},
		{"the UI's mutation config, in another letter case", "ui/Mutation/stryker.config.json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, protectedpaths.Verdict{Gates: []string{c.path}}, judgePath(c.path))
		})
	}
}

func TestListsNoGateForAChangeToCode(t *testing.T) {
	require.Empty(t, judgePath("cmd/air/main.go").Gates)
	require.Empty(t, judgePath("ui/src/App.tsx").Gates)
}

// judgePath judges a change to one path, with no pending list.
func judgePath(path string, labels ...string) protectedpaths.Verdict {
	return protectedpaths.Judge(protectedpaths.Change{Paths: []string{path}}, labels)
}

// listed is a pending list's text, as a regular file.
func listed(text string) protectedpaths.Version {
	return protectedpaths.Version{Text: text, IsRegularFile: true}
}

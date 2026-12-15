package protectedpaths_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/protectedpaths"
)

// settingsChanges are each way a branch can change .claude/settings.json.
func settingsChanges() []struct {
	name   string
	before tree
	after  tree
} {
	without := tree{"README.md": file("1")}
	with := tree{"README.md": file("1"), ".claude/settings.json": file("{}")}
	edited := tree{"README.md": file("1"), ".claude/settings.json": file(`{"env":{}}`)}
	return []struct {
		name   string
		before tree
		after  tree
	}{
		{"added", without, with},
		{"changed", with, edited},
		{"deleted", with, without},
	}
}

func TestRefusesAChangeToTheSharedSettingsWithoutItsLabel(t *testing.T) {
	for _, c := range settingsChanges() {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := r.commit(c.before)
			head := r.commit(c.after, base)

			out := run(t, "-base", base, "-head", head, "-labels", "acceptance-change")

			require.Equal(t, output{
				code: 1,
				stdout: "Refused:\n" +
					"  \".claude/settings.json\": the shared settings, which need the settings-change label\n",
			}, out)
		})
	}
}

func TestLetsABeadWithTheSettingsChangeLabelChangeTheSharedSettings(t *testing.T) {
	for _, c := range settingsChanges() {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := r.commit(c.before)
			head := r.commit(c.after, base)

			out := run(t, "-base", base, "-head", head, "-labels", "settings-change")

			require.Equal(t, output{code: 0}, out)
		})
	}
}

// This Mac's filesystem writes each of these where .claude/settings.json is, and the
// owner approves a change to that file alone.
func TestRefusesAnotherNameForTheSharedSettingsWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"in another letter case", ".claude/Settings.json"},
		{"with a long s", ".claude/ſettings.json"},
		{"as a folder", ".claude/settings.json/x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path, "settings-change")

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.NotTheSharedSettings}},
				verdict.Refusals)
		})
	}
}

// The owner approves the file's text: a link holds none of it, and an executable would be
// more than they approved.
func TestRefusesSomethingElseInPlaceOfTheSharedSettingsWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name  string
		entry entry
	}{
		{"a symlink", symlink("../shared.json")},
		{"an executable", entry{mode: "100755", text: "{}"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := r.commit(tree{".claude/settings.json": file("{}")})
			head := r.commit(tree{".claude/settings.json": c.entry}, base)

			out := run(t, "-base", base, "-head", head, "-labels", "settings-change")

			require.Equal(t, output{
				code: 1,
				stdout: "Refused:\n  \".claude/settings.json\": " +
					"another name for .claude/settings.json, or not one plain file in its place\n",
			}, out)
		})
	}
}

// A session started in a folder runs that folder's settings, MCP servers and subagents, and
// a session started above it loads its skills once Claude works on a file there.
func TestRefusesClaudeCodeConfigurationBelowTheRootWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"a subagent two folders down", "ui/src/.claude/agents/x.md"},
		{"the personal settings in another letter case", "ui/.Claude/settings.local.json"},
		{"an entry in the folder's place", "ui/.claude"},
		{"MCP servers in another letter case", "ui/.MCP.json"},
		{"in acceptance/", "acceptance/.claude/settings.json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path, "settings-change", "acceptance-change")

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.ConfigurationBelowTheRoot}},
				verdict.Refusals)
		})
	}
}

// Whether the root's .mcp.json needs a guard is the owner's to rule (air-tq7.31).
func TestLeavesTheRootsMCPServers(t *testing.T) {
	require.Empty(t, judgePath(".mcp.json").Refusals)
}

// The personal settings outrank the shared ones, so a branch carrying them would change
// how every session runs without the owner's approval.
func TestRefusesThePersonalSettingsWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"at its own path", ".claude/settings.local.json"},
		{"in another letter case", ".claude/Settings.Local.json"},
		{"as a folder", ".claude/settings.local.json/x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			verdict := judgePath(c.path, "settings-change")

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.PersonalSettings}},
				verdict.Refusals)
		})
	}
}

// Air has no submodules, and a commit a gitlink names can hold any protected path.
func TestRefusesAGitlinkWhateverTheLabels(t *testing.T) {
	for _, path := range []string{"tools", "ui/vendored", "docs/Brieﬆs"} {
		t.Run(path, func(t *testing.T) {
			r := newRepo(t)
			inner := r.commit(tree{".claude/settings.json": file("{}")})
			base := r.commit(tree{"README.md": file("1")})
			head := r.commit(tree{"README.md": file("1"), path: gitlink(inner)}, base)

			out := run(t, "-base", base, "-head", head, "-labels", "settings-change,acceptance-change")

			require.Equal(t, output{
				code:   1,
				stdout: "Refused:\n  " + fmt.Sprintf("%+q", path) + ": " + string(protectedpaths.Submodule) + "\n",
			}, out)
		})
	}
}

func TestRefusesAGitmodulesFileInAnyFolderWhateverItsLetterCase(t *testing.T) {
	for _, path := range []string{".gitmodules", "ui/.GitModules", ".gitmoduleſ"} {
		t.Run(path, func(t *testing.T) {
			require.Equal(t,
				[]protectedpaths.Refusal{{Path: path, Reason: protectedpaths.Submodule}},
				judgePath(path, "settings-change", "acceptance-change").Refusals)
		})
	}
}

// git diff-tree leaves out a gitlink that the .gitmodules of the checkout the check runs
// in marks ignore = all (air-tq7.32 review, F1).
func TestRefusesAGitlinkTheCheckoutsGitmodulesIgnores(t *testing.T) {
	r := newRepo(t)
	require.NoError(t, os.WriteFile(".gitmodules", []byte("[submodule \"x\"]\n\tpath = tools\n\tignore = all\n"), 0o600))
	inner := r.commit(tree{".claude/settings.json": file("{}")})
	base := r.commit(tree{"README.md": file("1")})
	head := r.commit(tree{"README.md": file("1"), "tools": gitlink(inner)}, base)

	out := run(t, "-base", base, "-head", head, "-labels", "settings-change,acceptance-change")

	require.Equal(t, output{
		code:   1,
		stdout: "Refused:\n  \"tools\": " + string(protectedpaths.Submodule) + "\n",
	}, out)
}

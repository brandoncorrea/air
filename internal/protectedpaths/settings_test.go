package protectedpaths_test

import (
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

// Git reads a path as relative to the folder it runs in, where the settings would seem
// to be gone.
func TestReadsTheSharedSettingsFromAnyFolderOfTheRepository(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"README.md": file("1")})
	head := r.commit(tree{".claude/settings.json": symlink("../shared.json")}, base)
	require.NoError(t, os.Mkdir("docs", 0o750))
	t.Chdir("docs")

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.True(t, change.SettingsReplaced)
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

// Git can hold two entries at one path, which its index can't build, and a merge keeps
// the last.
func TestRefusesASecondEntryAtTheSharedSettingsWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name string
		mode string
	}{
		{"a symlink after a plain file", "120000"},
		{"a plain file after a plain file", "100644"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := r.commit(tree{".claude/settings.json": file("{}")})
			first := r.git("{}", "hash-object", "-w", "--stdin")
			second := r.git("../shared.json", "hash-object", "-w", "--stdin")
			claude := r.git("100644 blob "+first+"\tsettings.json\n"+
				c.mode+" blob "+second+"\tsettings.json\n", "mktree")
			root := r.git("040000 tree "+claude+"\t.claude\n", "mktree")
			head := r.git("", "commit-tree", "-m", "head", "-p", base, root)

			change, err := protectedpaths.Read(t.Context(), base, head)

			require.NoError(t, err)
			verdict := protectedpaths.Judge(change, []string{"settings-change"})
			require.Equal(t,
				[]protectedpaths.Refusal{
					{Path: ".claude/settings.json", Reason: protectedpaths.NotTheSharedSettings},
				},
				verdict.Refusals)
		})
	}
}

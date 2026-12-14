package protectedpaths_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/protectedpaths"
)

func TestReadsEachPathTheBranchChangesAsGitRecordsIt(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"changed.go": file("1"), "deleted.go": file("1")})
	head := r.commit(tree{"changed.go": file("2"), "docs/orcheﬆration.md": file("1")}, base)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Equal(t, []string{"changed.go", "deleted.go", "docs/orcheﬆration.md"}, change.Paths)
}

func TestReadsAMovedFileUnderBothItsPaths(t *testing.T) {
	r := newRepo(t)
	text := "Agents talk through a mailbox per bead.\n"
	base := r.commit(tree{"docs/mail.md": file(text)})
	head := r.commit(tree{"docs/letters.md": file(text)}, base)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Equal(t, []string{"docs/letters.md", "docs/mail.md"}, change.Paths)
}

func TestReadsOnlyWhatTheBranchChangedSinceItLeftBase(t *testing.T) {
	r := newRepo(t)
	start := r.commit(tree{"docs/mail.md": file("1")})
	base := r.commit(tree{"docs/mail.md": file("2")}, start)
	head := r.commit(tree{"docs/mail.md": file("1"), "added.go": file("1")}, start)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Equal(t, []string{"added.go"}, change.Paths)
}

func TestReadsThePendingListWhereTheBranchLeftBaseAndAtItsHead(t *testing.T) {
	r := newRepo(t)
	start := r.commit(tree{"acceptance/pending": file("COVERAGE-1\nCOVERAGE-2\n")})
	base := r.commit(tree{"acceptance/pending": file("COVERAGE-1\nCOVERAGE-2\nCOVERAGE-3\n")}, start)
	head := r.commit(tree{"acceptance/pending": file("COVERAGE-2\n")}, start)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Equal(t,
		protectedpaths.Versions{Before: listed("COVERAGE-1\nCOVERAGE-2\n"), After: listed("COVERAGE-2\n")},
		change.Pending)
}

// Git reads a path as relative to the folder it runs in, where the settings and the
// pending list would seem to be gone.
func TestReadsEachPathFromTheRootWhateverFolderItRunsIn(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"acceptance/pending": file("COVERAGE-1\nCOVERAGE-2\n")})
	head := r.commit(tree{
		"acceptance/pending":    file("COVERAGE-2\n"),
		".claude/settings.json": symlink("../shared.json"),
	}, base)
	require.NoError(t, os.Mkdir("docs", 0o750))
	t.Chdir("docs")

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.True(t, change.SettingsReplaced)
	require.Equal(t,
		protectedpaths.Versions{Before: listed("COVERAGE-1\nCOVERAGE-2\n"), After: listed("COVERAGE-2\n")},
		change.Pending)
}

func TestReadsNoPendingListWhereItIsNoRegularFile(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"README.md": file("1")})
	head := r.commit(tree{"acceptance/pending": symlink("COVERAGE-1")}, base)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Equal(t, protectedpaths.Versions{}, change.Pending)
}

func TestFailsOnARevisionThatNamesNoCommit(t *testing.T) {
	cases := []struct {
		name     string
		revision string
	}{
		{"a branch that doesn't exist", "no-such-branch"},
		{"an option of git merge-base's", "--independent"},
		{"an option of git rev-parse's", "--since=2020"},
		{"a tree", "HEAD^{tree}"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			head := r.commit(tree{"README.md": file("1")})
			r.git("", "update-ref", "HEAD", head)

			_, err := protectedpaths.Read(t.Context(), c.revision, head)

			require.ErrorContains(t, err, c.revision)
		})
	}
}

// A tree can hold a path twice, though no index can, and the check would read one entry
// while a merge lands the other.
func TestRefusesAPathTheHeadHoldsMoreThanOnceWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name string
		base tree
		head []held
		path string
	}{
		{
			"the pending list, once with an id removed and once with one added",
			tree{"acceptance/pending": file("COVERAGE-1\nCOVERAGE-2\n")},
			[]held{
				{"acceptance/pending", file("COVERAGE-2\n")},
				{"acceptance/pending", file("COVERAGE-1\nCOVERAGE-2\nCOVERAGE-3\n")},
			},
			"acceptance/pending",
		},
		{
			"the shared settings, as two plain files",
			tree{".claude/settings.json": file("{}")},
			[]held{{".claude/settings.json", file("{}")}, {".claude/settings.json", file(`{"env":{}}`)}},
			".claude/settings.json",
		},
		{
			"a path nothing protects",
			tree{"README.md": file("1")},
			[]held{{"README.md", file("1")}, {"README.md", file("2")}},
			"README.md",
		},
		{
			"a file and a folder with one name",
			tree{"README.md": file("1")},
			[]held{{"README.md", file("1")}, {"cmd", file("1")}, {"cmd/air/main.go", file("1")}},
			"cmd",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := r.commit(c.base)
			head := r.commitHolding(c.head, base)

			change, err := protectedpaths.Read(t.Context(), base, head)

			require.NoError(t, err)
			verdict := protectedpaths.Judge(change, []string{"acceptance-change", "settings-change"})
			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.HeldMoreThanOnce}},
				verdict.Refusals)
		})
	}
}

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

// The owner approves a file's text: a symlink's target can change unseen, and an
// executable or a submodule holds more than text.
func TestReadsEachPathTheHeadHoldsAsOtherThanAPlainFile(t *testing.T) {
	r := newRepo(t)
	inner := r.commit(tree{"README.md": file("1")})
	base := r.commit(tree{"deleted.md": file("1"), "edited.md": file("1"), "linked.md": file("1")})
	head := r.commit(tree{
		"edited.md":  file("2"),
		"linked.md":  symlink("edited.md"),
		"run.sh":     entry{mode: "100755", text: "1"},
		"submodule":  gitlink(inner),
		"written.md": file("1"),
	}, base)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Equal(t, []string{"linked.md", "run.sh", "submodule"}, change.NotRegularFiles)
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

// Git reads a path as relative to the folder it runs in, where the pending list would seem
// to be gone.
func TestReadsEachPathFromTheRootWhateverFolderItRunsIn(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"acceptance/pending": file("COVERAGE-1\nCOVERAGE-2\n")})
	head := r.commit(tree{"acceptance/pending": file("COVERAGE-2\n")}, base)
	require.NoError(t, os.Mkdir("docs", 0o750))
	t.Chdir("docs")

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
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

// A tree can hold a path twice, though no index can, and Git looking up the path finds the
// first entry, while a merge lands the last. git diff-tree lists the last.
func TestRefusesATreeHoldingAPathTwiceWhateverTheLabels(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{".claude/settings.json": file("{}")})
	head := r.commitHolding([]held{
		{".claude/settings.json", file("{}")},
		{".claude/settings.json", symlink("../elsewhere.json")},
	}, base)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	verdict := protectedpaths.Judge(change, []string{"acceptance-change", "settings-change"})
	require.Equal(t,
		[]protectedpaths.Refusal{
			{
				Path:   r.git("", "rev-parse", head+":.claude"),
				Reason: protectedpaths.ReportedByFsck("duplicateEntries"),
			},
			{Path: ".claude/settings.json", Reason: protectedpaths.NotTheSharedSettings},
		},
		verdict.Refusals)
}

// Git looking up a path stops early in a tree out of its order, so it would find no
// settings, while a merge lands the symlink. git diff-tree, walking the trees in Git's
// order, lists the settings as deleted and then as a symlink added.
func TestRefusesATreeOutOfGitsOrderWhateverTheLabels(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"README.md": file("1"), ".claude/settings.json": file("{}")})
	claude := r.mktree([]held{{"settings.json", symlink("../elsewhere.json")}})
	root := r.treeInOrder(stored{"100644", r.blob("1"), "README.md"}, stored{"40000", claude, ".claude"})
	head := r.commitTree(root, []string{base})

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	verdict := protectedpaths.Judge(change, []string{"acceptance-change", "settings-change"})
	require.Equal(t,
		[]protectedpaths.Refusal{
			{Path: root, Reason: protectedpaths.ReportedByFsck("treeNotSorted")},
			{Path: ".claude/settings.json", Reason: protectedpaths.NotTheSharedSettings},
			{Path: ".claude/settings.json", Reason: protectedpaths.NotTheSharedSettings},
		},
		verdict.Refusals)
}

// A tree master holds is master's: refusing it would refuse every branch until master
// changes it.
func TestRefusesNoTreeMasterAlreadyHolds(t *testing.T) {
	r := newRepo(t)
	base := r.commitHolding([]held{{"vendor/lib.go", file("1")}, {"vendor/lib.go", file("2")}})
	head := r.commitHolding([]held{
		{"vendor/lib.go", file("1")},
		{"vendor/lib.go", file("2")},
		{"README.md", file("1")},
	}, base)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Empty(t, protectedpaths.Judge(change, nil).Refusals)
}

// The verdict names each problem git fsck reports of an object, not only the first.
func TestRefusesAnObjectForEachProblemGitFsckReports(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"README.md": file("1")})
	blob := r.blob("1")
	root := r.treeInOrder(
		stored{"100644", blob, "b"},
		stored{"100644", blob, "a"},
		stored{"100644", blob, "a"},
	)
	head := r.commitTree(root, []string{base})

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Equal(t,
		[]protectedpaths.Refusal{
			{Path: root, Reason: protectedpaths.ReportedByFsck("duplicateEntries")},
			{Path: root, Reason: protectedpaths.ReportedByFsck("treeNotSorted")},
		},
		protectedpaths.Judge(change, nil).Refusals)
}

// A repository missing an object master's tree names can't be checked: git index-pack
// fails without reporting an object, and the check must not pass the head.
func TestFailsWhenGitIndexPackFailsWithoutReportingAnObject(t *testing.T) {
	r := newRepo(t)
	missing := r.git("never written", "hash-object", "--stdin")
	base := r.commitTree(r.treeInOrder(stored{"100644", missing, "lib.go"}), nil)
	root := r.treeInOrder(
		stored{"100644", r.blob("1"), "README.md"},
		stored{"100644", missing, "lib.go"},
	)
	head := r.commitTree(root, []string{base})

	_, err := protectedpaths.Read(t.Context(), base, head)

	require.ErrorContains(t, err, "git index-pack")
}

func TestLeavesNothingInTheTemporaryFolder(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"README.md": file("1")})
	head := r.commit(tree{"README.md": file("2")}, base)
	temporary := t.TempDir()
	t.Setenv("TMPDIR", temporary)

	_, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	left, err := os.ReadDir(temporary)
	require.NoError(t, err)
	require.Empty(t, left)
}

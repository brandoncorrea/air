package protectedpaths_test

import (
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

package protectedpaths_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/protectedpaths"
)

// output is what a run writes and the code it exits with.
type output struct {
	code   int
	stdout string
	stderr string
}

func run(t *testing.T, args ...string) output {
	t.Helper()
	var stdout, stderr strings.Builder
	code := protectedpaths.Run(t.Context(), args, &stdout, &stderr)
	return output{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func TestRunExitsZeroAndListsTheGatesWhenItRefusesNothing(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"README.md": file("1")})
	head := r.commit(tree{"README.md": file("1"), "Makefile": file("check:\n")}, base)

	out := run(t, "-base", base, "-head", head)

	require.Equal(t, output{
		code:   0,
		stdout: "Gates changed; match each against the bead:\n  \"Makefile\"\n",
	}, out)
}

func TestRunExitsOneWhenItRefusesAPath(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"docs/mail.md": file("1")})
	head := r.commit(tree{"docs/mail.md": file("2")}, base)

	out := run(t, "-base", base, "-head", head)

	require.Equal(t, output{
		code: 1,
		stdout: "Refused:\n" +
			"  \"docs/mail.md\": a process doc, which only the orchestrator changes, on master\n",
	}, out)
}

func TestRunJudgesByEachOfTheBeadsLabels(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"README.md": file("1")})
	head := r.commit(tree{"README.md": file("1"), "acceptance/steps/coverage.py": file("1")}, base)

	out := run(t, "-base", base, "-head", head, "-labels", "steps,acceptance-change")

	require.Equal(t, output{code: 0}, out)
}

func TestRunExitsTwoWhenItCannotCheck(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		message string
	}{
		{"without -base", []string{"-head", "HEAD"}, "-base"},
		{"without -head", []string{"-base", "HEAD"}, "-head"},
		{"with a revision that names no commit", []string{"-base", "no-such-branch", "-head", "HEAD"}, "no-such-branch"},
		{"with a flag it doesn't know", []string{"-base", "HEAD", "-head", "HEAD", "-bead", "air-1"}, "-bead"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			r.git("", "update-ref", "HEAD", r.commit(tree{"README.md": file("1")}))

			out := run(t, c.args...)

			require.Equal(t, 2, out.code)
			require.Empty(t, out.stdout)
			require.Contains(t, out.stderr, c.message)
		})
	}
}

// brokenPipe fails every write.
type brokenPipe struct{}

func (brokenPipe) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

func TestRunExitsTwoWhenItCannotWriteTheVerdict(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{"README.md": file("1")})
	head := r.commit(tree{"README.md": file("1"), "Makefile": file("check:\n")}, base)
	var stderr strings.Builder

	code := protectedpaths.Run(t.Context(), []string{"-base", base, "-head", head}, brokenPipe{}, &stderr)

	require.Equal(t, 2, code)
	require.Contains(t, stderr.String(), "broken pipe")
}

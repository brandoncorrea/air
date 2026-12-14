package protectedpaths_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/protectedpaths"
)

func TestWritesEachRefusalAndEachGateOnALineOfItsOwn(t *testing.T) {
	verdict := protectedpaths.Verdict{
		Refusals: []protectedpaths.Refusal{
			{Path: "docs/mail.md", Reason: protectedpaths.ProcessDoc},
			{Path: "acceptance/coverage.feature", Reason: protectedpaths.ScenarioFile},
		},
		Gates: []string{"Makefile"},
	}

	require.Equal(t, `Refused:
  "docs/mail.md": a process doc, which only the orchestrator changes, on master
  "acceptance/coverage.feature": a scenario file, which only the owner's acceptance session changes
Gates changed; match each against the bead:
  "Makefile"
`, verdict.String())
}

func TestWritesAPathEscapedToASCII(t *testing.T) {
	verdict := protectedpaths.Verdict{
		Refusals: []protectedpaths.Refusal{{Path: "docs/orcheﬆration.md", Reason: protectedpaths.ProcessDoc}},
		Gates:    []string{"Makeﬁle\nRefused:"},
	}

	require.Equal(t, `Refused:
  "docs/orche\ufb06ration.md": a process doc, which only the orchestrator changes, on master
Gates changed; match each against the bead:
  "Make\ufb01le\nRefused:"
`, verdict.String())
}

func TestWritesNothingWhenNothingIsRefusedOrListed(t *testing.T) {
	require.Empty(t, protectedpaths.Verdict{}.String())
}

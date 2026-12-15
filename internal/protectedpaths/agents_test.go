package protectedpaths_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/protectedpaths"
)

// A file under .claude/agents/ can set a subagent's permissions, hooks and MCP servers
// (R20), and this Mac's filesystem writes each of these there.
func agentDefinitions() []string {
	return []string{
		".claude/agents/reviewer.md",
		".claude/agents/team/reviewer.md",
		".claude/agents/notes.txt",
		".Claude/AGENTS/reviewer.md",
		".claude/agenTſ/reviewer.md",
	}
}

func TestRefusesAChangeUnderTheAgentsFolderWithoutTheSettingsChangeLabel(t *testing.T) {
	for _, path := range agentDefinitions() {
		t.Run(path, func(t *testing.T) {
			require.Equal(t,
				[]protectedpaths.Refusal{{Path: path, Reason: protectedpaths.AgentDefinition}},
				judgePath(path, "acceptance-change").Refusals)
		})
	}
}

func TestLetsABeadWithTheSettingsChangeLabelChangeUnderTheAgentsFolder(t *testing.T) {
	for _, path := range agentDefinitions() {
		t.Run(path, func(t *testing.T) {
			require.Empty(t, judgePath(path, "settings-change").Refusals)
		})
	}
}

func TestRefusesAnAgentDefinitionMovedWithinTheAgentsFolderUnderBothItsPaths(t *testing.T) {
	r := newRepo(t)
	text := "---\nname: reviewer\n---\n"
	base := r.commit(tree{".claude/agents/reviewer.md": file(text)})
	head := r.commit(tree{".claude/agents/team/reviewer.md": file(text)}, base)

	out := run(t, "-base", base, "-head", head)

	require.Equal(t, output{
		code: 1,
		stdout: "Refused:\n" +
			"  \".claude/agents/reviewer.md\": " +
			"under .claude/agents/, which needs the settings-change label\n" +
			"  \".claude/agents/team/reviewer.md\": " +
			"under .claude/agents/, which needs the settings-change label\n",
	}, out)
}

// Git records a file, symlink or submodule at the folder's own path, which this Mac puts
// in the folder's place, and a symlink under it takes its text from a target that can
// change unseen.
func TestRefusesSomethingElseInPlaceOfTheAgentsFolderOrUnderItWhateverTheLabels(t *testing.T) {
	agents, reviewer, team := ".claude/agents", ".claude/agents/reviewer.md", ".claude/agents/team"
	cases := []struct {
		name            string
		path            string
		notRegularFiles []string
	}{
		{"a file in the folder's place", agents, nil},
		{"a file in the folder's place, in another case", ".Claude/Agents", nil},
		{"a symlink in the folder's place", agents, []string{agents}},
		{"a symlink under it", reviewer, []string{reviewer}},
		{"a symlink in a folder's place under it", team, []string{team}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			change := protectedpaths.Change{
				Paths:           []string{c.path},
				NotRegularFiles: c.notRegularFiles,
			}

			verdict := protectedpaths.Judge(change, []string{"settings-change"})

			require.Equal(t,
				[]protectedpaths.Refusal{
					{Path: c.path, Reason: protectedpaths.NotAnAgentDefinition},
				},
				verdict.Refusals)
		})
	}
}

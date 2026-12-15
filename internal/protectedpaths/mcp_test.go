package protectedpaths_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/protectedpaths"
)

// A root .mcp.json starts its servers in every later session (R20).
func TestRefusesAChangeToTheRootsMCPServersWithoutTheSettingsChangeLabel(t *testing.T) {
	for _, c := range changesTo(".mcp.json") {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := r.commit(c.before)
			head := r.commit(c.after, base)

			out := run(t, "-base", base, "-head", head, "-labels", "acceptance-change")

			require.Equal(t, output{
				code: 1,
				stdout: "Refused:\n  \".mcp.json\": " +
					"the root's MCP servers, which need the settings-change label\n",
			}, out)
		})
	}
}

func TestLetsABeadWithTheSettingsChangeLabelChangeTheRootsMCPServers(t *testing.T) {
	for _, c := range changesTo(".mcp.json") {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := r.commit(c.before)
			head := r.commit(c.after, base)

			out := run(t, "-base", base, "-head", head, "-labels", "settings-change")

			require.Equal(t, output{code: 0}, out)
		})
	}
}

// This Mac's filesystem writes each of these where .mcp.json is, and the owner approves a
// change to that file alone.
func TestRefusesAnotherNameForTheRootsMCPServersWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name string
		path string
	}{
		{"with its name in another letter case", ".MCP.json"},
		{"with its suffix in another letter case", ".mcp.JSON"},
		{"with a long s", ".mcp.jſon"},
		{"as a folder", ".mcp.json/x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.NotTheMCPServers}},
				judgePath(c.path, "settings-change").Refusals)
		})
	}
}

func TestRefusesSomethingElseInPlaceOfTheRootsMCPServersWhateverTheLabels(t *testing.T) {
	cases := []struct {
		name  string
		entry entry
	}{
		{"a symlink", symlink("servers.json")},
		{"an executable", entry{mode: "100755", text: "{}"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := r.commit(tree{".mcp.json": file("{}")})
			head := r.commit(tree{".mcp.json": c.entry}, base)

			out := run(t, "-base", base, "-head", head, "-labels", "settings-change")

			require.Equal(t, output{
				code: 1,
				stdout: "Refused:\n  \".mcp.json\": " +
					"another name for .mcp.json, or not one plain file in its place, " +
					"which no label lets through\n",
			}, out)
		})
	}
}

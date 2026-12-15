package protectedpaths

import (
	"fmt"
	"strings"
)

// Verdict is what the merging agent acts on.
type Verdict struct {
	Refusals []Refusal
	// Gates are the changed paths the checks or the deploys read, for the merging agent to
	// match against the bead.
	Gates []string
}

// Refusal is a path the branch may not change, or an object it may not add, and why.
type Refusal struct {
	Path   string
	Reason Reason
}

// Reason says why a path or an object is refused.
type Reason string

// The reasons a path is refused.
const (
	ProcessDoc Reason = "a process doc, which only the orchestrator changes, on master"
	Acceptance Reason = "under acceptance/, which needs the acceptance-change label"
	// R14: the owner approves each change.
	SharedSettings       Reason = "the shared settings, which need the settings-change label"
	NotTheSharedSettings Reason = "another name for .claude/settings.json, or not one plain file in its place"
	PersonalSettings     Reason = "the personal settings, which no branch carries"
	// R20: the owner approves these as R14's settings.
	MCPServers       Reason = "the root's MCP servers, which need the settings-change label"
	NotTheMCPServers Reason = "another name for .mcp.json, or not one plain file in its place, " +
		"which no label lets through"
	AgentDefinition      Reason = "under .claude/agents/, which needs the settings-change label"
	NotAnAgentDefinition Reason = "in the place of .claude/agents/, " +
		"or not one plain file under it, which no label lets through"
	SkillHooks Reason = "a skill's or command's file that has or had hooks, " +
		"which needs the settings-change label"
	UnreadableSkill Reason = "a skill's or command's file whose hooks the check can't read, " +
		"which needs the settings-change label"
	SkillUnderAnotherSpelling Reason = "a skill's or command's file spelled so this Mac " +
		"can take it for another, which needs the settings-change label"
	NotASkill Reason = "in the place of a skill's folder, its SKILL.md or .claude/commands/, " +
		"or not one plain file there, which no label lets through"
	// air-tq7.18 O1: a session started in that folder runs it, and no R14 approval covers it.
	ConfigurationBelowTheRoot Reason = "Claude Code configuration below the root, which no branch carries"
	// Air has no submodules, and the commit a gitlink names can hold any protected path.
	Submodule Reason = "a submodule, which air has none of"
	// R2: only the owner's acceptance session writes scenario files.
	ScenarioFile          Reason = "a scenario file, which only the owner's acceptance session changes"
	RulesUnderAnotherName Reason = "a name this Mac takes for CLAUDE.md or DECISIONS.md"
	InPlaceOfAFolder      Reason = "in the place of a folder that holds protected paths"
	// CLAUDE.md rule 9: no way round dependency safety.
	ModuleOverride Reason = "a go.work file or a vendor/ folder, which swap the modules the checks build from"
)

// ReportedByFsck is why an object the branch adds is refused, given the id of what git fsck
// reports of it, like treeNotSorted.
func ReportedByFsck(messageID string) Reason {
	return Reason("an object the branch adds, which git fsck reports as " + messageID)
}

// String writes each path escaped to ASCII, so a ligature can't pass for the letters it
// stands for, nor a line end in a path write a line of its own.
func (v Verdict) String() string {
	var out strings.Builder
	if len(v.Refusals) > 0 {
		out.WriteString("Refused:\n")
		for _, refusal := range v.Refusals {
			fmt.Fprintf(&out, "  %+q: %s\n", refusal.Path, refusal.Reason)
		}
	}
	if len(v.Gates) > 0 {
		out.WriteString("Gates changed; match each against the bead:\n")
		for _, gate := range v.Gates {
			fmt.Fprintf(&out, "  %+q\n", gate)
		}
	}
	return out.String()
}

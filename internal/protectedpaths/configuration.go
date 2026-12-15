package protectedpaths

import (
	"slices"
	"strings"
)

// The Claude Code configuration at the root that R20 adds to R14's approval: the MCP
// servers every later session starts without asking, and the subagents, each of which can
// set its own permissions, hooks and MCP servers.
const (
	mcpServers   = ".mcp.json"
	agentsFolder = ".claude/agents"
)

// The files whose frontmatter can carry hooks (R20): a skill's SKILL.md, and any file
// under .claude/commands/, which takes a skill's frontmatter.
const (
	skillsFolder   = ".claude/skills"
	skillFile      = "SKILL.md"
	commandsFolder = ".claude/commands"
)

// reasonToRefuseConfiguration refuses a change to what R20 names, R14's settings apart.
func reasonToRefuseConfiguration(path string, change Change, labels []string) (Reason, bool) {
	folded := fold(path)
	switch {
	case isAt(folded, mcpServers):
		return reasonToRefuseMCPServers(path, change, labels)
	case isAt(folded, agentsFolder):
		return reasonToRefuseSubagent(path, folded, change, labels)
	case isSkillFile(folded):
		return reasonToRefuseSkillFile(path, change, labels)
	case isInPlaceOfASkill(folded):
		return NotASkill, true
	}
	return "", false
}

func reasonToRefuseMCPServers(path string, change Change, labels []string) (Reason, bool) {
	if path != mcpServers || slices.Contains(change.NotRegularFiles, path) {
		return NotTheMCPServers, true
	}
	return withoutApproval(labels, MCPServers)
}

// reasonToRefuseSubagent refuses whatever the labels an entry at the folder's own
// path, which git diff-tree -r lists only when it isn't a folder, and anything but a regular
// file under it, like a symlink, whose target can change unseen.
func reasonToRefuseSubagent(path, folded string, change Change, labels []string) (Reason, bool) {
	if folded == fold(agentsFolder) || slices.Contains(change.NotRegularFiles, path) {
		return NotAnAgentDefinition, true
	}
	return withoutApproval(labels, AgentDefinition)
}

// isSkillFile reports whether a folded path names a skill's SKILL.md, or lies under
// .claude/commands/. Claude Code reads no SKILL.md deeper in a skill's folder.
func isSkillFile(folded string) bool {
	inSkills := pathInSkills(folded)
	isSkillMD := len(inSkills) == 2 && inSkills[1] == fold(skillFile)
	return isSkillMD || strings.HasPrefix(folded, fold(commandsFolder)+"/")
}

// isInPlaceOfASkill reports whether a folded path names an entry in the place of a skill's
// folder or of .claude/commands/, which git diff-tree -r lists only when it isn't a folder,
// or lies under a skill's SKILL.md, which makes a folder of it. Its caller takes a
// SKILL.md itself first.
func isInPlaceOfASkill(folded string) bool {
	inSkills := pathInSkills(folded)
	isAtSkillMD := len(inSkills) > 1 && inSkills[1] == fold(skillFile)
	return len(inSkills) == 1 || isAtSkillMD || folded == fold(commandsFolder)
}

// pathInSkills splits what follows .claude/skills/ in a folded path at each /, or returns
// nil for a path that doesn't lie under it.
func pathInSkills(folded string) []string {
	inSkills, isInSkills := strings.CutPrefix(folded, fold(skillsFolder)+"/")
	if !isInSkills {
		return nil
	}
	return strings.Split(inSkills, "/")
}

// reasonToRefuseSkillFile refuses a change to the hooks in a skill's or command's
// frontmatter, which R20 has the owner approve, and anything but a regular file there,
// whatever the labels. Other changes need only review.
func reasonToRefuseSkillFile(path string, change Change, labels []string) (Reason, bool) {
	switch {
	case slices.Contains(change.NotRegularFiles, path):
		return NotASkill, true
	case slices.Contains(labels, settingsChange):
		return "", false
	}
	if reason, isRefused := reasonToRefuseHooksChange(change.SkillFiles[path]); isRefused {
		return reason, true
	}
	if !isInItsOwnSpelling(path) {
		return SkillUnderAnotherSpelling, true
	}
	return "", false
}

// isInItsOwnSpelling reports whether a skill's or command's file is named as this Mac folds
// it, SKILL.md apart. No two names in that form fold alike, so neither can take the
// other's place on checkout.
func isInItsOwnSpelling(path string) bool {
	folded := fold(path)
	if strings.HasPrefix(folded, fold(commandsFolder)+"/") {
		return path == folded
	}
	return path == strings.TrimSuffix(folded, fold(skillFile))+skillFile
}

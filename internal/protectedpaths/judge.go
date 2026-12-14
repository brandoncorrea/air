// Package protectedpaths judges whether a branch changes a path only the owner or the
// orchestrator may change, before the merging agent squashes it into master.
package protectedpaths

import (
	"slices"
	"strings"

	"golang.org/x/text/cases"
)

// Change is what a branch changes, from where it left master to its head.
type Change struct {
	// Paths are the paths the branch adds, changes or deletes, as Git records them.
	Paths []string
	// Pending is acceptance/pending where the branch left master and at its head.
	Pending Versions
	// SettingsReplaced reports that the first entry the head holds at exactly
	// .claude/settings.json isn't a regular file: a symlink, say. Only Duplicates
	// refuses a second entry there.
	SettingsReplaced bool
	// Duplicates are the paths at which the head's tree holds more than one entry. Git
	// can write such a tree, though no index holds one, and a merge lands the last entry.
	Duplicates []string
}

// Versions are a file where the branch left master and at its head.
type Versions struct {
	Before, After Version
}

// Version is a file's text at a commit, if the commit holds a regular file at exactly
// its path.
type Version struct {
	Text          string
	IsRegularFile bool
}

// acceptanceFolder holds the scenarios and their steps.
const acceptanceFolder = "acceptance"

// acceptanceChange labels a bead that may change acceptance/.
const acceptanceChange = "acceptance-change"

// The settings files say how every Claude Code session in the checkout and its worktrees
// runs. The personal one outranks the shared one, and .gitignore keeps it out.
const (
	sharedSettings   = ".claude/settings.json"
	personalSettings = ".claude/settings.local.json"
)

// settingsChange labels a bead whose change to sharedSettings the owner approved (R14).
const settingsChange = "settings-change"

// processDocs are the files and folders of ProcessDoc: the orchestrator's process docs
// docs/review-protocol.md names, apart from CLAUDE.md and DECISIONS.md (O1).
func processDocs() []string {
	return []string{
		"docs/briefs",
		"docs/orchestration.md",
		"docs/mail.md",
		"docs/review-protocol.md",
		"decisions/README.md",
		".claude/skills/acceptance",
		".claude/skills/mayor",
	}
}

// rulesFiles hold the Safety Rules and the owner rulings. The merging agent reads their
// diff itself (docs/briefs/merger.md).
func rulesFiles() []string {
	return []string{"CLAUDE.md", "DECISIONS.md"}
}

// gates are how the paths of the files the checks read begin: GNU make reads GNUmakefile
// and makefile before Makefile, and golangci-lint and gremlins take their config in
// several formats.
func gates() []string {
	return []string{"GNUmakefile", "Makefile", ".golangci", ".gremlins", ".github"}
}

// Judge refuses each path the branch may not change, given its bead's labels, and each
// path its head holds more than once, whatever the labels.
func Judge(change Change, labels []string) Verdict {
	var verdict Verdict
	for _, path := range change.Duplicates {
		verdict.Refusals = append(verdict.Refusals, Refusal{Path: path, Reason: HeldMoreThanOnce})
	}
	for _, path := range change.Paths {
		if reason, isRefused := reasonToRefuse(path, change, labels); isRefused {
			verdict.Refusals = append(verdict.Refusals, Refusal{Path: path, Reason: reason})
		}
		if isGate(path) {
			verdict.Gates = append(verdict.Gates, path)
		}
	}
	return verdict
}

func reasonToRefuse(path string, change Change, labels []string) (Reason, bool) {
	folded := fold(path)
	switch {
	case isAtAny(folded, processDocs()):
		return ProcessDoc, true
	case isAt(folded, personalSettings):
		return PersonalSettings, true
	case isAt(folded, sharedSettings):
		return reasonToRefuseSharedSettings(path, change, labels)
	case isInPlaceOfAProtectedFolder(folded):
		return InPlaceOfAFolder, true
	case isAnotherNameForRules(path, folded):
		return RulesUnderAnotherName, true
	case strings.HasSuffix(folded, ".feature"):
		return ScenarioFile, true
	case isAt(folded, acceptanceFolder):
		return reasonToRefuseUnderAcceptance(path, change, labels)
	}
	return "", false
}

func reasonToRefuseSharedSettings(path string, change Change, labels []string) (Reason, bool) {
	switch {
	case path != sharedSettings || change.SettingsReplaced:
		return NotTheSharedSettings, true
	case !slices.Contains(labels, settingsChange):
		return SharedSettings, true
	}
	return "", false
}

func reasonToRefuseUnderAcceptance(path string, change Change, labels []string) (Reason, bool) {
	switch {
	case path == pendingList && removesOnlyIDs(change.Pending):
		return "", false
	case !slices.Contains(labels, acceptanceChange):
		return Acceptance, true
	}
	return "", false
}

func isGate(path string) bool {
	folded := fold(path)
	return slices.ContainsFunc(gates(), func(gate string) bool {
		return strings.HasPrefix(folded, fold(gate))
	})
}

// fold folds a path's letter case as this Mac's filesystem does when it matches names,
// as Unicode folds it: ſ is s, and ﬆ is st (harvest J108).
func fold(path string) string {
	return cases.Fold().String(path)
}

// isAt reports whether a folded path is the name, or lies under it, as this Mac matches
// names.
func isAt(folded, name string) bool {
	name = fold(name)
	return folded == name || strings.HasPrefix(folded, name+"/")
}

// isInPlaceOfAProtectedFolder reports whether a folded path names acceptance/, or a folder
// on the way to a process doc. diff-tree -r lists no folder, so what Git records there is
// a file, symlink or submodule, which this Mac puts in the folder's place on checkout.
func isInPlaceOfAProtectedFolder(folded string) bool {
	return folded == fold(acceptanceFolder) || slices.ContainsFunc(processDocs(), func(doc string) bool {
		return strings.HasPrefix(fold(doc), folded+"/")
	})
}

// isAnotherNameForRules reports whether this Mac takes a path for a file of rules, or a
// folder in its place, though Git records it under another name.
func isAnotherNameForRules(path, folded string) bool {
	return slices.ContainsFunc(rulesFiles(), func(name string) bool {
		return path != name && isAt(folded, name)
	})
}

func isAtAny(folded string, names []string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return isAt(folded, name) })
}

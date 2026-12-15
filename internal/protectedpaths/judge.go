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
	// Gitlinks are the paths where the branch adds or changes a submodule's entry.
	Gitlinks []string
	// NotRegularFiles are the paths where the branch adds or changes something other than a
	// regular file, a 100644 blob: a symlink, an executable or a submodule.
	NotRegularFiles []string
	// Pending is acceptance/pending where the branch left master and at its head.
	Pending Versions
	// SkillFiles are each skill's or command's file the branch changes, where it left master
	// and at its head.
	SkillFiles map[string]Versions
	// FsckReports are what git fsck reports of the objects the branch adds, if it rejects
	// one: a tree holding a path twice, or its entries out of Git's order, say. Git looking
	// up a path in such a tree can find another entry than a merge lands, or none.
	FsckReports []FsckReport
}

// FsckReport is what git fsck reports of an object, named by its message id, like
// treeNotSorted.
type FsckReport struct {
	Object    string
	MessageID string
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

// settingsChange labels a bead whose change to sharedSettings, or to the configuration
// R20 names, the owner approved (R14).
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

// gates are how the paths of the files the checks and the deploys read begin: GNU make
// reads GNUmakefile and makefile before Makefile, golangci-lint, gremlins, vite and playwright take
// their config in several formats, and BuildKit reads Dockerfile.dockerignore before
// .dockerignore.
func gates() []string {
	return []string{
		// make check, make mutate, and the workflow that runs them on each merge.
		"GNUmakefile", "Makefile", ".golangci", ".gremlins", ".github", "mutation/",
		// The versions of the tools they run, gremlins and govulncheck among them. go.sum
		// only follows it.
		"go.mod",
		// The lock make mutate runs through, which runs gremlins in its place.
		"cmd/mutationlock/", "internal/mutationlock/",
		// The merging agent's own check, which governs every later merge.
		"cmd/protectedpaths/", "internal/protectedpaths/",
		// Its test keeps golangci-lint building every Go file, build tags included.
		"internal/lintconfig/",
		// air-api.bwawan.com's image.
		"Dockerfile", ".dockerignore",
		// make -C ui check. vitest reads vitest.config before vite.config, playwright reads
		// its config in several formats, the browser tests build the bake-off page with
		// vite.preview.config, vite loads .env, .env.local and .env.<mode>, which set what
		// the deployed page calls, oxlint skips what .eslintignore lists, and npm ci
		// reads npm-shrinkwrap.json before package-lock.json.
		"ui/GNUmakefile", "ui/Makefile", "ui/package.json", "ui/package-lock.json",
		"ui/npm-shrinkwrap.json", "ui/.npmrc", "ui/vite.", "ui/vitest.config",
		"ui/playwright.config", "ui/.eslintignore", "ui/.env",
		// make -C ui mutate: what Stryker mutates and how.
		"ui/mutation/",
		// npm in ui/ works in a folder above whose package.json makes ui/ a workspace, with
		// that folder's lock and config.
		"package.json", "package-lock.json", "npm-shrinkwrap.json", ".npmrc",
		// air.bwawan.com's image, and the headers it sends (R16).
		"ui/Dockerfile", "ui/.dockerignore", "ui/nginx.conf",
	}
}

// gateNames are how the names of the files the checks read begin, in any folder: Git
// reads a .gitattributes in each, and one can rewrite any file it checks out; oxlint
// lints each file of ui/ by its nearest config, types it by its nearest tsconfig.json or
// jsconfig.json, and skips what a .gitignore in any folder above the file lists.
func gateNames() []string {
	return []string{
		".gitattributes", ".oxlintrc", "oxlint.config", "tsconfig", "jsconfig", ".gitignore",
	}
}

// Judge refuses each path the branch may not change, given its bead's labels, and each
// object it adds that git fsck rejects, whatever the labels.
func Judge(change Change, labels []string) Verdict {
	var verdict Verdict
	for _, report := range change.FsckReports {
		refusal := Refusal{Path: report.Object, Reason: ReportedByFsck(report.MessageID)}
		verdict.Refusals = append(verdict.Refusals, refusal)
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
	if isSubmodule(path, folded, change) {
		return Submodule, true
	}
	return reasonToRefuseOtherwise(path, folded, change, labels)
}

func reasonToRefuseOtherwise(path, folded string, change Change, labels []string) (Reason, bool) {
	switch {
	case isAtAny(folded, processDocs()):
		return ProcessDoc, true
	case isAt(folded, personalSettings):
		return PersonalSettings, true
	case isAt(folded, sharedSettings):
		return reasonToRefuseSharedSettings(path, change, labels)
	case isConfigurationBelowTheRoot(folded):
		return ConfigurationBelowTheRoot, true
	case isModuleOverride(folded):
		return ModuleOverride, true
	case isInPlaceOfAProtectedFolder(folded):
		return InPlaceOfAFolder, true
	case isAnotherNameForRules(path, folded):
		return RulesUnderAnotherName, true
	case strings.HasSuffix(folded, ".feature"):
		return ScenarioFile, true
	case isAt(folded, acceptanceFolder):
		return reasonToRefuseUnderAcceptance(path, change, labels)
	}
	return reasonToRefuseConfiguration(path, change, labels)
}

func reasonToRefuseSharedSettings(path string, change Change, labels []string) (Reason, bool) {
	if path != sharedSettings || slices.Contains(change.NotRegularFiles, path) {
		return NotTheSharedSettings, true
	}
	return withoutApproval(labels, SharedSettings)
}

// withoutApproval refuses a change for the reason unless its bead is labelled
// settings-change, which the orchestrator adds once the owner approves the change (R14).
func withoutApproval(labels []string, reason Reason) (Reason, bool) {
	if slices.Contains(labels, settingsChange) {
		return "", false
	}
	return reason, true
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
	name := folded[strings.LastIndex(folded, "/")+1:]
	isInAFolder := name != folded
	// A go.mod in a folder takes it out of ./..., so the checks skip it. The root's go.sum
	// only follows go.mod, which gates() lists.
	isModuleInAFolder := isInAFolder && (name == "go.mod" || name == "go.sum")
	return beginsWithAny(folded, gates()) || beginsWithAny(name, gateNames()) || isModuleInAFolder
}

// beginsWithAny reports whether a folded path or name begins with any of the beginnings,
// as this Mac matches names.
func beginsWithAny(folded string, beginnings []string) bool {
	return slices.ContainsFunc(beginnings, func(beginning string) bool {
		return strings.HasPrefix(folded, fold(beginning))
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

// isConfigurationBelowTheRoot reports whether a folded path names a .claude folder below the
// root, or lies under one, or names a .mcp.json there.
func isConfigurationBelowTheRoot(folded string) bool {
	belowTheRoot := strings.Split(folded, "/")[1:]
	return slices.Contains(belowTheRoot, ".claude") || strings.HasSuffix(folded, "/.mcp.json")
}

// isModuleOverride reports whether a folded path names a go.work file or its sums, or lies
// under a folder named vendor, in any folder.
func isModuleOverride(folded string) bool {
	parts := strings.Split(folded, "/")
	name := parts[len(parts)-1]
	return name == "go.work" || name == "go.work.sum" || slices.Contains(parts, "vendor")
}

// isSubmodule reports whether a path is a gitlink the branch adds, or a folded path names
// a .gitmodules file, in any folder.
func isSubmodule(path, folded string, change Change) bool {
	return slices.Contains(change.Gitlinks, path) || folded[strings.LastIndex(folded, "/")+1:] == ".gitmodules"
}

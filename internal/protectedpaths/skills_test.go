package protectedpaths_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/protectedpaths"
)

// A command takes a skill's frontmatter, hooks included, at any depth under
// .claude/commands/; a skill's frontmatter is in its SKILL.md alone.
func TestReadsTheTextOfEachSkillsOrCommandsFileWhereTheBranchLeftBaseAndAtItsHead(t *testing.T) {
	r := newRepo(t)
	base := r.commit(tree{
		".claude/skills/review/SKILL.md": file("before"),
		".claude/commands/deploy.md":     file("deleted"),
		"docs/guide.md":                  file("1"),
	})
	head := r.commit(tree{
		".claude/skills/review/SKILL.md": file("after"),
		// Git lists it before Plan's skill.md, so Read must read on past it.
		".claude/skills/Plan/reference.md": file("supporting"),
		".claude/skills/Plan/skill.md":     file("added"),
		".claude/skills/linked/SKILL.md":   symlink("../review/SKILL.md"),
		".claude/commands/team/ship.md":    file("command"),
		"docs/guide.md":                    file("2"),
	}, base)

	change, err := protectedpaths.Read(t.Context(), base, head)

	require.NoError(t, err)
	require.Equal(t, map[string]protectedpaths.Versions{
		".claude/commands/deploy.md":     {Before: listed("deleted")},
		".claude/commands/team/ship.md":  {After: listed("command")},
		".claude/skills/Plan/skill.md":   {After: listed("added")},
		".claude/skills/linked/SKILL.md": {},
		".claude/skills/review/SKILL.md": {Before: listed("before"), After: listed("after")},
	}, change.SkillFiles)
}

// The skill and the command the tests change, the review skill's frontmatter and body,
// and the hooks they add to it, in block and in flow style.
const (
	reviewSkill = ".claude/skills/review/SKILL.md"
	shipCommand = ".claude/commands/team/ship.md"
	reviewName  = "name: review\ndescription: Review a change.\n"
	reviewBody  = "Review it.\n"
	checkHooks  = "hooks:\n  PreToolUse:\n    - matcher: Bash\n" +
		"      hooks:\n        - type: command\n          command: ./check.sh\n"
	checkHooksFlow = "{PreToolUse: [{matcher: Bash, hooks: " +
		"[{type: command, command: ./check.sh}]}]}"
)

// skill is a skill's file with the frontmatter and the body given.
func skill(frontmatter, body string) protectedpaths.Version {
	return listed("---\n" + frontmatter + "---\n" + body)
}

// skillChange is a branch's change to a skill's or command's file.
type skillChange struct {
	name     string
	path     string
	versions protectedpaths.Versions
}

// judgeSkillFile judges a branch's change to a skill's or command's file.
func judgeSkillFile(c skillChange, labels ...string) []protectedpaths.Refusal {
	change := protectedpaths.Change{
		Paths:      []string{c.path},
		SkillFiles: map[string]protectedpaths.Versions{c.path: c.versions},
	}
	return protectedpaths.Judge(change, labels).Refusals
}

// hookedFileChanges are each way a branch can change a skill's or command's file that has
// hooks where the branch left master or at its head. Claude Code drops a file's hooks when
// it can't parse the frontmatter, or when the file is over 1,000,000 bytes (O1, O2).
func hookedFileChanges() []skillChange {
	plain := skill(reviewName, reviewBody)
	hooked := skill(reviewName+checkHooks, reviewBody)
	otherHooks := strings.ReplaceAll(checkHooks, "check.sh", "other.sh")
	wrapped := "name: review\ndescription: \"Review\na change.\"\n"
	padded := strings.Repeat(reviewBody, 1_000_000/len(reviewBody)+1)
	return []skillChange{
		{"hooks added", reviewSkill, protectedpaths.Versions{Before: plain, After: hooked}},
		{"hooks changed", reviewSkill, protectedpaths.Versions{
			Before: hooked,
			After:  skill(reviewName+otherHooks, reviewBody),
		}},
		{"hooks removed", reviewSkill, protectedpaths.Versions{Before: hooked, After: plain}},
		{"hooks in a new skill", reviewSkill, protectedpaths.Versions{After: hooked}},
		{"hooks in a deleted skill", reviewSkill, protectedpaths.Versions{Before: hooked}},
		{"hooks added to a command", shipCommand, protectedpaths.Versions{
			Before: plain,
			After:  hooked,
		}},
		{"hooks in a skill.md", ".claude/skills/review/skill.md", protectedpaths.Versions{
			After: hooked,
		}},
		{"the same hooks in flow style", reviewSkill, protectedpaths.Versions{
			Before: hooked,
			After:  skill(reviewName+"hooks: "+checkHooksFlow+"\n", reviewBody),
		}},
		{"its description, on one line", reviewSkill, protectedpaths.Versions{
			Before: hooked,
			After:  skill("name: review\ndescription: Review a branch.\n"+checkHooks, reviewBody),
		}},
		// Claude Code's parser rejects a line at column 0 that continues a value.
		{"its description, wrapped at column 0", reviewSkill, protectedpaths.Versions{
			Before: hooked,
			After:  skill(wrapped+checkHooks, reviewBody),
		}},
		{"its body", reviewSkill, protectedpaths.Versions{
			Before: hooked,
			After:  skill(reviewName+checkHooks, "Review all of it.\n"),
		}},
		{"its body, past 1,000,000 bytes", reviewSkill, protectedpaths.Versions{
			Before: hooked,
			After:  skill(reviewName+checkHooks, padded),
		}},
		{"a command's body", shipCommand, protectedpaths.Versions{
			Before: hooked,
			After:  skill(reviewName+checkHooks, "Ship all of it.\n"),
		}},
		{"a command's body, past 1,000,000 bytes", shipCommand, protectedpaths.Versions{
			Before: hooked,
			After:  skill(reviewName+checkHooks, padded),
		}},
	}
}

func TestRefusesAChangeToASkillWithHooksWithoutTheSettingsChangeLabel(t *testing.T) {
	for _, c := range hookedFileChanges() {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.SkillHooks}},
				judgeSkillFile(c, "acceptance-change"))
		})
	}
}

func TestLetsABeadWithTheSettingsChangeLabelChangeASkillWithHooks(t *testing.T) {
	for _, c := range hookedFileChanges() {
		t.Run(c.name, func(t *testing.T) {
			require.Empty(t, judgeSkillFile(c, "settings-change"))
		})
	}
}

// The label approves a skill's hooks, never a change to a process doc's skill.
func TestRefusesAChangeToTheHooksInAProcessDocsSkillWhateverTheLabels(t *testing.T) {
	paths := []string{".claude/skills/mayor/SKILL.md", ".claude/skills/acceptance/SKILL.md"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			c := skillChange{path: path, versions: protectedpaths.Versions{
				Before: skill(reviewName, ""),
				After:  skill(reviewName+checkHooks, ""),
			}}

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: path, Reason: protectedpaths.ProcessDoc}},
				judgeSkillFile(c, "settings-change"))
		})
	}
}

func TestRefusesASkillWithHooksMovedUnderBothItsPaths(t *testing.T) {
	r := newRepo(t)
	text := "---\n" + reviewName + checkHooks + "---\n" + reviewBody
	base := r.commit(tree{".claude/skills/review/SKILL.md": file(text)})
	head := r.commit(tree{".claude/skills/audit/SKILL.md": file(text)}, base)

	out := run(t, "-base", base, "-head", head)

	require.Equal(t, output{
		code: 1,
		stdout: "Refused:\n" +
			"  \".claude/skills/audit/SKILL.md\": " + string(protectedpaths.SkillHooks) + "\n" +
			"  \".claude/skills/review/SKILL.md\": " + string(protectedpaths.SkillHooks) + "\n",
	}, out)
}

// Claude Code reads a frontmatter after a byte order mark, blank lines or CRLF line ends,
// and a YAML parser may take a key in any of these forms for hooks.
func TestRefusesHooksAddedInAnyFormWithoutTheSettingsChangeLabel(t *testing.T) {
	flow, opening, closing := checkHooksFlow, "---\n"+reviewName, "\n---\n"
	cases := []struct{ name, text string }{
		{"in flow style", opening + "hooks: " + flow + closing},
		{"under a double-quoted key", opening + `"hooks": ` + flow + closing},
		{"under a single-quoted key", opening + `'hooks': ` + flow + closing},
		{"under an escaped key", opening + `"\x68ooks": ` + flow + closing},
		{"under a key in another letter case", opening + "Hooks: " + flow + closing},
		{"under a key YAML decodes from binary", opening + "!!binary aG9va3M=: " + flow + closing},
		{"through an alias", opening + "checks: &checks " + flow + "\nhooks: *checks" + closing},
		{"through a merge key", opening + "base: &base {hooks: " + flow + "}\n<<: *base" + closing},
		{"after a byte order mark", "\uFEFF---\n" + reviewName + checkHooks + "---\n"},
		{"after blank lines", "\n \t\n---\n" + reviewName + checkHooks + "---\n"},
		{"with CRLF line ends", strings.ReplaceAll(opening+checkHooks+"---\n", "\n", "\r\n")},
		{"with spaces after the opening ---", "--- \t\n" + reviewName + checkHooks + "---\n"},
		{"with spaces after the closing ---", "---\n" + reviewName + checkHooks + "--- \t\n"},
		{"with no line end after the closing ---", "---\n" + reviewName + checkHooks + "---"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			change := skillChange{path: reviewSkill, versions: protectedpaths.Versions{
				Before: skill(reviewName, ""),
				After:  listed(c.text),
			}}

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: reviewSkill, Reason: protectedpaths.SkillHooks}},
				judgeSkillFile(change))
		})
	}
}

// A file with no hooks at either end keeps the bead's rule: any edit but one to its hooks
// passes with no label.
func TestLeavesAnyOtherChangeToASkillWithoutHooks(t *testing.T) {
	plain := skill(reviewName, reviewBody)
	cases := []skillChange{
		{"its body", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  skill(reviewName, "Review all of it.\n"),
		}},
		{"its description", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  skill("name: review\ndescription: Review a branch.\n", reviewBody),
		}},
		{"a skill without a frontmatter", reviewSkill, protectedpaths.Versions{
			Before: listed(reviewBody),
			After:  listed("Review all of it.\n"),
		}},
		{"a new skill", reviewSkill, protectedpaths.Versions{After: plain}},
		{"a frontmatter of 64 KiB", reviewSkill, protectedpaths.Versions{
			Before: skill(reviewName, ""),
			After:  skill(frontmatterOfSize(64<<10), ""),
		}},
		{"a command's body", shipCommand, protectedpaths.Versions{
			Before: skill(reviewName, "Ship it.\n"),
			After:  skill(reviewName, "Ship all of it.\n"),
		}},
		{name: "a supporting file", path: ".claude/skills/review/reference.md"},
		{name: "a SKILL.md a folder deeper", path: ".claude/skills/review/examples/SKILL.md"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Empty(t, judgeSkillFile(c))
		})
	}
}

// frontmatterOfSize is the review skill's frontmatter, padded to its size in bytes.
func frontmatterOfSize(size int) string {
	notes := "notes: "
	padding := size - len(reviewName) - len(notes) - len("\n")
	return reviewName + notes + strings.Repeat("x", padding) + "\n"
}

// aliasBomb is a frontmatter whose aliases expand to ten billion values.
func aliasBomb() string {
	bomb := "l0: &l0 [x, x, x, x, x, x, x, x, x, x]\n"
	for level := 1; level <= 9; level++ {
		previous := fmt.Sprintf("*l%d", level-1)
		values := strings.Repeat(previous+", ", 9) + previous
		bomb += fmt.Sprintf("l%d: &l%d [%s]\n", level, level, values)
	}
	return bomb
}

// unreadableSkillChanges are changes to a skill's file whose hooks the check can't read
// where the branch left master or at its head.
func unreadableSkillChanges() []skillChange {
	plain := skill(reviewName, reviewBody)
	duplicateHooks := skill(reviewName+"hooks: {}\n"+checkHooks, reviewBody)
	return []skillChange{
		{"a frontmatter that doesn't parse", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  skill(reviewName+"notes: \"unclosed\n", ""),
		}},
		{"a key written twice", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  duplicateHooks,
		}},
		{"one where the branch left master", reviewSkill, protectedpaths.Versions{
			Before: duplicateHooks,
			After:  plain,
		}},
		{"a frontmatter larger than 64 KiB", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  skill(frontmatterOfSize(64<<10+1), ""),
		}},
		{"aliases past what the parser expands", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  skill(reviewName+aliasBomb(), ""),
		}},
		{"an opening --- with no closing one", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  listed("---\n" + reviewName + checkHooks),
		}},
		// Claude Code has a reader that ends a frontmatter at the first --- anywhere.
		{"a --- inside the frontmatter", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  skill("name: review\ndescription: Review --- then ship.\n", reviewBody),
		}},
		{"a second YAML document", reviewSkill, protectedpaths.Versions{
			Before: plain,
			After:  skill(reviewName+"...\n"+checkHooks, ""),
		}},
	}
}

func TestRefusesASkillWhoseHooksTheCheckCannotReadWithoutTheSettingsChangeLabel(t *testing.T) {
	for _, c := range unreadableSkillChanges() {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.UnreadableSkill}},
				judgeSkillFile(c))
		})
	}
}

func TestLetsABeadWithTheSettingsChangeLabelChangeASkillWhoseHooksTheCheckCannotRead(t *testing.T) {
	for _, c := range unreadableSkillChanges() {
		t.Run(c.name, func(t *testing.T) {
			require.Empty(t, judgeSkillFile(c, "settings-change"))
		})
	}
}

// A symlink takes its text from a target that can change unseen, and this Mac puts what
// Git records at a folder's own path in the folder's place.
func TestRefusesSomethingElseInPlaceOfASkillOrCommandWhateverTheLabels(t *testing.T) {
	team := ".claude/commands/team"
	cases := []struct {
		name            string
		path            string
		notRegularFiles []string
	}{
		{"a symlink at a skill's SKILL.md", reviewSkill, []string{reviewSkill}},
		{"a symlink under .claude/commands/", shipCommand, []string{shipCommand}},
		{"a symlink in a folder's place under .claude/commands/", team, []string{team}},
		{"an entry in a skill's folder's place", ".claude/skills/review", nil},
		{"an entry in a skill's folder's place, in another case", ".claude/Skills/Review", nil},
		{"an entry in the place of .claude/commands/", ".claude/commands", nil},
		{"a folder in the place of a skill's SKILL.md", ".claude/skills/review/SKILL.md/x", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			change := protectedpaths.Change{
				Paths:           []string{c.path},
				NotRegularFiles: c.notRegularFiles,
			}

			verdict := protectedpaths.Judge(change, []string{"settings-change"})

			require.Equal(t,
				[]protectedpaths.Refusal{{Path: c.path, Reason: protectedpaths.NotASkill}},
				verdict.Refusals)
		})
	}
}

// On this Mac, two names that fold alike are one file, so on checkout a skill's file under
// another spelling can take the place of one with hooks, unseen.
func skillFilesUnderAnotherSpelling() []skillChange {
	versions := protectedpaths.Versions{After: skill(reviewName, reviewBody)}
	var changes []skillChange
	for _, path := range []string{
		".claude/skills/review/skill.md",
		".claude/skills/Review/SKILL.md",
		".Claude/skills/review/SKILL.md",
		".claude/ſkills/review/SKILL.md",
		".claude/commands/Ship.md",
	} {
		changes = append(changes, skillChange{name: path, path: path, versions: versions})
	}
	return changes
}

func TestRefusesASkillsFileUnderAnotherSpellingWithoutTheSettingsChangeLabel(t *testing.T) {
	for _, c := range skillFilesUnderAnotherSpelling() {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t,
				[]protectedpaths.Refusal{
					{Path: c.path, Reason: protectedpaths.SkillUnderAnotherSpelling},
				},
				judgeSkillFile(c))
		})
	}
}

func TestLetsABeadWithTheSettingsChangeLabelChangeASkillsFileUnderAnotherSpelling(t *testing.T) {
	for _, c := range skillFilesUnderAnotherSpelling() {
		t.Run(c.name, func(t *testing.T) {
			require.Empty(t, judgeSkillFile(c, "settings-change"))
		})
	}
}

// A skill's file is the branch's to write, so the check reads it as untrusted input.
func FuzzJudgesAnySkillsFileWithoutPanicking(f *testing.F) {
	for _, text := range []string{
		"---\n" + reviewName + checkHooks + "---\n" + reviewBody,
		"---\r\n" + reviewName + "hooks: {PreToolUse: []}\r\n---\r\n",
		"\n---\n" + reviewName + "shared: &shared {hooks: x}\n<<: *shared\n---\n",
		"---\n" + reviewName + aliasBomb() + "---\n",
		"---\n" + reviewName + "...\n",
		reviewBody,
	} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		judgeSkillFile(skillChange{path: reviewSkill, versions: protectedpaths.Versions{
			Before: skill(reviewName, ""),
			After:  listed(text),
		}})
	})
}

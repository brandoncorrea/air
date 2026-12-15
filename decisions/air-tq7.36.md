# air-tq7.36 — Enforce R20 in the protected-paths check

Judgment calls by impl-air-tq7.36, 2026-12-15, from Claude Code's docs (skills,
subagents, the `.claude` directory, workflows, hooks) and its 2.1.347 release.

## D1. A command is judged as a skill

The docs give a file under `.claude/commands/` every field of a skill's frontmatter but
`name` and `paths`, so `hooks` too, and Claude Code lists one in a subfolder as
`/sub:<name>`. So any file at any depth under `.claude/commands/` is judged as a skill's
SKILL.md is, by whether its frontmatter has hooks. An entry in the folder's own place, and
anything but a regular file under it, is refused whatever the labels.

## D2. A skill's frontmatter is in `.claude/skills/<skill>/SKILL.md` alone

Claude Code listed a skill at that depth and not one a folder deeper, which matches the
docs. So a SKILL.md deeper in a skill's folder is a supporting file, and passes with no
label. Git records an entry at `.claude/skills/<skill>` itself only when it isn't a
folder, so any entry there is refused whatever the labels, a regular file included, as is
a folder in a SKILL.md's place.

## D3. The check reads a frontmatter as widely as any of Claude Code's readers

Claude Code 2.1.347 holds several frontmatter patterns. Some take an opening `---` after
a byte order mark, blank lines or CRLF line ends, and one ends the frontmatter at the
first `---` anywhere. The check takes the widest opening: white space, a byte order mark
included, before the `---` and after it on its line. It closes at the first line that is
`---` and spaces or tabs, and can't read a frontmatter that holds another `---`. Then any
frontmatter Claude Code reads is either none or the check's, so whatever hooks it could
run, the check saw. Weighed: matching one pattern exactly, which would miss hooks
another reader finds.

A skill whose description holds `---` needs the label for any change. A reader that
stops reading hooks the check reads can't remove them unseen: under O1 and O2, any change
to a file with hooks at either end needs the label.

## D4. Whether a file has hooks is read as YAML decodes it

`go.yaml.in/yaml/v3` decodes the frontmatter, resolving aliases and merge keys. A file
has hooks when a top-level key decodes to a string this Mac folds to `hooks`: quoted,
escaped, `!!binary` or `Hooks`. The check doesn't compare hooks: any change to a file
that has them at either end needs the label (O1, O2), restyling them included.

What's left open is a file the check reads as having no hooks at either end, while
Claude Code's parser, Bun's, finds them. The reviewer tried 26 ways to write a key, and I
tried 28 more: tab indentation, a tab before the colon, a lone CR, NEL, U+2028 and U+2029
as line breaks, comments ended by a lone CR, and keys written as block scalars. Wherever
Bun 1.4.5 finds a top-level `hooks`, the check finds one too, or can't read the
frontmatter.

## D5. What the check can't read needs the label, at base or at head

A frontmatter that doesn't parse, holds a key twice, expands aliases past the decoder's
bound, has no closing `---`, holds another `---` (D3), or holds a second YAML document,
which a reader that takes the first alone would miss. The same goes for one larger than
64 KiB, counted after CRLF becomes LF. Its test builds a 64 KiB input rather than lowering
the limit: that takes microseconds, and lowering it would need a setting no caller varies
(CLAUDE.md rule 3).

## D6. A skill's or command's file under another spelling needs the label

On this Mac two names that fold alike are one file. A branch adding a `skill.md` without
hooks beside a `SKILL.md` with hooks drops them on checkout, and `skill.md` judged alone
shows no change to hooks. So a file not named as this Mac folds it, SKILL.md apart,
needs the label even when its hooks don't change. No two names in that form fold alike.
The bead names `skill.md`'s hooks; this goes past it, to fail safe.

## D7. What the head holds at a path is read from `git diff-tree`'s modes

`NotRegularFiles` replaces the settings' own `git ls-tree` of the head (air-tq7.19 D1):
the check reads the mode the head gives each path it changes, as air-tq7.32 D1 does for
gitlinks, and master holds none of these. In a tree that holds a path twice or is out of
Git's order, `git diff-tree` can list the settings as a symlink, once or twice. `git fsck`
refuses such a tree anyway, and its two tests now show the settings refused too.

An executable is refused wherever a symlink is: at `.mcp.json`, under `.claude/agents/`,
and at a skill's or command's file. The bead names symlinks. The check calls only a
100644 blob a regular file (air-tq7.15 D1), and nothing there needs to be executable.

## D8. A skill's `allowed-tools`, and `.claude/workflows/`, are left to review

The docs show that a skill's or command's `allowed-tools` pre-approves tools. R20 names
a skill's hooks alone and leaves other skill edits to review, so the check does too.
air-mayor was told, since the owner was told only of hooks. `.claude/workflows/*.js` is
the one file under the root's `.claude/` that neither R14 nor R20 names. The docs give a
workflow no way to set hooks, permissions or MCP servers, since its subagents run under
the session's permission rules, so it is no reason to stop.

## O1. Any change to the frontmatter of a file with hooks needs the label

The orchestrator's ruling (air-mayor, 20261215T183258Z-orchestrator-O1.md), answering
round 1's F1. It is not the owner's.

In a skill's or command's file whose frontmatter holds hooks at either end, any change to
the frontmatter needs `settings-change`, the description included. The bead's criterion
"Any other skill edit, the body, the frontmatter's description … passes with no label"
now holds only for a file with no hooks at either end. The bead is amended to match.

- F1 shows that editing anything in a hooked skill's frontmatter can switch its hooks off
  or on: Claude Code drops the whole frontmatter when its own parser rejects it. So, in
  such a file, a frontmatter edit is an edit to its hooks, which R20 puts under the
  owner's approval.
- It doesn't depend on matching Bun's YAML parser line by line, which could break with
  any Claude Code release.
- It costs nothing today: no skill or command has hooks.

The column-0 strictness rule the reviewer offered first is dropped. The wider rule leaves
none of the cases in D4 open.

## O2. Any change to a file with hooks needs the label, its body included

The orchestrator's ruling (air-mayor, 20261215T183404Z-orchestrator-O2.md), widening O1.
It is not the owner's.

Claude Code 2.1.347 skips a `SKILL.md` over 1,000,000 bytes, hooks and all
(`files/20261215T183345Z-reviewer-skill-size-probe.log`). Under O1, padding a hooked
skill's body would still remove its hooks with no label, and later releases may add other
ways to drop a file. So in a skill's or command's file that holds hooks at either end,
any change to the file needs `settings-change`: the frontmatter or the body, whatever its
size. A file with no hooks at either end keeps the bead's rule, so any edit but one to
its hooks passes with no label. No size threshold is needed, and the 64 KiB limit on a
frontmatter (D5) stays.

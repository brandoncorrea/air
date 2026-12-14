# air-tq7.15 — Refuse a change to .claude/settings.json without the owner's approval

Judgment calls by impl-air-tq7.15, 2026-12-14.

## D1. The label passes only a plain file at exactly `.claude/settings.json`

The bead has the check refuse another name for the file, and a symlink or folder in its
place, without saying whether `settings-change` lets them through. It doesn't: the owner
approves what the file says, a symlink would take that from a target the check never
reads again, and no approved change needs another spelling. An executable is refused
too, as the check calls only a `100644` blob a regular file (air-tq7.5 D3). Deleting the
file passes with the label.

A tree can hold the path twice (`git mktree` writes one), and the squash keeps the last
entry, so two entries are refused too, even two plain files (review round 1, F1).

## D2. No branch changes `.claude/settings.local.json`, deletions included

The bead refuses the file whatever the labels. A branch that removes one already on
`master` is refused too: it shouldn't be there, and removing it is the orchestrator's.

## D3. Only the root's settings files are guarded

R14 and the bead name `.claude/settings.json` at the root. A settings file in a
subfolder's `.claude/` is left to air-tq7.18 rather than widened here.

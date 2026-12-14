# air-tq7.5 — Refuse a merge that changes a protected path

Judgment calls by impl-air-tq7.5, 2026-12-14.

## D1. Paths are folded by `golang.org/x/text/cases`, Unicode's full case folding

Tried on this Mac with `git worktree add`: a branch that adds `docs/orcheﬆration.md`
(an st ligature), `Makeﬁle` (an fi ligature) or `claude.md` overwrites
`docs/orchestration.md`, `Makefile` or `CLAUDE.md` on checkout. Go's `strings.ToLower`
leaves ſ alone, and `strings.ToUpper` maps one letter to one, so it leaves ﬅ, ﬆ and ﬁ.
`cases.Fold()` maps exactly the eleven letters harvest J108 found the filesystem takes for
ASCII (ß, ẞ, ſ, the Kelvin sign and seven ligatures), and keeps apart the dotless ı, İ and
fullwidth letters, as the filesystem does (harvest J110). The module was already in
`go.sum`, an indirect dependency of the tools. Weighed: a table of those eleven letters,
which would hold only what harvest happened to try.

## D2. A scenario file is refused even on a bead labelled `acceptance-change`

The bead says the label lets a change to `acceptance/` through. `docs/briefs/merger.md`
step 2 lets a labelled bead through only if it changes no scenario file, and R2 has the
owner's acceptance session alone write them, so the check keeps that rule rather than
loosen the gate it replaces. A scenario file is any path under `acceptance/` ending in
`.feature`, in any letter case.

## D3. The pending list is read as lines, with no format of its own

No doc gives `acceptance/pending` a format yet; air-nvi.5 creates it. So the check asks
only that the list at the head is the list where the branch left `master` with whole
lines taken out, the rest unchanged and in order, and that each line taken out is one
scenario id, `<AREA>-<number>` (`docs/standards/testing.md`), and nothing else. Any
format with an id to a line passes a removal; any other edit is refused. Harvest instead
fixes the format, one id to a line and nothing else, and refuses a list that breaks it:
that choice belongs to air-nvi.5. The list must be a regular file at exactly its path
where the branch left `master` and at its head, so deleting it, or making it a symlink,
needs the label.

## D4. Another name for `CLAUDE.md` or `DECISIONS.md` is refused

The bead lists neither, but has the check catch a case or Unicode variant of a protected
path, and these two hold the Safety Rules and the owner rulings. Tried on this Mac: a
branch that adds `claude.md` overwrites `CLAUDE.md` on `git worktree add`, and
`git diff <base> <head> -- CLAUDE.md`, the merging agent's read of the rules, prints
nothing. So a path this Mac takes for either file, or a folder in its place, is refused
whatever the labels, as harvest J109 does for its `DECISIONS.md`. `CLAUDE.md` and
`DECISIONS.md` themselves stay with the merging agent's diff: each holds text a branch
may change.

## D5. A gate is listed by how its path begins, `GNUmakefile` included

The grep the check replaces matched `Makefile`, `.golangci`, `.gremlins` and `.github/` at
the start of a path. The check keeps those beginnings, so `.golangci.toml` and
`.gremlins.yml`, which the tools also read, are listed, and adds `GNUmakefile`, which GNU
make reads before `makefile` and `Makefile` on any filesystem. Listing a path that isn't
a gate costs the merging agent a glance; missing one lets a gate change unread.

## D6. The check takes the labels as a flag, and exits 2 when it can't check

`go run ./cmd/protectedpaths -base <commit> -head <commit> -labels <a,b>`: the bead gives
the check a base, a head and the bead's labels, so it reads no bead itself and needs no
`bd` in its tests. Without `-labels` it judges as if the bead had none, the stricter
side. It exits 0 when it refuses nothing, 1 when it refuses a path, and 2 when it can't
read the change or write the verdict. `go run` reports any of those but 0 as its own
exit 1, after printing `exit status <code>`, so the merging agent stops on anything but
0. Each revision is resolved to its commit once, so a branch an agent commits to during
the check is read at one commit throughout, and a revision such as `--independent`
can't reach `git merge-base` as an option, where it would make the diff empty.

## O1. The check refuses `decisions/README.md` and `.claude/skills/acceptance/` too

The orchestrator's ruling, not the owner's (`20261214T183142Z-orchestrator-O1.md`,
answering air-tq7.14): a branch's change to either is refused whatever the labels, as the
other process docs are. `docs/review-protocol.md` names both as the orchestrator's, and
the acceptance skill governs how the owner approves scenarios. `CLAUDE.md` and
`DECISIONS.md` stay as they are: branches may change them outside the Safety Rules and
the owner rulings, which the merging agent's diff checks. D4 stands.

## D7. A scenario file is refused wherever it is (changes D2)

Round 1 of the review, F1, asked whether a labelled branch could put a symlinked folder
inside `acceptance/` that leads the suite to scenario files outside it. Rather than
depend on how `behave` walks folders, which air-nvi.5 sets up, the check refuses a path
ending in `.feature` anywhere, whatever the labels: only the owner's acceptance session
writes scenario files (R2), and it writes them under `acceptance/`, so a symlink can lead
only to approved ones. Left to the reviewer of a labelled bead: `behave`'s own config
under `acceptance/`, which could name a file of another suffix as a scenario file.

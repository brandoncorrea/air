# air-tq7.21 — Refuse a head tree git fsck reports as not sorted in the protected-paths check

Judgment calls by impl-air-tq7.21, 2026-12-14.

## D1. `git index-pack --strict` checks the branch's objects, not a `git mktree` round-trip

The check packs each object the head holds that the merge base lacks
(`git pack-objects --revs`) and indexes the pack with `git index-pack --strict`, which runs
`git fsck`'s checks on each object. One call refuses a tree out of order, a path held twice
(a file and a folder with one name included), zero-padded modes, and `.git`, `.`, `..` or
a slash in a name, as well as `git fsck`'s checks of commits and `.gitmodules`. `--strict`
makes its warnings errors, so it refuses more than `git fsck`; every local branch and
`master`'s whole history pass it. Weighed: rebuilding each of the head's trees with
`git ls-tree | git mktree` and comparing ids. `git mktree` writes a path held twice, or
`.git`, as given, so the round-trip misses both, and it costs two processes a tree.
Neither approach refuses a mode like `100664`, which `git fsck` only notes: Git reads it as
`100644` both when the check looks up a path and when a merge lands the tree, so the two
agree.

## D2. The fsck check replaces the duplicate count (changes air-tq7.19 D2)

It refuses every head the count refused, so the count, its reason and its table go.
Each refusal names the object `git fsck` reports and its message id, like
`duplicateEntries`, rather than the path held twice. Naming the path would take
`git rev-list --objects`, whose paths end at a newline a path can hold. air-tq7.19 D1
stands: the settings read checks only the first entry, and the fsck check refuses a
tree holding a second.

## D3. Only the objects the branch adds are checked (changes air-tq7.19 D2)

Objects the merge base reaches are `master`'s, already landed; refusing them would refuse
every branch until `master` changed them. air-tq7.19 refused a path held twice anywhere
in the head's tree, an unchanged folder from `master` included. A branch that changes
anything in such a folder writes a new tree, which is checked.

## D4. A refusal comes only from `git fsck`'s report; any other failure can't check

`git index-pack` exits 128 whether `git fsck` rejects an object or the run fails, so the
check reads its stderr for `object <id>: <message id>:`, the part of the report Git
doesn't translate. Each such line is a refusal (exit 1, as air-tq7.19 D3 has it); a
failure without one is exit 2. Only the id and the message id reach the verdict: the
rest of a report can quote the branch's own text, like a `.gitmodules` URL.

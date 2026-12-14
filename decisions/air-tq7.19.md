# air-tq7.19 — Refuse a head tree with duplicate entries in the protected-paths check

Judgment calls by impl-air-tq7.19, 2026-12-14.

## D1. The general refusal replaces the settings read's own count (changes air-tq7.15 D1)

The settings read counted the entries at `.claude/settings.json` and refused two. A
head holding any path twice is now refused whatever the labels, so the read asks only
whether its first entry is a plain file. Two entries there are still refused, with the
general reason rather than `NotTheSharedSettings`. Weighed: keeping both, which would
refuse the same head twice and keep a test the general one covers.

## D2. Duplicates are found from the head's full listing, not by `git fsck`

`git fsck` checks every object in the repository, which every worktree shares, so
another branch's broken tree would refuse this one, and it can't be pointed at one
commit's objects. So the check lists the head with `git ls-tree -r -t --full-tree` and
refuses each path listed more than once. `-t` lists folders, so a file and a folder with
one name count, as `git fsck` counts them. A duplicated folder refuses the folder and
each path under it that it repeats.

## D3. A head holding a path twice is refused, not left uncheckable

Such a head exits 1 with a refusal, rather than 2: the check reads the tree, and the
tree is what's wrong. Either stops the merging agent.

# air-tq7.32 — The protected-paths check passes a gitlink whatever its commit holds

## D1. A gitlink is judged where the branch adds or changes one

The check reads the new mode of each path the branch changes (`git diff-tree --raw`) and
refuses a path whose new mode is 160000. A gitlink master already holds and the branch
leaves alone isn't read, nor is one the branch deletes; master holds none. Scanning the
whole head tree would add a second read for a case that can't arise.

## D2. A `.gitmodules` is refused by name, in any folder, in any letter case

A gitlink can't act without one, and a `.gitmodules` alone is a configuration of
submodules air doesn't have. It is matched after `fold`, like every other name. Where a
gitlink and a protected name coincide, the submodule reason is the one given.

## D3. The merger brief still describes the old check

`docs/briefs/merger.md` lists what the check refuses and lacks the gitlink and
`.gitmodules` rule. It is the orchestrator's file, so this branch leaves it: the mayor
adds one sentence.

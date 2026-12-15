# air-tq7.30 — List the protected-paths check's code and the lint-config test as gates

Judgment calls by impl-air-tq7.30, 2026-12-15. The orchestrator decided, in the bead's
notes, to list `cmd/protectedpaths/`, `internal/protectedpaths/` and
`internal/lintconfig/`.

## D1. Listed by folder, as the mutation lock is

Each ends in a slash (air-tq7.23 D2), so the check lists what lies in the folders and not a
sibling. `internal/lintconfig/` holds only the test, so the folder stands for it.

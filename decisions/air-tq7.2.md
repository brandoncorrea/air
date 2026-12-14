# air-tq7.2 — Check each merge candidate once on GitHub Actions

## D1. golangci-lint comes from its release, checked against a pinned SHA-256

Not from golangci-lint-action: the action checks no checksum, and it builds its own
golangci-lint when the commit checked out holds a `.custom-gcl.yml`, a file the
protected-paths check doesn't list as a gate, so a candidate could choose its own linter.
The pinned checksum is the release's (`golangci-lint-2.16.0-checksums.txt`), and GitHub's
attestation ties that archive to golangci-lint's release workflow at `v2.16.0`
(`gh attestation verify`). Weighed: the action with `install-only`, a few lines shorter;
`go install`, which the checksum database verifies, but which golangci-lint advises
against and which rebuilds the linter on every cold cache.

## D2. Each action is pinned by commit, its tag in a comment

A tag can be moved to other code; a commit can't. zizmor checks that each commit is its
action's and matches the tag.

## D3. Only master's copy runs, and only on a full commit id

`--ref` chooses which copy of the workflow runs, so a run started from `queue/<bead>`
would check the candidate with its own copy. The first step fails such a run rather than
skipping the job, since a skipped job reads as a pass. A branch name or a short id could
name another commit by the time the checkout runs. The commit reaches the shell only
through `env`, never through `${{ }}`, and the step never echoes it.

## D4. A full mutation run replaces the changed-only run

Everything the changed-only run mutates, the full run mutates too, so running both
would spend GitHub's compute twice (R4).

## D5. A failing check skips the checks after it

GitHub's default. It spends least on a failing candidate, and the implementer ran every
check here before handing over, so a second failure seldom hides behind the first. Go's
checks run first, then ui/'s.

## D6. Only Go's modules and build cache are cached

setup-go caches them, keyed on `go.sum`, and saves only when a run passes and the key is
new; `go mod verify`, first in `make check`, catches a module changed in the cache. npm's
packages matter only on a run that touches ui/, and Playwright advises against caching
its browsers.

## D7. ui/ states its own Node, and gets every default Playwright browser

setup-node reads `engines.node` from `ui/package.json`, so ui/ states the Node it needs
once. Playwright's browsers are installed only when ui/ has Playwright, which it gains
with air-ylh.2, and all of its default ones, since which browsers air-ylh.2's tests run in
isn't settled. Finding Playwright takes an `npm ci`, so such a run installs ui/'s
packages twice.

## D8. The job runs on ubuntu-24.04, not ubuntu-latest

So the Ubuntu release under the checks changes only when this file does, not when
`ubuntu-latest` moves; GitHub still updates the image's tools weekly. Its git, 2.56
today, is past the 2.31 `mutation/changed.sh` needs, and its `/bin/sh` is dash, under
which `go test ./supervisor ./mutation` passes here.

## D9. The job times out after 30 minutes

`make check` takes about 10 s on this Mac and a full mutation run about 90 s; 30 minutes
bounds what a hung run costs (R4). Raise it when a checkpoint's run nears it.

## D10. No concurrency group

The merging agent starts one run per candidate. A group would only queue or cancel a run
it is waiting on.

## D11. The workflow has no unit tests

Only GitHub runs it. actionlint, with shellcheck, and zizmor check it, and a script runs
each step's shell here against stand-in candidates, as the handover says.

# air-tq7.20 — Build air's and the UI's images in the merge check when their image files change

## D1. An image is built only when its own files change

Air's when `Dockerfile`, `Dockerfile.dockerignore` or `.dockerignore` change; the UI's
when `ui/Dockerfile`, `ui/Dockerfile.dockerignore`, `ui/.dockerignore` or `ui/nginx.conf`
change. BuildKit reads `<Dockerfile>.dockerignore` in place of the context's
`.dockerignore`, so each is its image's own file, as the protected-paths check already
holds. Anything else builds nothing (R4). A change outside these can still break a build
that `make check` passes, like `go.mod`'s `go` line raised past the build image's Go, or a
file `//go:embed` reads that `.dockerignore` leaves out, and only the deploy would show
it. Widening the triggers spends GitHub's compute on most candidates, so it's filed for
the orchestrator to decide (air-tq7.27).

## D2. One step finds what the commit changes, and its failure fails the run

The step that found whether the commit touches `ui/` now sets three outputs, `ui`,
`air-image` and `ui-image`, each from the same `git diff --merge-base` against `master`.
The diff runs in an assignment, so under the runner's `bash -e` a diff that fails, as
with no `origin/master`, fails the run rather than reading as a change to nothing.

## D3. Air's image is built with the runner's own docker, not an action

`docker build` builds without pushing, and needs neither a registry login nor a
permission beyond `contents: read`. docker/build-push-action would add an action to pin
and nothing this check uses.

## D4. `/health` is asked until air answers, and only 200 passes

curl tries 11 times, a second apart, retrying every error: before air listens, docker's
proxy can accept a connection and drop it, which `--retry-connrefused` wouldn't retry. A
200 passes; any other status, or none (`000`), prints the container's log and fails the
step. The step doesn't stop the container: the runner is thrown away with the job.

## D5. The UI's image is checked by `make -C ui image-check`, after `make -C ui check`

That target already builds `ui/Dockerfile`, runs it and tests what nginx serves
(air-ecn.8), so the workflow only calls it. Its files lie under `ui/`, so a candidate
that changes them has run setup-node and `make -C ui check` first, and a cheaper failure
there skips the image (air-tq7.2 D5).

## O1. Five runs on GitHub after landing, one of them both good runs (orchestrator)

The orchestrator's ruling, not the owner's (`20261215T004130Z-orchestrator-O1.md`), on
review round 1's F2. One candidate changes `Dockerfile`, `ui/Dockerfile` and
`ui/nginx.conf` by a comment each and passes with both image steps in one job (R4). The
other four each fail alone, since a job stops at its first failing step: air's build,
air's container that never answers 200, the UI's headers, and the UI's build. A gate
never seen failing on its runner isn't proven, so `air-no-200` stays.

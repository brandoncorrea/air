# air-ecn.9 — Rework PR #34 to deploy the UI from ui/Dockerfile

Judgment calls by impl-air-ecn.9, 2026-12-14, on the infrastructure repository's
`air-ui` branch.

## D1. air-ui builds from `ui` with `ui/Dockerfile`, with no `/` or `./`

App Platform's app spec reference defines `source_dir` as the Docker build context and
`dockerfile_path` as the Dockerfile's path, both relative to the repo root, so the
Dockerfile's path doesn't start from `source_dir`. The provider passes both through
unchanged. Neither page shows a Dockerfile under a subfolder:

- the app spec reference's working example sets only `source_dir: /`. Its "File
  Structure Example", which it calls "not a working spec", pairs `source_dir: ./web`
  with `dockerfile_path: ./Dockerfile`, a Dockerfile at the root by those definitions;
- the Dockerfile reference writes `dockerfile_path: Dockerfile`, "the exact location
  where your Dockerfile is located in your repository".

So air-ui sets `ui` and `ui/Dockerfile`: the Dockerfile reference's bare form, and the
names air-ecn.8's bead gives. The module's defaults stay `/` and `/Dockerfile`, what
every other app builds from today. Weighed:

- `./ui` and `./ui/Dockerfile`, the app spec reference's form, found only in the
  listing it calls not a working spec. They name the same paths as `ui` and
  `ui/Dockerfile`.
- `/ui` and `/ui/Dockerfile`, to match the defaults' slashes, a form neither page shows
  for a subfolder.
- `Dockerfile` alone, which the definition makes the repo root's.

## D2. air.tf states port 8080; the instance size is the module's

`port = 8080` repeats the module's default, so removing it changes nothing rendered
(mutant M11 survives). It stays because it is the port ui/Dockerfile's nginx listens on,
and guesswho, harvest_night and openuss_dev state their 8080 the same way. The instance
size is left to the module's default, `apps-s-1vcpu-0.5gb`, App Platform's smallest
service size at $5 a month.

## O1. The infrastructure commits are pushed before this branch passes

Ruled by the orchestrator, not the owner, on review round 1, whose one finding was in
this file and which found the infrastructure commits safe to push: `air-ui` (8b06a31) is
pushed and #34's title and description updated before this branch's PASS. This branch
still needs a PASS before the merge queue, and any change to the infrastructure commits
goes back through review before it is pushed.

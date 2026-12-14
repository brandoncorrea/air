# air-ecn.3 — Open the infrastructure pull request that deploys the UI to air.bwawan.com

Judgment calls by impl-air-ecn.3, 2026-12-14, on the infrastructure repository's
`air-ui` branch.

## D1. The static site comes through the app module

The module gains an optional `static_site` (source dir, build command, output dir,
environment slug), null by default. Null renders the Docker service as before, from a
`dynamic "service"` block of one; set, it renders a `static_site` component from the
same GitHub repo and branch, with the module's domain, alerts and DNS record. Weighed: a
`digitalocean_app` of its own in `air.tf`, which leaves the module untouched but copies
its domain, alert and DNS wiring, and declares air unlike every other app.

## D2. The static site's four fields are required, and nothing else is checked

Air needs all four. Optional fields, or a check that rejects `port` and the runtime
variables beside `static_site`, would guard callers that don't exist; the variable's
description says those go unused. No ingress rule: the app's one component serves `/`,
as the other apps' services do, and no `catchall_document`, as air-ecn.1's handover
says.

## D3. The source is GitHub, deploying on push

The `git` source reads a public repo without App Platform's GitHub access, but can't
deploy on push. So App Platform needs access to `brandoncorrea/air` before the pull
request merges; the pull request asks the owner for it.

## D4. The app is `air-ui`, in `air.tf`

R15's backend, `air-api` at `air-api.bwawan.com`, can join it in the same file.

## D5. Mock-provider tests stand in for a local plan

The prompt forbids a plan here. To check D1's claim that the default is unchanged before
the CI plan runs with the owner's secrets, a scratch copy of the module ran
`terraform test` with mock providers, no backend and an empty environment, so no
credential was readable and nothing but the provider download left the machine. The
default case passed on the module before and after the change, the static-site case
passed after it, and five mutants of the module each failed a test. The tests stay in
scratch: the pull request may change only air's file and the module.

## O1. A mock-provider test is not a plan

Ruled by the orchestrator, not the owner, on D5: `terraform test` with mock providers,
no backend and no credentials may run here. What is forbidden is a plan or apply against
the real backend, or anything that reads the owner's credentials. A mock run only
fetches providers by the lock file and checks their hashes.

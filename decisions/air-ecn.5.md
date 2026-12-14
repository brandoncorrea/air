# air-ecn.5 — Open the infrastructure pull request that deploys air to air-api.bwawan.com

Judgment calls by impl-air-ecn.5, 2026-12-14, on the infrastructure repository's
`air-api` branch.

## D1. The health check is App Platform's readiness check on `/health`, and nothing else

The app module gains an optional `health_check_path`, null by default. Null renders no
`health_check` block, so every other app renders as before; set, it renders one with
only `http_path`, leaving App Platform's defaults for the rest. App Platform routes a
new deployment's traffic only once that check passes. Weighed:

- a `liveness_health_check` as well, which restarts a failing instance. The bead asks
  for one check, and `/health` says only that the process is up (air-ecn.2 D1), which a
  liveness check would add nothing to.
- a variable taking the whole `health_check` object, which no caller needs.

Provider 2.106.0 makes the block's fields optional and not computed. If App Platform
writes its defaults back into the spec, later plans will show them as a change on
air-api. Only an apply and the plan after it can show that.

## D2. `AIR_COMMIT` is `$${_self.COMMIT_HASH}`, at run time

App Platform's environment variable page lists `${_self.COMMIT_HASH}`, "git commit hash
used for this build", among a service's bindable variables, and says a component built
from a Dockerfile gets bindable variables only at run time. So the variable's scope is
`RUN_TIME`, the module's only scope for plain variables. `$${` is HCL's escape for a
literal `${`: `terraform console` 1.16.6 renders `"$${_self.COMMIT_HASH}"` as
`"${_self.COMMIT_HASH}"`, and the root test asserts that value. An unescaped `${` would
be a Terraform reference and fail `validate`.

## D3. `AIR_ALLOWED_ORIGINS` names the UI's origin from the zone, not from `air_ui`

It is `https://air.${data.cloudflare_zone.bwawan.name}`, one origin, as
`https://air.bwawan.com`. Weighed: a local shared with `air_ui`'s hostname, as
`openuss.tf` does, which ties the two together. That would be the second copy, not the
third (`CLAUDE.md`, rule 3), and it would put `air_ui` in this diff while #34's apply has
left it to be replaced; the orchestrator asked that nothing in `air_ui` change.

## D4. The app doesn't set `AIR_ADDRESS`

air's image sets `AIR_ADDRESS=:8080`, and the app's `http_port` is 8080 to match. App
Platform adds `PORT=8080` because no `PORT` is set; air ignores it. Setting `AIR_ADDRESS`
in the app too would put one value in two places.

## D5. App Platform's own CORS stays off

air answers CORS itself, exactly and on its routes alone (air-ecn.2 D3 to D5). App
Platform's `cors` would answer preflights at its edge, on paths air doesn't serve, and
the provider marks a service's `cors` deprecated. App Platform's docs don't say whether
its edge passes air's CORS headers through unchanged; the mayor's probe of
`https://air-api.bwawan.com` after the first build will show it.

## D6. Termination stays at App Platform's defaults

App Platform waits `drain_seconds`, 15 by default, after taking an instance out of its
load balancer, then sends `SIGTERM`, then `SIGKILL` after `grace_period_seconds`: 120 by
default in the app spec reference, the API reference and the provider, 30 in the
platform's FAQ. Either is longer than air's 10 s drain (air-tq7.3 D1), so the module
gains no variable for it.

## D7. A `SIGTERM` before air has started is a container that served nothing

App Platform's FAQ gives the deployment flow: a new instance gets traffic once its
health check passes, and only then does the old instance get `SIGTERM`. air calls
`signal.NotifyContext` first thing in `main`, before it listens, so `/health` can't
pass until air handles `SIGTERM`. No page says App Platform never signals an instance
that hasn't passed; one signalled in the instant before `signal.NotifyContext` exits
with 143 without having answered anything, which fails safe.

## D8. App Platform's idle timeout to the container is unknown

The notes ask that it be under air's 2 min `IdleTimeout`. App Platform's limits page
gives no idle, keep-alive or request timeout for its proxy, the app spec has no setting
for one, and the load balancer docs that give 60 s are for DigitalOcean's regional load
balancers, not App Platform. So nothing here can check or set it. Filed as a bead for
after the first deploy.

## D9. Mock-provider tests stand in for a local plan

As on air-ecn.3 (O1 there): `terraform test` with mock providers, no backend and only
`PATH` and `HOME` in the environment. The air-ecn.9 harness gains a health-check module
test and an air-api root test, and its whole-root comparison now covers `air_ui` too.

## O1. air's standards bind what its agents write in the infrastructure repository

Ruled by the orchestrator, not the owner, on review round 1: air's documentation and
clean-code standards bind what air's agents write in `brandoncorrea/infrastructure` as
they bind what they write in air, so round 1's F1 stands. #34's build job ran, so App
Platform already reads `brandoncorrea/air`, and the pull request's "before merging"
list drops that step. Whether App Platform fills in health-check defaults that every
later plan would show as a change (D1) is checked after the apply, under air-ecn.6.

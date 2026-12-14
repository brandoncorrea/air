# air-ecn.7 — Show air-api's health and version in the UI

## D1. The address is `VITE_AIR_API`, committed per mode, with no default in code

`ui/.env.production` holds `https://air-api.bwawan.com` and `ui/.env.development` holds
`/api`, so a build in any other mode calls nothing. `ui/.gitignore` takes both back from
the root's `.env.*` rule: they hold no secret. A constant in code or a `define` was the
other choice, but this is Vite's own way and the deploy can still override it.

## D2. Up takes both calls answering as air does; anything else is unreachable

A 2xx from each, `"status":"up"` and a commit. One status for the two, so a failed
`/version` doesn't leave half a healthy line. `unknown` is shown as air says it.

## D3. The UI asks again 30 s after each check, and gives each call 5 s

A single check on load would read "up" for as long as the tab stays open. So an air-api
that starts to hang can read "up" for 35 s more. Calls skip the browser's cache.

## D4. jsdom, to run the status in a test

A dev dependency: the checks run in effects, which static rendering never runs.
`test.css` is on so a test can tell the colours apart.

## D5. A plain status line, with no design bake-off

Like the warning (air-ecn.1 O1), it is R15's and part of no feature.

# air-ecn.1 — Make ui/ deployable as a public sample

## D1. The warning and the noindex live in index.html

It is the shell every screen renders inside, so no screen can leave them out, and both
are in the built file without JavaScript. A React layout was the other choice: it needs
the app to run before either shows, and a DOM to test it built. A screen renders in
`#root`, below the warning, and must not cover it, as a full-window fixed map would.

## D2. The tests read a fresh build

One build in the test covers the source, so there is no second test of `index.html`.
Every `.html` file in the output is checked, so a page added later is too.

## D3. No robots.txt

A crawler that may not fetch a page never reads its noindex.

## O1. The warning's rule goes in the UI standard

Ruled by the orchestrator, not the owner, on review F2: `docs/standards/ui.md` says
that a screen renders below the warning and never covers it, where the next screen's
author reads. The warning's look needs no design bake-off: it is R15's notice and part
of no feature.

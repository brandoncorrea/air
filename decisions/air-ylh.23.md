# air-ylh.23 — Install only the Playwright browsers ui/'s tests run in

## D1. CI derives the browsers from the config, through `ui/browsers.ts`

`ui/browsers.ts` prints the browsers `playwright.config.ts`'s projects run in, picked as
Playwright picks them, so a project added for another browser is installed with no edit to
`check.yml`. A test runs it against the real config, so it fails if the printed list and the
config disagree.

## D2. `--only-shell`

The tests run headless, so Chromium's headless shell is enough (air-ylh.2, D2) and the full
Chromium is skipped. A project that runs headed needs `--only-shell` dropped.

# air-ylh.1 — Scaffold the UI sub-project in ui/

## D1. TypeScript 7, linted by type-aware oxlint

typescript-eslint supports TypeScript below 6.1 only. Oxlint's type-aware rules run on
TypeScript 7, and Vite's React template already uses oxlint. Weighed: TypeScript 6 with
ESLint, and both TypeScripts side by side.

## D2. No release published the day it was installed

vite 8.4.2, oxlint 1.97.0 and @types/react 19.3.3, one release behind, so a bad publish
has time to be noticed.

## D3. The UI calls /api/<air path>, and the dev proxy strips /api

It works whatever paths the API contract (air-ja0.1) picks. The setting is the `AIR_URL`
environment variable, not read from `.env` files, which the bead doesn't ask for. It
defaults to `http://localhost:8080`.

## D4. ui/ has its own .gitignore

Deleting `ui/` takes it along, so nothing outside refers to the UI's files.

## D5. fsevents' install script is denied

The package ships its binary already built.

## D6. Node.js 26 or later, enforced

It is the only version the checks have run on.

## D7. Any failed request shows as unknown

`docs/standards/ui.md` adds this to the bead's stale, never-loaded and out-of-coverage
answers: an empty map after any error would read as clear.

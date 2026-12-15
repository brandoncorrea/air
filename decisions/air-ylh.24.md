# air-ylh.24 — ui's unit tests print act(...) warnings

## D1. A guard fails any test that logs console.error

React reports an update outside `act` only through `console.error`, which the agent
reporter hides and no test sees. `ui/src/failOnConsoleError.ts`, a Vitest setup file,
makes `console.error` throw, so the warning can't return unseen. It touches `ui/vite.config.ts`
(a gate) only to list that file. Weighed: fixing the order alone, which leaves the
next warning invisible.

## D2. The guard and its test are typed by tsconfig.node.json

`failOnConsoleError.ts` imports `node:util`, and `tsconfig.app.json` types only the browser.
A `/// <reference types="node" />` would have typed all of `src` with Node (review round 2, F2),
so `tsconfig.app.json` excludes the guard and its test and `tsconfig.node.json` includes them.

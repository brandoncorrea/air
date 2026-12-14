# air-tq7.13 — List ui/'s gates in the protected-paths check

Judgment calls by impl-air-tq7.13, 2026-12-14.

## D1. A gate decides what a check runs or how strictly it judges, not what it judges

`make -C ui check` reads every file in `ui/`, so the check lists those that decide what it
runs and how strictly: the makefiles, `package.json`, the lock, `.npmrc`, the `tsconfig`s,
the vite and vitest configs, and oxlint's configs and ignore files. It leaves the code,
the tests, `index.html` and the `.env` files, which are what the checks judge, as it
leaves `.go` files at the root. The lock is listed because it pins the linter, the type
checker and the test runner that `npm ci` installs. `go.mod` pins gremlins and
govulncheck the same way and isn't listed; that is filed as air-tq7.23 rather than
changed here. Each gate is listed by how its path begins, as air-tq7.5 D5 has it, so
`ui/vite.config.test.ts`, the config's own test, is listed too: a glance.

## D2. Some of the files make -C ui check reads lie in folders other than ui/

Tried in a copy of `ui/` in a Git repository: oxlint skips a file that a `.gitignore` in
a folder of `ui/`, or in the folder above `ui/`, lists. It lints a folder by the nearest
`.oxlintrc.json`, and read none above `ui/`. Its type-aware lint types each file by the
nearest `tsconfig.json` or `jsconfig.json`, which `tsc -b` reads only if
`ui/tsconfig.json` references it: either one in `ui/src/`, leaving out the standard
library, turned `no-floating-promises` off, and both checks passed (round 1, F1). npm,
run in `ui/`, takes a folder above whose `package.json` makes `ui/` a workspace for its
project, with that folder's lock and `.npmrc` (npm's `loadLocalPrefix`): `npm prefix`
named the folder above, and npm warned it was ignoring `ui/.npmrc`. So the check lists
`package.json`, `package-lock.json`, `npm-shrinkwrap.json` and `.npmrc` at the root, and
a `.gitignore`, `.oxlintrc*`, `oxlint.config*`, `tsconfig*` or `jsconfig*` in any folder,
`ui/tsconfig.json` and the configs it references included. Matching those names anywhere
lists a few files that aren't gates, like a `.gitignore` beside Go code, and is simpler
than naming each folder above every file in `ui/`.

## D3. A .gitattributes is matched by its name, in any folder and letter case

The bead lists a `.gitattributes` anywhere. Git reads one in every folder, and the check
folds the name as it folds every path (air-tq7.5 D1). Tried on this Mac: a commit holding
`.GitAttributes` with `*.txt eol=crlf` checks out `a.txt` with LF in a new worktree, since
Git looks the name up in the index exactly, but `git check-attr` and the next checkout of
`a.txt` honour it, through the filesystem.

## D4. The UI's image files are listed by the names air-ecn.8 gives them

air-ecn.8 hasn't landed, so the check names `ui/Dockerfile`, `ui/.dockerignore` and
`ui/nginx.conf` before `master` holds them. The orchestrator confirmed `ui/nginx.conf` is
the name. `ui/Dockerfile` is a beginning, like the root's, so `ui/Dockerfile.dockerignore`,
which BuildKit reads before `ui/.dockerignore`, is listed too. A file the image's
nginx config includes by another name is caught by the change to `ui/nginx.conf` or
`ui/Dockerfile` that brings it in.

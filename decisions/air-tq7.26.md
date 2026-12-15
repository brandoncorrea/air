# air-tq7.26 — The merge check runs the UI's check when a root file it reads changes

## D1. The root files are the protected-paths check's, at the root alone

`ui` is also set by a change to a root `package.json`, `package-lock.json`,
`npm-shrinkwrap.json`, `.npmrc`, `.gitignore`, `.gitattributes`, `.oxlintrc*`,
`oxlint.config*`, `tsconfig*` or `jsconfig*`: the files air-tq7.13 D2 and D3 found
`make -C ui check` reads from outside `ui/`. Only the root lies above `ui/`, so the same
names in another folder, which the protected-paths check also lists, leave the UI's check
out (R4). Case isn't folded: `git diff`'s pathspecs match as written, and a differently
cased name on Linux, where the runner is, is another file. Those are the root files
only; a change to `ui/`'s own gates already set `ui`.

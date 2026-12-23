# air-4qj — A hung git fails make -C ui mutate instead of hanging it

## D1. The test waits out the real 15 s

`mutate.ts` takes no limit from outside, so its test of a hung git takes `gitLimit`, the
slowest in the file. Weighed: an environment variable to lower it, which is a setting only the
test would use, and could turn the limit off; and a `git` that takes its limit as a parameter, in
a module of its own, whose test wouldn't show what `mutate.ts` passes. Running the program does:
with no limit, or one past the tests' minute, vitest's timer fails the test.

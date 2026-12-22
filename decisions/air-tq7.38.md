# air-tq7.38 — The supervisor starts the mayor on Opus at high effort

## D1. The live test runs Haiku at low effort, not with none

Haiku 5.5, which `haiku` names on the Anthropic API, accepts every effort level, so the
live test has the real `claude` parse both flags as a real start passes them. Weighed: an
empty `AIR_MAYOR_EFFORT`, which would suit an older Haiku too but leave `--effort` run
only against the stand-in.

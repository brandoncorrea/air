# air-0u0 — Supervisor's install test fails in a checkout reached through a symlink

## D1. The installed agent holds the scripts' resolved path

`install.sh` writes the path of `supervise.sh` with every symlink resolved, however it
was run. Before, it kept the path as given when the shell knew it that way, from `$PWD`
or an absolute path to the script, and resolved it otherwise. launchd runs the agent
after login, when a link that stays put resolves the same either way; one removed or
pointed elsewhere since would leave the agent running nothing, or another checkout's
scripts. The default `AIR_CHECKOUT`, which git gives, is already resolved, so the agent's
scripts and checkout now agree. Weighed: keeping the path as given, which would follow a
link meant to move with the checkout, but only for the scripts, not the default
checkout. An `AIR_CHECKOUT` that is set is still kept as given.

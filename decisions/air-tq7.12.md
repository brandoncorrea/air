# air-tq7.12 — Factory sessions run with the retry watchdog

Judgment calls by impl-air-tq7.12, 2026-12-14.

## D1. The variable is in the checkout's shared settings, not in a flag

`.claude/settings.json` sets it, so every session in the checkout and its worktrees has
it, however it was started or resumed. Weighed: a `--settings` flag on the dispatch
command and in the supervisor, which every start must remember, and which a resume takes
no more than any other flag (`docs/orchestration.md`, Waking an Agent).

So the owner's own sessions here have it too: they wait out a limit rather than end the
turn. Weighed against it: the flag's cost above, for sessions the owner is at and can
interrupt. A user's `.claude/settings.local.json` outranks the shared file.

## D2. A session waits as long as the reset takes

None of the watchdog's caps (`CLAUDE_CODE_RETRY_WATCHDOG_MAX_WAIT_MS`,
`…_MAX_USAGE_LIMIT_WAIT_MS`) is set: a weekly limit can be days away, and failing the
turn sooner is what the bead is to stop. Spend limits and exhausted usage credits still
end a turn. The watchdog also retries other transient errors 300 times rather than 10.

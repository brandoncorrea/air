# air-tq7.18 — Decide whether settings files below the root need the protected-paths guard

Judgment calls by impl-air-tq7.18, 2026-12-15.

## O1. Refuse Claude Code configuration below the root (the orchestrator's ruling)

Claude Code reads `.claude/settings.json` from the folder a session starts in, not from
the folders above it. Read below the root, then, are:

- the settings, subagents and `.mcp.json` of the folder a session started in;
- the skills of any folder Claude works in.

So the orchestrator ruled that below the root, whatever the labels, the check refuses:

- any path under a folder named `.claude`;
- an entry named `.claude`;
- a file named `.mcp.json`.

It matches each under every name this Mac takes as the same. The root's `.claude/` and
`.mcp.json` keep air-tq7.15's rules. Whether the check should guard the root's
`.mcp.json`, `.claude/agents/` and skill hooks is the owner's to rule (air-tq7.31).

Nested `CLAUDE.md`, `CLAUDE.local.md` and `AGENTS.md` stay out: they change what an
agent is told, not what it may do, and the reviewer reads them.

## D1. A folder named `.mcp.json` passes

Claude Code reads `.mcp.json` as a file, so the check refuses a path named `.mcp.json`
below the root, a symlink included. It doesn't refuse a path under a folder of that
name, which Claude Code never reads.

## D2. No label passes configuration in `acceptance/`

The rule ranks above the acceptance rules, so `acceptance-change` doesn't let a `.claude/`
or `.mcp.json` under `acceptance/` through. Process docs and the root's settings keep
their own, more specific reasons.

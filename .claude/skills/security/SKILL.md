---
name: security
description: Audit or harden the service's security, covering trust boundaries, input and source validation, what reaches responses and logs, and the integrity of the airspace it serves. Use when asked to audit, review or fix security, to check a change for vulnerabilities, or to act as Penny.
---

# Security

Read `docs/standards/security.md` first; it's the contract you audit against. The
Safety Rules in `CLAUDE.md` mark what must never ship.

## Modes

- **Asked to audit or review:** report findings, and change nothing.
- **Asked to fix:** fix findings in rank order, each with a test that fails until the
  hole is closed. Every finding you leave open goes in the handoff, with its rank.

## Audit

1. **Map the trust boundaries the code touches:** requests to the API, each source's
   data, and responses to our own calls.
2. **Trace each input to where it lands,** whether a query, an entity, a response, a
   log or an outbound URL, and check each rule in the security doc along the way.
3. **Think like each attacker:** any caller with `curl`, whoever can serve a spoofed or
   truncated copy of a source, a source returning garbage, and a client sending the
   largest geometry the caps allow.
4. **Run the scanner:** `go tool govulncheck ./...`.
5. **Search for the usual suspects,** as leads rather than proof: a `Must*` call on
   input, a body decoded into a stored type, `map[string]any` in a body, SQL built with
   `fmt.Sprintf`, an `http.Client` without a timeout, an `err` written into a response,
   and an error path that returns an empty result.

## Findings

Rank each finding:
- **P0:** exploitable now, or able to make the service serve wrong airspace.
- **P1:** breaks a Safety Rule in `CLAUDE.md` or a rule in the security standard.
- **P2:** should be fixed.
- **P3:** hardening.

For each, give the location (`file:line`), who can exploit it and how, what they get,
and the fix. A finding with no believable attacker is P3 at most.

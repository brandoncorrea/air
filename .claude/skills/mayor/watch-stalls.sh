#!/bin/sh
# Watches working agents for one that has stopped (docs/orchestration.md).
#
#   sh .claude/skills/mayor/watch-stalls.sh <sessionId>[:<checkout>] ...
#
# List only agents that should be working, not ones waiting for a review. Prints one
# line and exits 3 when an agent:
# - has no live process in `claude agents --json`: it stopped, idle, or was killed;
# - ends its transcript in a tool call with no result for IDLE seconds: a foreground
#   call can't run past ten minutes, so it is hung or never started;
# - hasn't written its transcript for QUIET seconds, whatever its last record. One
#   given with :<checkout> is skipped for this while a mutation run is alive there.
# Ends quietly after LIFE seconds, inside the Bash tool's two-hour background cap.
IDLE=900
QUIET=7200
LIFE=7000
start=$(date +%s)

transcript_of() {
  ls "$HOME"/.claude/projects/*/"$1".jsonl 2>/dev/null | head -n 1
}

is_alive() {
  printf '%s' "$agents" | jq -e --arg s "$1" 'any(.[]; .sessionId == $s and .pid != null)' >/dev/null
}

# Reads the last message, past other records and a line still being written.
ends_in_unanswered_tool_call() {
  tail -n 50 "$1" | jq -R 'fromjson? | select(.type == "user" or .type == "assistant")' \
    | jq -s -e '
      last | .type == "assistant"
      and ((.message.content // []) | any(type == "object" and .type == "tool_use"))
    ' >/dev/null 2>&1
}

has_live_mutation_run() {
  # mutationlock: a run still waiting for the lock is alive too (air-tq7.8).
  for pid in $(pgrep -f "gremlins unleash|mutationlock"); do
    cwd=$(lsof -a -p "$pid" -d cwd -Fn 2>/dev/null | sed -n 's/^n//p')
    [ "$cwd" = "$1" ] && return 0
  done
  return 1
}

while :; do
  now=$(date +%s)
  agents=$(claude agents --json 2>/dev/null) || agents='[]'
  for spec in "$@"; do
    session=${spec%%:*}
    checkout=
    [ "$session" != "$spec" ] && checkout=${spec#*:}
    if ! is_alive "$session"; then
      echo "GONE $session: no live process in claude agents"
      exit 3
    fi
    transcript=$(transcript_of "$session")
    [ -n "$transcript" ] || continue
    written=$(stat -f %m "$transcript") || continue
    age=$((now - written))
    [ "$age" -gt "$IDLE" ] || continue
    if ends_in_unanswered_tool_call "$transcript"; then
      echo "STALLED $session: its last tool call has had no result for ${age}s"
      exit 3
    fi
    if [ "$age" -gt "$QUIET" ]; then
      [ -n "$checkout" ] && has_live_mutation_run "$checkout" && continue
      echo "QUIET $session: its transcript has not been written for ${age}s"
      exit 3
    fi
  done
  if [ $((now - start)) -gt "$LIFE" ]; then
    echo "watch ended after ${LIFE}s with no stall"
    exit 0
  fi
  sleep 60
done

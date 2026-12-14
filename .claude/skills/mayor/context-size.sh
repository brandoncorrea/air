#!/bin/sh
# Prints each session's context size at its last model call, in thousands of tokens,
# so the mayor can replace an agent past about 250k (docs/orchestration.md).
#
#   sh .claude/skills/mayor/context-size.sh <sessionId> ...
#
# A call's context is its uncached input plus what it read from and wrote to the cache.
for session in "$@"; do
  transcript=$(ls "$HOME"/.claude/projects/*/"$session".jsonl 2>/dev/null | head -n 1)
  if [ -z "$transcript" ]; then
    echo "$session: no transcript"
    continue
  fi
  tail -n 400 "$transcript" |
    jq -r 'select(.type == "assistant" and .message.usage != null)
      | .message.usage
      | (.input_tokens + (.cache_read_input_tokens // 0) + (.cache_creation_input_tokens // 0))' 2>/dev/null |
    tail -n 1 |
    awk -v session="$session" '{ printf "%s: %dk\n", session, $1 / 1000 } END { if (NR == 0) print session ": no model call found" }'
done

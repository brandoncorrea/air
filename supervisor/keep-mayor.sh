#!/bin/sh
# Keeps one mayor running as a background session. supervise.sh runs it every few
# minutes; it spends no model tokens itself.
set -eu
# The mayor this supervisor started: its session id, and when, in seconds since the epoch.
record=$AIR_SUPERVISOR_DIR/mayor

log() {
  echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*"
}

is_online() {
  curl -s -o /dev/null --max-time 10 https://api.anthropic.com
}

list_sessions() {
  if ! claude agents --json; then
    log "could not list the sessions" >&2
    exit 1
  fi
}

# A session can be listed with no process, as one resumed from an unknown id is.
mayor_is_running() {
  printf '%s\n' "$sessions" | jq -e --arg name "$AIR_MAYOR_NAME" \
    'any(.[]; .name == $name and .pid != null)' >/dev/null
}

session_is_running() {
  printf '%s\n' "$sessions" | jq -e --arg session "$session" \
    'any(.[]; .sessionId == $session and .pid != null)' >/dev/null
}

has_run_a_day() {
  [ $(($(date +%s) - started)) -ge "$AIR_MAYOR_MAX_AGE_SECONDS" ]
}

start_mayor() {
  if ! output=$(cd "$AIR_CHECKOUT" && claude --bg -n "$AIR_MAYOR_NAME" \
    --permission-mode bypassPermissions ${AIR_MAYOR_MODEL:+--model "$AIR_MAYOR_MODEL"} \
    "$AIR_MAYOR_PROMPT"); then
    log "could not start mayor $AIR_MAYOR_NAME"
    exit 1
  fi
  id=$(printf '%s\n' "$output" | awk '/^backgrounded/ { print $3; exit }')
  session=$(list_sessions | jq -r --arg id "$id" '.[] | select(.id == $id) | .sessionId')
  if [ -z "$session" ]; then
    log "could not find the session of mayor $AIR_MAYOR_NAME (id $id)"
    exit 1
  fi
  echo "$session $(date +%s)" >"$record"
  log "started mayor $AIR_MAYOR_NAME (session $session): $1"
}

# Whether the mayor may have missed something while it was stopped: a bead in flight,
# or mail since its last turn. Says it must when it can't tell: a turn wasted beats a
# handover missed.
mayor_must_catch_up() {
  in_flight=$(cd "$AIR_CHECKOUT" && bd list --status in_progress,in_review --json) &&
    printf '%s\n' "$in_flight" | jq -e 'length == 0' >/dev/null || return 0
  transcript=$(find "$HOME/.claude/projects" -maxdepth 2 -name "$session.jsonl")
  [ -n "$transcript" ] || return 0
  mailboxes=$(git -C "$AIR_CHECKOUT" rev-parse --path-format=absolute --git-common-dir)/mail &&
    new_mail=$(find "$mailboxes" -type f -newer "$transcript") || return 0
  [ -n "$new_mail" ]
}

# Any flag but the prompt would start a copy under a new id.
resume_mayor() {
  if mayor_must_catch_up; then
    prompt=$AIR_MAYOR_CATCH_UP_PROMPT how="to catch up"
  else
    prompt= how="with no prompt"
  fi
  if (cd "$AIR_CHECKOUT" && claude --resume "$session" --bg ${prompt:+"$prompt"}) >/dev/null; then
    # Not in the if's condition, where a failed listing would read as a stopped mayor.
    sessions=$(list_sessions)
    if session_is_running; then
      log "resumed mayor $AIR_MAYOR_NAME (session $session) $how: it had stopped"
      return
    fi
  fi
  log "could not resume mayor $AIR_MAYOR_NAME (session $session)"
  start_mayor "its last one could not be resumed"
}

# Waits for the mayor to end its turn, so it isn't stopped partway through one.
replace_mayor_once_it_has_run_a_day() {
  if ! has_run_a_day; then
    return
  fi
  id=$(printf '%s\n' "$sessions" | jq -r --arg session "$session" \
    '.[] | select(.sessionId == $session and .status == "idle") | .id')
  if [ -z "$id" ]; then
    return
  fi
  claude stop "$id" >/dev/null
  log "stopped mayor $AIR_MAYOR_NAME (session $session): it had run a day"
  start_mayor "its last one had run a day"
}

is_online || exit 0
sessions=$(list_sessions)
session= started=
if [ -f "$record" ]; then
  read -r session started <"$record"
fi
if mayor_is_running; then
  replace_mayor_once_it_has_run_a_day
elif [ -z "$session" ]; then
  start_mayor "none was running"
elif has_run_a_day; then
  start_mayor "its last one had run a day"
else
  resume_mayor
fi

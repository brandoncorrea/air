#!/bin/sh
# Holds the Mac awake on AC power, keeps Remote Control running in the checkout, and
# checks the mayor every two minutes. The launchd agent install.sh installs runs it.
here=$(dirname "$0")
interval=120
settle=60

log() {
  echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*"
}

# A signal interrupts wait, but not a command in the foreground.
pause() {
  sleep "$1" &
  wait $!
}

# Whether the log holds, past the byte given, Remote Control's refusal to serve a folder a
# terminal one serves.
refused_since() {
  tail -c "+$(($1 + 1))" "$AIR_SUPERVISOR_DIR/remote-control.log" |
    grep -q "already served by a terminal"
}

# Restarts Remote Control a pause after it exits, so one that fails at once doesn't spin.
# While a terminal one serves the checkout it refuses each time, so a start that ends so
# is logged once, and the supervisor tries again until it takes over.
keep_remote_control() {
  remote_control=
  trap '[ -z "$remote_control" ] || kill "$remote_control"; exit' TERM
  why="the supervisor started"
  while :; do
    : >>"$AIR_SUPERVISOR_DIR/remote-control.log"
    logged=$(wc -c <"$AIR_SUPERVISOR_DIR/remote-control.log")
    # Split into words: the setting is a command and its arguments, none quoted.
    (cd "$AIR_CHECKOUT" && exec $AIR_REMOTE_CONTROL) \
      >>"$AIR_SUPERVISOR_DIR/remote-control.log" 2>&1 &
    remote_control=$!
    if [ -n "$refused" ]; then
      # Gives it time to refuse again, or to fail, before the start is logged.
      pause "$settle"
      refused_since "$logged" || ! kill -0 "$remote_control" 2>/dev/null ||
        log "started remote control (pid $remote_control): $why"
    else
      log "started remote control (pid $remote_control): $why"
    fi
    wait "$remote_control"
    status=$?
    if refused_since "$logged"; then
      [ -n "$refused" ] || log "a terminal remote control serves the checkout; trying again every ${interval}s"
      refused=1
      why="no terminal remote control serves the folder now"
    else
      refused=
      why="it exited with status $status"
    fi
    # Its pid may be reused once it has exited.
    remote_control=
    pause "$interval"
  done
}

# Holds the Mac awake while on AC power, until this script exits.
caffeinate -s -w $$ &
keep_remote_control &
remote_control_keeper=$!
trap 'kill $remote_control_keeper; exit' TERM

while :; do
  sh "$here/keep-mayor.sh"
  pause "$interval"
done

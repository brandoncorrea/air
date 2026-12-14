#!/bin/sh
# Holds the Mac awake on AC power, keeps Remote Control running in the checkout, and
# checks the mayor every two minutes. The launchd agent install.sh installs runs it.
here=$(dirname "$0")
interval=120

log() {
  echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*"
}

# A signal interrupts wait, but not a command in the foreground.
pause() {
  sleep "$interval" &
  wait $!
}

# Restarts Remote Control a pause after it exits, so one that fails at once doesn't spin.
keep_remote_control() {
  remote_control=
  trap '[ -z "$remote_control" ] || kill "$remote_control"; exit' TERM
  why="the supervisor started"
  while :; do
    # Split into words: the setting is a command and its arguments, none quoted.
    (cd "$AIR_CHECKOUT" && exec $AIR_REMOTE_CONTROL) \
      >>"$AIR_SUPERVISOR_DIR/remote-control.log" 2>&1 &
    remote_control=$!
    log "started remote control (pid $remote_control): $why"
    wait "$remote_control"
    why="it exited with status $?"
    # Its pid may be reused once it has exited.
    remote_control=
    pause
  done
}

# Holds the Mac awake while on AC power, until this script exits.
caffeinate -s -w $$ &
keep_remote_control &
remote_control_keeper=$!
trap 'kill $remote_control_keeper; exit' TERM

while :; do
  sh "$here/keep-mayor.sh"
  pause
done

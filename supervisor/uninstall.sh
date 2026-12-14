#!/bin/sh
# Removes the launchd agent install.sh installed, under the same AIR_SUPERVISOR_LABEL,
# and stops the mayor its supervisor started. Keeps the logs.
set -eu
label=${AIR_SUPERVISOR_LABEL:-air.supervisor}
service=gui/$(id -u)/$label
record=$HOME/Library/Logs/$label/mayor

if launchctl print "$service" >/dev/null 2>&1; then
  launchctl bootout "$service"
  # bootout returns before the supervisor exits, and until then it may start and record
  # a mayor.
  polls=0
  while launchctl print "$service" >/dev/null 2>&1; do
    if [ "$polls" -eq 15 ]; then
      echo "$label had not stopped 30 s after bootout; uninstall again once it has" >&2
      exit 1
    fi
    sleep 2
    polls=$((polls + 1))
  done
fi
if [ -f "$record" ]; then
  read -r session _ <"$record"
  if ! sessions=$(claude agents --json); then
    echo "could not stop the mayor (session $session)" >&2
    exit 1
  fi
  id=$(printf '%s\n' "$sessions" | jq -r --arg session "$session" \
    '.[] | select(.sessionId == $session) | .id')
  if [ -n "$id" ]; then
    claude stop "$id"
  fi
fi
rm -f "$HOME/Library/LaunchAgents/$label.plist"
echo "uninstalled $label"

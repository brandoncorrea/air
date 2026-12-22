#!/bin/sh
# Installs the supervisor as a launchd agent that runs from login. Each setting comes
# from the environment, or takes the default below.
set -eu
# Resolved, as git gives AIR_CHECKOUT, so the agent doesn't depend on a link used to install.
here=$(cd "$(dirname "$0")" && pwd -P)
: "${AIR_SUPERVISOR_LABEL:=air.supervisor}"
: "${AIR_CHECKOUT:=$(dirname "$(git -C "$here" rev-parse --path-format=absolute --git-common-dir)")}"
: "${AIR_MAYOR_NAME:=air-mayor}"
: "${AIR_MAYOR_PROMPT:=/mayor}"
# An apostrophe in a ${...:=} default would read as a quote.
catch_up="The supervisor resumed you after you stopped while idle. Read what changed \
while you were stopped: the beads in flight, each one's phase, and the mailbox files \
newer than your last turn. Act on what is new, restart the stall watcher if agents are \
working, then end your turn."
: "${AIR_MAYOR_CATCH_UP_PROMPT:=$catch_up}"
# Set but empty, either of these leaves its flag out, so Claude Code's settings decide, then
# its default.
: "${AIR_MAYOR_MODEL=opus}"
: "${AIR_MAYOR_EFFORT=high}"
: "${AIR_MAYOR_MAX_AGE_SECONDS:=86400}"
: "${AIR_REMOTE_CONTROL:=claude remote-control --permission-mode bypassPermissions}"
label=$AIR_SUPERVISOR_LABEL
logs=$HOME/Library/Logs/$label
plist=$HOME/Library/LaunchAgents/$label.plist

escape() {
  printf '%s' "$1" | sed 's/&/\&amp;/g; s/</\&lt;/g; s/>/\&gt;/g'
}

setting() {
  printf '    <key>%s</key><string>%s</string>\n' "$1" "$(escape "$2")"
}

mkdir -p "$logs" "$(dirname "$plist")"
cat >"$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>$(escape "$label")</string>
  <key>ProgramArguments</key>
  <array><string>/bin/sh</string><string>$(escape "$here/supervise.sh")</string></array>
  <key>EnvironmentVariables</key>
  <dict>
$(setting PATH "$PATH")
$(setting AIR_CHECKOUT "$AIR_CHECKOUT")
$(setting AIR_SUPERVISOR_DIR "$logs")
$(setting AIR_MAYOR_NAME "$AIR_MAYOR_NAME")
$(setting AIR_MAYOR_PROMPT "$AIR_MAYOR_PROMPT")
$(setting AIR_MAYOR_CATCH_UP_PROMPT "$AIR_MAYOR_CATCH_UP_PROMPT")
$(setting AIR_MAYOR_MODEL "$AIR_MAYOR_MODEL")
$(setting AIR_MAYOR_EFFORT "$AIR_MAYOR_EFFORT")
$(setting AIR_MAYOR_MAX_AGE_SECONDS "$AIR_MAYOR_MAX_AGE_SECONDS")
$(setting AIR_REMOTE_CONTROL "$AIR_REMOTE_CONTROL")
  </dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardOutPath</key><string>$(escape "$logs/supervisor.log")</string>
  <key>StandardErrorPath</key><string>$(escape "$logs/supervisor.log")</string>
</dict>
</plist>
EOF
domain=gui/$(id -u)
service=$domain/$label
if launchctl print "$service" >/dev/null 2>&1; then
  launchctl bootout "$service"
  # bootout returns before the supervisor exits, and bootstrap fails until it has.
  polls=0
  while launchctl print "$service" >/dev/null 2>&1; do
    if [ "$polls" -eq 15 ]; then
      echo "$label had not stopped 30 s after bootout; install again once it has" >&2
      exit 1
    fi
    sleep 2
    polls=$((polls + 1))
  done
fi
launchctl bootstrap "$domain" "$plist"
echo "installed $label; its logs are in $logs"

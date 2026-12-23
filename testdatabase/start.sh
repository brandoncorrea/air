#!/bin/sh
# Starts the throwaway PostGIS server the tests use, unless it is running. It is apart from
# any other on this machine, and needs no password: it listens only on a Unix socket, in a
# folder only its user can open.
set -eu
directory=${AIR_TEST_DATABASE:-/var/tmp/air-test-database-$(id -u)}
data=$directory/data
log=$directory/log

# On a Mac, Postgres doesn't start without a locale.
export LC_ALL=C

fail() {
	echo "testdatabase/start.sh: $1" >&2
	exit 1
}

end_of_log() {
	echo "Its log ends:"
	tail -n 5 "$log"
}

# Prints the folder of the first Postgres that has PostGIS.
find_postgres() {
	for config in ${PG_CONFIG:-pg_config /usr/lib/postgresql/*/bin/pg_config \
		/opt/homebrew/opt/postgresql@*/bin/pg_config /usr/local/opt/postgresql@*/bin/pg_config}; do
		if share=$("$config" --sharedir 2>/dev/null) && [ -e "$share/extension/postgis.control" ]; then
			"$config" --bindir
			return
		fi
	done
	return 1
}

# A GitHub Actions runner and a cloud session's container are thrown away after one job, so
# installing on them surprises nobody.
is_thrown_away() {
	[ "${CI:-}" = true ] || [ "${CLAUDE_CODE_REMOTE:-}" = true ]
}

install_postgis() {
	out=$({ sudo apt-get update -qq &&
		sudo apt-get install -y -qq --no-install-recommends postgresql-postgis; } 2>&1) ||
		fail "can't install PostGIS: $out"
}

# Postgres refuses to run as root.
as_server_user() {
	if [ "$(id -u)" = 0 ]; then runuser -u postgres -- "$@"; else "$@"; fi
}

# Two runs can create the data at once: the first to link its own as $data wins.
create_data() {
	new=$(as_server_user mktemp -d "$directory/data.XXXXXX")
	as_server_user "$bin/initdb" -D "$new" -U postgres -A trust -E UTF8 >>"$log" 2>&1 ||
		fail "initdb failed. $(end_of_log)"
	as_server_user ln -sn "$new" "$data" 2>/dev/null || rm -rf "$new"
}

if ! find_postgres >/dev/null && is_thrown_away; then install_postgis; fi
bin=$(find_postgres) || fail "found no Postgres with PostGIS. Install both \
(brew install postgresql@18 postgis, or apt install postgresql-postgis), \
or set PG_CONFIG to the pg_config of one that has it."

mkdir -p "$directory"
chmod 700 "$directory"
touch "$log"
if [ "$(id -u)" = 0 ]; then chown postgres "$directory" "$log"; fi

[ -e "$data" ] || create_data

# It fails if the server is running, or another run is starting it.
as_server_user "$bin/pg_ctl" start -D "$data" -l "$log" \
	-o "-k $directory -p 5432 -c listen_addresses=" >>"$log" 2>&1 || true

seconds=30
until as_server_user "$bin/pg_isready" -q -h "$directory" -p 5432; do
	{ [ "$seconds" -gt 0 ] && as_server_user "$bin/pg_ctl" status -D "$data" >/dev/null 2>&1; } ||
		fail "Postgres didn't start. To start again from nothing, delete $directory. $(end_of_log)"
	sleep 1
	seconds=$((seconds - 1))
done

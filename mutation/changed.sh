#!/bin/sh
# Mutation tests what a change since its merge base with the given base touches: the
# lines it changed, and the whole of each package whose tests changed, since a change
# that only weakens a test changes no line --diff would mutate.
set -eu
base=${1:?usage: changed.sh <base>}

# No rename detection for any git run here, gremlins' own included: it would show a file
# moved between packages as only the lines the move edited, hiding a test moved out of a
# package, or code moved into one. This overrides any GIT_CONFIG_COUNT the caller set.
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=diff.renames GIT_CONFIG_VALUE_0=false

# What gremlins --diff reads: the merge base against the working tree, with the files git
# doesn't track yet.
files=$(git diff --name-only --merge-base "$base" &&
	git ls-files --others --exclude-standard)

whole= lines=
for file in $files; do
	case $file in
	*/testdata/*) whole="$whole ${file%%/testdata/*}" ;;
	*_test.go) whole="$whole $(dirname "$file")" ;;
	*.go) lines="$lines $(dirname "$file")" ;;
	esac
done

# Prints once each directory in $1 that still holds Go code, leaving out those in $2.
packages() {
	for dir in $(printf '%s\n' $1 | sort -u); do
		case " $2 " in
		*" $dir "*) ;;
		*) if ls "$dir"/*.go >/dev/null 2>&1; then printf '%s ' "$dir"; fi ;;
		esac
	done
}
whole=$(packages "$whole" "")
lines=$(packages "$lines" "$whole")

# Both runs go ahead, so a failure in one doesn't hide what the other finds.
status=0
unleash() {
	echo "go tool gremlins unleash $*"
	go tool gremlins unleash "$@" || status=$?
}
if [ -n "$lines" ]; then unleash --diff "$base" $lines; fi
if [ -n "$whole" ]; then unleash $whole; fi
exit "$status"

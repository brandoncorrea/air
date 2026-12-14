package protectedpaths

import (
	"regexp"
	"slices"
	"strings"
)

// pendingList is the list of scenarios whose behavior isn't built yet
// (docs/standards/testing.md, Acceptance Tests).
const pendingList = "acceptance/pending"

// scenarioIDLine is a line holding one scenario's id, <AREA>-<number>, and nothing else.
var scenarioIDLine = regexp.MustCompile(`^[A-Z]+-[0-9]+\n?$`)

// removesOnlyIDs reports whether the list at the branch's head is the list where it left
// master with only scenario ids taken out, each line otherwise as it was, in order.
func removesOnlyIDs(pending Versions) bool {
	if !pending.Before.IsRegularFile || !pending.After.IsRegularFile {
		return false
	}
	kept := slices.Collect(strings.Lines(pending.After.Text))
	for line := range strings.Lines(pending.Before.Text) {
		if len(kept) > 0 && line == kept[0] {
			kept = kept[1:]
			continue
		}
		if !scenarioIDLine.MatchString(line) {
			return false
		}
	}
	return len(kept) == 0
}

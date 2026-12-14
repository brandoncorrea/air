// Command protectedpaths refuses a branch that changes a path only the owner or the
// orchestrator may change. The merging agent runs master's copy, before the branch is in
// its checkout (docs/briefs/merger.md).
package main

import (
	"context"
	"os"

	"bwawan.com/air/internal/protectedpaths"
)

func main() {
	os.Exit(protectedpaths.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

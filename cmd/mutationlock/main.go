// Command mutationlock runs the mutation run its arguments name once no other is running
// on this machine. make mutate and make mutate-all run through it.
package main

import (
	"context"
	"log/slog"
	"os"

	"bwawan.com/air/internal/mutationlock"
)

func main() {
	err := mutationlock.Run(context.Background(), os.Args[1:], os.Stderr)
	slog.Error("cannot run the command", "error", err)
	os.Exit(1)
}

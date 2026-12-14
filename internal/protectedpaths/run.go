package protectedpaths

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// The codes Run exits with.
const (
	exitPassed      = 0
	exitRefused     = 1
	exitCannotCheck = 2
)

// Run checks the branch its flags name, in the repository it runs in, and writes the
// verdict to stdout. It exits 0 when it refuses nothing, 1 when it refuses a path, and 2
// when it can't check or can't write the verdict, saying why on stderr.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	logger := slog.New(slog.NewTextHandler(stderr, nil))
	flags := flag.NewFlagSet("protectedpaths", flag.ContinueOnError)
	flags.SetOutput(stderr)
	base := flags.String("base", "", "the commit the branch is to land on")
	head := flags.String("head", "", "the branch's head commit")
	labels := flags.String("labels", "", "the bead's labels, separated by commas")
	if err := flags.Parse(args); err != nil {
		return exitCannotCheck
	}
	if *base == "" || *head == "" {
		logger.Error("-base and -head are both required")
		return exitCannotCheck
	}

	change, err := Read(ctx, *base, *head)
	if err != nil {
		logger.Error("cannot read the change", "error", err)
		return exitCannotCheck
	}
	verdict := Judge(change, strings.Split(*labels, ","))
	if _, err := fmt.Fprint(stdout, verdict); err != nil {
		logger.Error("cannot write the verdict", "error", err)
		return exitCannotCheck
	}
	if len(verdict.Refusals) > 0 {
		return exitRefused
	}
	return exitPassed
}

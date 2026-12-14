// Command air is the airspace service.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"bwawan.com/air/internal/cors"
	"bwawan.com/air/internal/server"
	"bwawan.com/air/internal/status"
)

func main() {
	ctx, stop := untilStopped()
	code := run(ctx, os.Getenv, os.Stderr)
	stop()
	os.Exit(code)
}

// untilStopped returns a context done once air is told to stop: by SIGTERM, as a
// container platform does, or by an interrupt, like Ctrl-C.
func untilStopped() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// run serves air until ctx is done, and returns the code air exits with. It reads its
// settings with getenv, and logs to stderr.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) int {
	logger := slog.New(slog.NewJSONHandler(stderr, nil))
	if err := serve(ctx, getenv, logger); err != nil {
		logger.Error("air stopped", "error", err)
		return 1
	}
	return 0
}

// serve answers air's routes until ctx is done.
func serve(ctx context.Context, getenv func(string) string, logger *slog.Logger) error {
	origins, err := cors.ParseOrigins(getenv("AIR_ALLOWED_ORIGINS"))
	if err != nil {
		return fmt.Errorf("AIR_ALLOWED_ORIGINS: %w", err)
	}
	mux := http.NewServeMux()
	status.Register(mux, getenv("AIR_COMMIT"))
	return server.Serve(ctx, server.Config{
		Address: getenv("AIR_ADDRESS"),
		Handler: origins.Allow(mux),
		Logger:  logger,
	})
}

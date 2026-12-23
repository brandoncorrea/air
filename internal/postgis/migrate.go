// Package postgis keeps airspaces in a PostGIS database.
package postgis

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

//go:embed migrations/*.sql
var migrations embed.FS

// An instance waits five minutes for another's migrations.
const (
	lockRetrySeconds = 1
	lockRetries      = 300
)

// Migrate runs each migration that the database at connectionString hasn't had.
func Migrate(ctx context.Context, connectionString string) error {
	config, err := pgx.ParseConfig(connectionString)
	if err != nil {
		// pgx's error quotes the string, and doesn't always find the password in it to mask.
		return errors.New("the connection string is malformed")
	}
	database := stdlib.OpenDB(*config)
	defer database.Close()

	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("find the migrations: %w", err)
	}
	locker, err := lock.NewPostgresSessionLocker(
		lock.WithLockTimeout(lockRetrySeconds, lockRetries))
	if err != nil {
		return fmt.Errorf("make the migration lock: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, database, files,
		goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("read the migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate the database: %w", err)
	}
	return nil
}

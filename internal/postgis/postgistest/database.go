// Package postgistest gives each test a database of its own on the test server.
package postgistest

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/postgis"
)

// NewDatabase returns the connection string of a migrated database, dropped when the test
// ends.
func NewDatabase(t testing.TB) string {
	t.Helper()
	name := "test_" + strings.ToLower(rand.Text())
	administer(t.Context(), t, "CREATE DATABASE "+name)
	t.Cleanup(func() {
		administer(context.Background(), t, "DROP DATABASE "+name+" WITH (FORCE)")
	})

	database := connectionString(name)
	require.NoError(t, postgis.Migrate(t.Context(), database))
	return database
}

// Connect opens a connection that closes when the test ends.
func Connect(t testing.TB, database string) *pgx.Conn {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), database)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, connection.Close(context.Background())) })
	return connection
}

func administer(ctx context.Context, t testing.TB, statement string) {
	t.Helper()
	connection, err := pgx.Connect(ctx, connectionString("postgres"))
	require.NoError(t, err, "can't reach the test server: start it with make test-database")
	_, err = connection.Exec(ctx, statement)
	require.NoError(t, err)
	require.NoError(t, connection.Close(ctx))
}

// connectionString names the server, and how to sign in to it, so that PGHOST and the like
// can't send a test to another.
func connectionString(database string) string {
	return fmt.Sprintf("host=%s port=5432 user=postgres password='' sslmode=disable dbname=%s",
		serverDirectory(), database)
}

// serverDirectory is where testdatabase/start.sh puts the server's socket.
func serverDirectory() string {
	if directory := os.Getenv("AIR_TEST_DATABASE"); directory != "" {
		return directory
	}
	return fmt.Sprintf("/var/tmp/air-test-database-%d", os.Getuid())
}

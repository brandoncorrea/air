package postgis_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/postgis"
	"bwawan.com/air/internal/postgis/postgistest"
)

func TestAMalformedConnectionStringIsNeverShown(t *testing.T) {
	t.Parallel()
	// pgx finds the password in most strings it can't parse, and masks it, but not in this one.
	err := postgis.Migrate(t.Context(), "host=localhost password = hunter2 port=port")

	require.EqualError(t, err, "the connection string is malformed")
}

func TestAnUnreachableDatabaseIsNamedWithoutItsPassword(t *testing.T) {
	t.Parallel()
	const connectionString = "postgres://air:hunter2@127.0.0.1:1/air?sslmode=disable"

	err := postgis.Migrate(t.Context(), connectionString)

	require.ErrorContains(t, err, "migrate the database: ")
	require.ErrorContains(t, err, "127.0.0.1:1")
	require.NotContains(t, err.Error(), connectionString)
	require.NotContains(t, err.Error(), "hunter2")
}

func TestInstancesThatStartAtOnceMigrateADatabaseOnce(t *testing.T) {
	t.Parallel()
	database := postgistest.NewDatabase(t)
	// Goose keeps two instances apart on a database it has never seen, but not on this one,
	// which it has, and which is behind.
	_, err := postgistest.Connect(t, database).Exec(t.Context(),
		"DROP TABLE airspaces, snapshots; DELETE FROM goose_db_version WHERE version_id > 0")
	require.NoError(t, err)

	var instances sync.WaitGroup
	for range 2 {
		instances.Go(func() {
			assert.NoError(t, postgis.Migrate(t.Context(), database))
		})
	}
	instances.Wait()
}

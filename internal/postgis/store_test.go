package postgis_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/postgis"
	"bwawan.com/air/internal/postgis/postgistest"
	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

func TestReadAndSwapKeepTheContractOfEveryStore(t *testing.T) {
	t.Parallel()
	database := newPool(t, postgistest.NewDatabase(t))

	snapshottest.TestReadAndSwap(t, 50,
		func(t *testing.T, registrations ...snapshot.Registration) snapshottest.ReadStore {
			t.Helper()
			_, err := database.Exec(t.Context(), "TRUNCATE snapshots, airspaces")
			require.NoError(t, err)
			return newStore(t, database, registrations...)
		})
}

func TestAStoreRefusesARegistrationThatLacksAField(t *testing.T) {
	t.Parallel()
	registration := snapshottest.TFRs(t)
	registration.MinimumCount = 0

	_, err := postgis.NewStore(nil, registration)

	require.EqualError(t, err, `register "faa-tfr": minimum count is 0, not above zero`)
}

// A period lost on the way could hide an airspace that is in effect.
func TestASwapFailsRatherThanLoseAPeriodItCannotWrite(t *testing.T) {
	t.Parallel()
	type unknownPeriod struct{ airspace.Window }
	store := newStore(t, newPool(t, postgistest.NewDatabase(t)), snapshottest.TFRs(t))
	definition := stadiumTFR(t)
	definition.Schedule = schedule(t, airspace.NotInEffect, unknownPeriod{definition.EffectiveWindow})
	tfr, err := airspace.New(definition, loadedNow())
	require.NoError(t, err)

	err = store.Swap(t.Context(), "faa-tfr",
		snapshot.New(airspace.NewLoad(time.Now()), []airspace.Airspace{tfr}))

	require.ErrorContains(t, err, "can't write a period of type postgis_test.unknownPeriod")
}

func TestASwapTheDatabaseRefusesLeavesTheLastSnapshotInPlace(t *testing.T) {
	t.Parallel()
	store := newStore(t, newPool(t, postgistest.NewDatabase(t)), snapshottest.TFRs(t))
	swapIn(t, store, "6/4823")

	// No text in PostgreSQL holds a zero byte.
	err := store.Swap(t.Context(), "faa-tfr", snapshot.New(
		airspace.NewLoad(time.Now()), snapshottest.StadiumTFRs(t, "6/4824", "6/\x004825")))

	require.ErrorContains(t, err, `swap "faa-tfr": `)
	require.NotErrorIs(t, err, snapshot.ErrRepeatedID)
	last, err := store.Read(t.Context(), "faa-tfr")
	require.NoError(t, err)
	require.Equal(t, []string{"6/4823"}, snapshottest.SourceIdentifiers(last))
}

func newStore(
	t *testing.T, database *pgxpool.Pool, registrations ...snapshot.Registration,
) *postgis.Store {
	t.Helper()
	store, err := postgis.NewStore(database, registrations...)
	require.NoError(t, err)
	return store
}

func newPool(t *testing.T, connectionString string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), connectionString)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

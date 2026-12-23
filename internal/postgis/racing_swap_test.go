package postgis_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/postgis/postgistest"
	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

func TestASwapInTheMiddleOfAReadLeavesItTheSnapshotItStartedOn(t *testing.T) {
	t.Parallel()
	database := postgistest.NewDatabase(t)
	swapping := newStore(t, newPool(t, database), snapshottest.TFRs(t))
	swapIn(t, swapping, "6/4823")
	config, err := pgxpool.ParseConfig(database)
	require.NoError(t, err)
	config.ConnConfig.Tracer = beforeReadingAirspaces(func() { swapIn(t, swapping, "6/4901") })
	interrupted, err := pgxpool.NewWithConfig(t.Context(), config)
	require.NoError(t, err)
	t.Cleanup(interrupted.Close)

	last, err := newStore(t, interrupted, snapshottest.TFRs(t)).Read(t.Context(), "faa-tfr")

	require.NoError(t, err)
	require.Equal(t, []string{"6/4823"}, snapshottest.SourceIdentifiers(last))
}

func TestSwapsAtOnceLeaveOneSnapshotWhole(t *testing.T) {
	t.Parallel()
	database := newPool(t, postgistest.NewDatabase(t))
	store := newStore(t, database, snapshottest.TFRs(t))
	one, other := []string{"6/4823", "6/4824"}, []string{"6/4824", "6/4901"}

	for range 10 {
		var swaps sync.WaitGroup
		for _, identifiers := range [][]string{one, other} {
			next := snapshot.New(airspace.NewLoad(time.Now()), snapshottest.StadiumTFRs(t, identifiers...))
			swaps.Go(func() { assert.NoError(t, store.Swap(t.Context(), "faa-tfr", next)) })
		}
		swaps.Wait()

		last, err := store.Read(t.Context(), "faa-tfr")
		require.NoError(t, err)
		require.Contains(t, [][]string{one, other}, snapshottest.SourceIdentifiers(last))
	}
}

// beforeReadingAirspaces is a tracer that runs just before a query for airspaces does.
type beforeReadingAirspaces func()

func (f beforeReadingAirspaces) TraceQueryStart(
	ctx context.Context, _ *pgx.Conn, query pgx.TraceQueryStartData,
) context.Context {
	if strings.Contains(query.SQL, "FROM airspaces") {
		f()
	}
	return ctx
}

func (f beforeReadingAirspaces) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

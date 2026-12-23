package postgis_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/postgis/postgistest"
	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

func TestAnUnreachableDatabaseIsAnErrorWithoutItsPassword(t *testing.T) {
	t.Parallel()
	unreachable := newPool(t, "postgres://air:hunter2@127.0.0.1:1/air?sslmode=disable")
	store := newStore(t, unreachable, snapshottest.TFRs(t))

	_, err := store.Read(t.Context(), "faa-tfr")

	require.ErrorContains(t, err, `read "faa-tfr": `)
	require.NotContains(t, err.Error(), "hunter2")
}

func TestALoadThatCannotBeReadIsTheDatabasesErrorRatherThanNeverLoaded(t *testing.T) {
	t.Parallel()
	database := newPool(t, postgistest.NewDatabase(t))
	_, err := database.Exec(t.Context(), "DROP TABLE snapshots")
	require.NoError(t, err)

	_, err = newStore(t, database, snapshottest.TFRs(t)).Read(t.Context(), "faa-tfr")

	require.ErrorContains(t, err, `relation "snapshots" does not exist`)
}

func TestAReadThatFailsPartwayIsAnErrorRatherThanWhatItHadRead(t *testing.T) {
	t.Parallel()
	database := newPool(t, postgistest.NewDatabase(t))
	store := newStore(t, database, snapshottest.TFRs(t))
	swapIn(t, store, "6/4823", "6/4824")
	// The query succeeds, and its last row fails.
	_, err := database.Exec(t.Context(), `
		ALTER TABLE airspaces RENAME TO stored;
		CREATE VIEW airspaces AS
			SELECT source, id, lateral_boundary, details FROM stored
			UNION ALL
			SELECT source, (1 / (length(source) - length(source)))::text, NULL, NULL FROM snapshots`)
	require.NoError(t, err)

	last, err := store.Read(t.Context(), "faa-tfr")

	require.ErrorContains(t, err, "division by zero")
	require.Empty(t, snapshottest.SourceIdentifiers(last))
}

func TestARecordThatCannotBeReadIsAnErrorRatherThanAGuess(t *testing.T) {
	t.Parallel()
	database := newPool(t, postgistest.NewDatabase(t))

	for name, tc := range map[string]struct{ change, want string }{
		"a unit that doesn't go with its reference": {
			set("{vertical_limits,ceiling,at,unit}", `"hundreds of ft"`),
			"ceiling: no altitude has its unit and reference",
		},
		"a ceiling that says nothing": {
			set("{vertical_limits,ceiling}", `{}`), "ceiling: no altitude has its unit and reference",
		},
		"a state this version doesn't know": {
			set("{schedule,other_times}", `"suspended"`), `"suspended" names no airspace.EffectState`,
		},
		"a window that ends before it starts": {
			set("{effective_window,end}", `"2001-01-01T00:00:00Z"`),
			"window ends at 2001-01-01T00:00:00Z, not after its start",
		},
		"a window of its schedule that ends before it starts": {
			set("{schedule,windows,0,end}", `"2001-01-01T00:00:00Z"`),
			"window ends at 2001-01-01T00:00:00Z, not after its start",
		},
		"hours that no clock shows": {
			set("{schedule,recurring_hours,0,end,hour}", `25`), "25:00 is not a time of day",
		},
		"a ceiling's value under another name": {
			rename("{vertical_limits,ceiling,at}", "value", "feet"), anotherForm,
		},
		"a ceiling without its value": {
			remove("{vertical_limits,ceiling,at,value}"), anotherForm,
		},
		"a schedule's windows under another name": {
			rename("{schedule}", "windows", "periods"), anotherForm,
		},
		"a schedule without its windows": {
			remove("{schedule,windows}"), anotherForm,
		},
		"a member this version doesn't know": {
			set("{schedule,exceptions}", `["2026-12-25"]`), anotherForm,
		},
	} {
		t.Run(name, func(t *testing.T) {
			store := newStore(t, database, snapshottest.TFRs(t))
			tfr := scheduledTFR(t)
			require.NoError(t, store.Swap(t.Context(), "faa-tfr", snapshot.New(
				airspace.NewLoad(time.Now()), []airspace.Airspace{tfr})))
			_, err := database.Exec(t.Context(), "UPDATE airspaces SET details = "+tc.change)
			require.NoError(t, err)

			_, err = store.Read(t.Context(), "faa-tfr")

			require.ErrorContains(t, err, tc.want)
			require.ErrorContains(t, err, string(tfr.ID()))
		})
	}
}

// A search resumes after the ID in the row, and its client holds the one in the airspace.
func TestARowWhoseIDIsNotTheOneItsRecordMakesIsAnError(t *testing.T) {
	t.Parallel()
	database := newPool(t, postgistest.NewDatabase(t))
	store := newStore(t, database, snapshottest.TFRs(t))
	swapIn(t, store, "6/4823")
	_, err := database.Exec(t.Context(),
		"UPDATE airspaces SET details = "+set("{distinguisher}", `"Area B"`))
	require.NoError(t, err)

	_, err = store.Read(t.Context(), "faa-tfr")

	require.ErrorContains(t, err, fmt.Sprintf("airspace %s: its record makes the ID ",
		snapshottest.StadiumTFR(t, "6/4823").ID()))
}

const anotherForm = "its record isn't in the form this version writes"

// set, rename and remove are SQL for a record with one member changed.
func set(path, value string) string {
	return fmt.Sprintf("jsonb_set(details, '%s', '%s')", path, value)
}

func rename(parent, from, to string) string {
	return fmt.Sprintf(`jsonb_set(details, '%[1]s', (details #> '%[1]s') - '%[2]s' ||
		jsonb_build_object('%[3]s', details #> '%[1]s' -> '%[2]s'))`, parent, from, to)
}

func remove(path string) string { return fmt.Sprintf("details #- '%s'", path) }

// scheduledTFR has a ceiling, a window and recurring hours, each with members to change.
func scheduledTFR(t *testing.T) airspace.Airspace {
	t.Helper()
	definition := stadiumTFR(t)
	definition.VerticalLimits = verticalLimits(t,
		airspace.Surface(), newCeiling(t, feetMSL(t, 3000), airspace.Inclusive))
	definition.Schedule = schedule(t, airspace.NotInEffect,
		definition.EffectiveWindow,
		recurringHours(t, "UTC", clock(t, 7, 15), clock(t, 22, 0), time.Sunday))
	tfr, err := airspace.New(definition, loadedNow())
	require.NoError(t, err)
	return tfr
}

// swapIn loads TFRs that differ only in their source's identifiers.
func swapIn(t *testing.T, store snapshottest.ReadStore, sourceIdentifiers ...string) {
	t.Helper()
	require.NoError(t, store.Swap(t.Context(), "faa-tfr", snapshot.New(
		airspace.NewLoad(time.Now()), snapshottest.StadiumTFRs(t, sourceIdentifiers...))))
}

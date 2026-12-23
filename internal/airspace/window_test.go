package airspace_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestAWindowThatCannotBeRightIsRejected(t *testing.T) {
	start := time.Date(2026, time.November, 1, 20, 20, 0, 0, time.UTC)

	for name, tc := range map[string]struct {
		start time.Time
		end   airspace.End
		want  string
	}{
		"no start": {
			start: time.Time{},
			end:   airspace.UntilFurtherNotice(),
			want:  "window has no start",
		},
		"an end that was never set": {
			start: start,
			end:   airspace.End{},
			want:  "window has no end, and doesn't say until further notice",
		},
		"neither a start nor an end": {
			start: time.Time{},
			end:   airspace.End{},
			want: "window has no start\n" +
				"window has no end, and doesn't say until further notice",
		},
		"an end before its start": {
			start: start,
			end:   airspace.EndsAt(start.Add(-time.Hour)),
			want:  "window ends at 2026-11-01T19:20:00Z, not after its start at 2026-11-01T20:20:00Z",
		},
		"an end at its start": {
			start: start,
			end:   airspace.EndsAt(start),
			want:  "window ends at 2026-11-01T20:20:00Z, not after its start at 2026-11-01T20:20:00Z",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewWindow(tc.start, tc.end)

			require.EqualError(t, err, tc.want)
		})
	}
}

func TestAWindowHoldsItsInstantsInUTC(t *testing.T) {
	start := time.Now().UTC()
	end := start.Add(time.Hour)
	central := time.FixedZone("CST", -6*60*60)

	require.Equal(t,
		newWindow(t, start, airspace.EndsAt(end)),
		newWindow(t, start.In(central), airspace.EndsAt(end.In(central))))
}

func TestAWindowSaysWhenItStartsAndEnds(t *testing.T) {
	start := time.Now().UTC()
	end := start.Add(time.Hour)

	window := newWindow(t, start, airspace.EndsAt(end))

	endsAt, hasEnd := window.End().Instant()
	require.Equal(t, start, window.Start())
	require.True(t, hasEnd)
	require.Equal(t, end, endsAt)
}

func TestAWindowUntilFurtherNoticeHasNoInstantItEndsAt(t *testing.T) {
	window := newWindow(t, time.Now(), airspace.UntilFurtherNotice())

	_, hasEnd := window.End().Instant()

	require.False(t, hasEnd)
}

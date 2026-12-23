package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

func TestRegisteringASourceRequiresEveryFieldOfIt(t *testing.T) {
	_, err := snapshot.NewStore(snapshot.Registration{Source: " "})

	require.EqualError(t, err, `register " ": source has no name`+"\n"+
		`register " ": maximum age is 0s since the last check, not above zero`+"\n"+
		`register " ": source has no coverage`+"\n"+
		`register " ": minimum count is 0, not above zero`+"\n"+
		`register " ": shrink threshold is 0, not between 0 and 1`)
}

func TestAShrinkThresholdThatNoLoadCouldFailIsRejected(t *testing.T) {
	registration := snapshottest.TFRs(t)
	registration.ShrinkThreshold = 1

	_, err := snapshot.NewStore(registration)

	require.EqualError(t, err, `register "faa-tfr": shrink threshold is 1, not between 0 and 1`)
}

func TestRegisteringASourceTwiceIsRejected(t *testing.T) {
	_, err := snapshot.NewStore(snapshottest.TFRs(t), snapshottest.TFRs(t))

	require.EqualError(t, err, `register "faa-tfr": source is already registered`)
}

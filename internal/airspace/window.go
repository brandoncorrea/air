package airspace

import (
	"errors"
	"fmt"
	"time"
)

// Window is a span of time that includes its start and excludes its end.
type Window struct {
	start time.Time
	end   End
}

// End is when a window ends.
type End struct {
	kind endKind
	at   time.Time
}

// endKind's zero value is an end nobody set.
type endKind int

const (
	atInstant endKind = iota + 1
	untilFurtherNotice
)

func EndsAt(instant time.Time) End {
	return End{kind: atInstant, at: instant.UTC()}
}

// UntilFurtherNotice is the end of a window whose source gives it none.
func UntilFurtherNotice() End {
	return End{kind: untilFurtherNotice}
}

func NewWindow(start time.Time, end End) (Window, error) {
	start = start.UTC()
	if err := requireStartAndEnd(start, end); err != nil {
		return Window{}, err
	}
	if end.hasPassed(start) {
		return Window{}, fmt.Errorf("window ends at %s, not after its start at %s",
			end.at.Format(time.RFC3339), start.Format(time.RFC3339))
	}
	return Window{start: start, end: end}, nil
}

func (w Window) Start() time.Time { return w.start }

func (w Window) End() End { return w.end }

// Instant returns false for a window that lasts until further notice.
func (e End) Instant() (time.Time, bool) { return e.at, e.kind == atInstant }

func requireStartAndEnd(start time.Time, end End) error {
	var missing []error
	if start.IsZero() {
		missing = append(missing, errors.New("window has no start"))
	}
	if end == (End{}) {
		missing = append(missing,
			errors.New("window has no end, and doesn't say until further notice"))
	}
	return errors.Join(missing...)
}

func (w Window) contains(instant time.Time) bool {
	return !instant.Before(w.start) && !w.end.hasPassed(instant)
}

func (w Window) overlaps(other Window) bool {
	return !w.end.hasPassed(other.start) && !other.end.hasPassed(w.start)
}

func (e End) hasPassed(instant time.Time) bool {
	return e.kind == atInstant && !instant.Before(e.at)
}

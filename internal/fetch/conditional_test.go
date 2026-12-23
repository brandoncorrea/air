package fetch_test

import (
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/fetch"
)

const (
	anETag        = `W/"edition-2"`
	aLastModified = "Tue, 22 Dec 2026 09:00:00 GMT"
)

func TestReturnsTheValidatorsOfWhatItRead(t *testing.T) {
	client := newClient(t, config(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("ETag", anETag)
		w.Header().Set("Last-Modified", aLastModified)
	}))

	validators, err := client.Get(t.Context(), fetch.Request{}, readInto(new(string)))

	require.NoError(t, err)
	require.Equal(t, fetch.Validators{ETag: anETag, LastModified: aLastModified}, validators)
}

func TestReturnsNoValidatorsForWhatTheReaderRefused(t *testing.T) {
	client := newClient(t, config(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("ETag", anETag)
	}))

	validators, err := client.Get(t.Context(), fetch.Request{}, func(http.Header, io.Reader) error {
		return errors.New("not an edition")
	})

	require.EqualError(t, err, "get https://source.example: not an edition")
	require.Zero(t, validators)
}

func TestAsksOnlyForWhatChangedSinceTheHeldAnswer(t *testing.T) {
	for _, c := range []struct {
		name string
		held fetch.Validators
		want http.Header
	}{
		{"by nothing, holding none", fetch.Validators{}, http.Header{}},
		{"by its ETag", fetch.Validators{ETag: anETag}, http.Header{"If-None-Match": {anETag}}},
		{
			"by when it was last modified",
			fetch.Validators{LastModified: aLastModified},
			http.Header{"If-Modified-Since": {aLastModified}},
		},
		{
			"by both",
			fetch.Validators{ETag: anETag, LastModified: aLastModified},
			http.Header{"If-None-Match": {anETag}, "If-Modified-Since": {aLastModified}},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			conditions := http.Header{}
			client := newClient(t, config(t, func(_ http.ResponseWriter, r *http.Request) {
				for _, name := range []string{"If-None-Match", "If-Modified-Since"} {
					if values, isSent := r.Header[name]; isSent {
						conditions[name] = values
					}
				}
			}))

			_, err := getBody(t, client, fetch.Request{Held: c.held})

			require.NoError(t, err)
			require.Equal(t, c.want, conditions)
		})
	}
}

func TestSaysWhenTheHeldAnswerHasNotChanged(t *testing.T) {
	for _, c := range []struct {
		name string
		held fetch.Validators
	}{
		{"by its ETag", fetch.Validators{ETag: anETag}},
		{"by when it was last modified", fetch.Validators{LastModified: aLastModified}},
	} {
		t.Run(c.name, func(t *testing.T) {
			client := newClient(t, config(t, notModified))

			_, err := client.Get(t.Context(), fetch.Request{Held: c.held}, unread(t))

			require.ErrorIs(t, err, fetch.ErrNotModified)
		})
	}
}

func TestNeverSaysAnAnswerNobodyHoldsHasNotChanged(t *testing.T) {
	client := newClient(t, config(t, notModified))

	_, err := client.Get(t.Context(), fetch.Request{}, unread(t))

	require.NotErrorIs(t, err, fetch.ErrNotModified)
	require.EqualError(t, err, "get https://source.example: status 304")
}

func notModified(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotModified) }

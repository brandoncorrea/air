package fetch_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/fetch"
)

func TestReadsAnAnswerAsLargeAsTheSizeLimit(t *testing.T) {
	cfg := config(t, answer("Class B"))
	cfg.MaxResponseBytes = int64(len("Class B"))

	body, err := getBody(t, newClient(t, cfg), fetch.Request{})

	require.NoError(t, err)
	require.Equal(t, "Class B", body)
}

func TestFailsOnAnAnswerOverTheSizeLimit(t *testing.T) {
	for _, c := range readers() {
		t.Run(c.name, func(t *testing.T) {
			cfg := config(t, answer("Class B"))
			cfg.MaxResponseBytes = int64(len("Class"))

			_, err := newClient(t, cfg).Get(t.Context(), fetch.Request{}, c.read)

			require.ErrorContains(t, err, "get https://source.example: the answer is over 5 bytes")
		})
	}
}

func TestLimitsAnAnswerTo64MiBByDefault(t *testing.T) {
	client := newClient(t, fetch.Config{
		BaseURL:   "https://source.example",
		Transport: endlessSource{},
	})

	_, err := client.Get(t.Context(), fetch.Request{}, stopEarly)

	require.ErrorContains(t, err, "the answer is over 67108864 bytes")
}

func TestFailsOnAnAnswerCutShort(t *testing.T) {
	for _, c := range readers() {
		t.Run(c.name, func(t *testing.T) {
			client := newClient(t, config(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "7")
				answer("Class")(w, r)
			}))

			_, err := client.Get(t.Context(), fetch.Request{}, c.read)

			require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		})
	}
}

// namedReader is a case for a test of what no reader may let through.
type namedReader struct {
	name string
	read fetch.Reader
}

// readers returns a reader that would notice a body that ends early, and one that
// wouldn't, as a decoder that stops at the end of the first value doesn't.
func readers() []namedReader {
	return []namedReader{
		{"to a reader that reads it all", readInto(new(string))},
		{"to a reader that stops early", stopEarly},
	}
}

func stopEarly(http.Header, io.Reader) error { return nil }

// endlessSource is a transport to a source whose answer never ends, and takes no memory.
type endlessSource struct{}

func (endlessSource) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(endlessBody{})}, nil
}

type endlessBody struct{}

func (endlessBody) Read(p []byte) (int, error) { return len(p), nil }

func answer(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(body)) }
}

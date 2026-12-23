package fetch_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/fetch"
)

func TestGivesTheReaderWhatTheSourceAnswers(t *testing.T) {
	client := newClient(t, config(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Quota", "6000")
		w.Write([]byte("Class B"))
	}))
	var quota, body string

	_, err := client.Get(t.Context(), fetch.Request{}, func(header http.Header, r io.Reader) error {
		quota = header.Get("X-Quota")
		return readInto(&body)(header, r)
	})

	require.NoError(t, err)
	require.Equal(t, "6000", quota)
	require.Equal(t, "Class B", body)
}

func TestBuildsURLsUnderTheBaseURL(t *testing.T) {
	const baseURL = "https://source.example/rest"
	for _, c := range []struct {
		name    string
		request fetch.Request
		want    string
	}{
		{
			name:    "the path follows the base URL's",
			request: fetch.Request{Path: "layers/0"},
			want:    "https://source.example/rest/layers/0",
		},
		{
			name:    "the query is escaped",
			request: fetch.Request{Query: url.Values{"where": {"CLASS='B' & 1=1"}}},
			want:    "https://source.example/rest?where=CLASS%3D%27B%27+%26+1%3D1",
		},
		{
			name:    "a path can't add a query",
			request: fetch.Request{Path: "tfr?id=1"},
			want:    "https://source.example/rest/tfr%3Fid=1",
		},
		{
			name:    "a path can't name another host",
			request: fetch.Request{Path: "//elsewhere.example/tfr"},
			want:    "https://source.example/rest/elsewhere.example/tfr",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got string
			cfg := config(t, func(_ http.ResponseWriter, r *http.Request) {
				got = "https://" + r.Host + r.RequestURI
			})
			cfg.BaseURL = baseURL

			_, err := getBody(t, newClient(t, cfg), c.request)

			require.NoError(t, err)
			require.Equal(t, c.want, got)
		})
	}
}

func TestRefusesAPathItCannotKeepBelowTheBaseURL(t *testing.T) {
	for _, c := range []struct{ name, path, want string }{
		{"up from the base URL", "../other", `path "../other" has a ".." segment`},
		{"up from below it, escaped", "layers/%2e%2e/x", `path "layers/%2e%2e/x" has a ".." segment`},
		{"escapes that do not parse", "%zz", `unescape path "%zz": invalid URL escape "%zz"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			client := newClient(t, config(t, unreachable(t)))

			_, err := getBody(t, client, fetch.Request{Path: c.path})

			require.EqualError(t, err, c.want)
		})
	}
}

func TestFailsOnAnyStatusButOK(t *testing.T) {
	for _, status := range []int{http.StatusPartialContent, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			client := newClient(t, config(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
			}))

			_, err := client.Get(t.Context(), fetch.Request{Path: "tfr"}, unread(t))

			require.EqualError(t, err, fmt.Sprintf("get https://source.example/tfr: status %d", status))
		})
	}
}

func TestNamesTheServiceAndHowToReachItsOwner(t *testing.T) {
	var userAgent string
	client := newClient(t, config(t, func(_ http.ResponseWriter, r *http.Request) {
		userAgent = r.UserAgent()
	}))

	_, err := getBody(t, client, fetch.Request{})

	require.NoError(t, err)
	require.Equal(t, "air (+https://github.com/brandoncorrea/air)", userAgent)
}

func TestPassesOnAReadersAskToBackOff(t *testing.T) {
	client := newClient(t, config(t, answer(`{"error":{"code":429}}`)))

	_, err := client.Get(t.Context(), fetch.Request{}, func(http.Header, io.Reader) error {
		return fmt.Errorf("error 429 in a 200: %w", fetch.ErrBackOff)
	})

	require.ErrorIs(t, err, fetch.ErrBackOff)
	require.EqualError(t, err,
		"get https://source.example: error 429 in a 200: the source asks us to back off")
}

// config returns a Config for a source that handler plays, over HTTPS and in memory.
func config(t *testing.T, handler http.HandlerFunc) fetch.Config {
	t.Helper()
	server := httptest.NewTestServer(t, handler)
	return fetch.Config{
		BaseURL:   "https://source.example",
		Transport: server.Client().Transport,
	}
}

func newClient(t *testing.T, cfg fetch.Config) *fetch.Client {
	t.Helper()
	client, err := fetch.New(cfg)
	require.NoError(t, err)
	return client
}

// unreachable fails the test if anything asks it for an answer.
func unreachable(t *testing.T) http.HandlerFunc {
	return func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("the source was asked for %s", r.URL)
	}
}

// unread returns a reader that fails the test if it is given an answer.
func unread(t *testing.T) fetch.Reader {
	return func(http.Header, io.Reader) error {
		t.Error("the reader was given an answer")
		return nil
	}
}

// getBody gets req, and returns the body of the answer.
func getBody(t *testing.T, client *fetch.Client, req fetch.Request) (string, error) {
	t.Helper()
	var body string
	_, err := client.Get(t.Context(), req, readInto(&body))
	return body, err
}

// readInto returns a reader that keeps the whole body in into.
func readInto(into *string) fetch.Reader {
	return func(_ http.Header, body io.Reader) error {
		data, err := io.ReadAll(body)
		*into = string(data)
		return err
	}
}

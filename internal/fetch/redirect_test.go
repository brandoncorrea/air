package fetch_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/fetch"
)

func TestFollowsARedirectOnTheSourcesHost(t *testing.T) {
	client := newClient(t, config(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old" {
			http.Redirect(w, r, "/new", http.StatusFound)
			return
		}
		w.Write([]byte(r.URL.Path))
	}))

	body, err := getBody(t, client, fetch.Request{Path: "old"})

	require.NoError(t, err)
	require.Equal(t, "/new", body)
}

func TestRefusesARedirectOffTheSourcesSchemeAndHost(t *testing.T) {
	for _, c := range []struct{ name, location string }{
		{"to another host", "https://elsewhere.example/tfr"},
		{"to another port", "https://source.example:8443/tfr"},
		{"to http on the same host", "http://source.example/tfr"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var asked int
			client := newClient(t, config(t, func(w http.ResponseWriter, r *http.Request) {
				asked++
				http.Redirect(w, r, c.location, http.StatusFound)
			}))

			_, err := getBody(t, client, fetch.Request{})

			require.EqualError(t, err,
				fmt.Sprintf("Get %q: refused a redirect off https://source.example", c.location))
			require.Equal(t, 1, asked)
		})
	}
}

func TestStopsFollowingRedirectsAfterTen(t *testing.T) {
	var asked int
	client := newClient(t, config(t, func(w http.ResponseWriter, r *http.Request) {
		asked++
		http.Redirect(w, r, "/again", http.StatusFound)
	}))

	_, err := getBody(t, client, fetch.Request{})

	require.ErrorContains(t, err, "stopped after 10 redirects")
	require.Equal(t, 11, asked)
}

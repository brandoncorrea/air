package fetch_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/fetch"
)

func TestAcceptsABaseURLThatIsHTTPSOrOnLoopback(t *testing.T) {
	for _, c := range []struct{ name, baseURL string }{
		{"https", "https://source.example/rest"},
		{"http on localhost", "http://localhost:8081"},
		{"http on an IPv4 loopback address", "http://127.0.0.2:8081"},
		{"http on the IPv6 loopback address", "http://[::1]:8081"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := fetch.New(fetch.Config{BaseURL: c.baseURL})

			require.NoError(t, err)
		})
	}
}

func TestRejectsAnyOtherBaseURL(t *testing.T) {
	const (
		isInsecure      = "is not https, or http on loopback"
		hasNoHost       = "has no host"
		isMoreThanABase = "has more than a scheme, a host and a path"
	)
	for _, c := range []struct{ name, baseURL, want string }{
		{"http off loopback", "http://source.example", isInsecure},
		{"http on a host named like loopback", "http://localhost.example", isInsecure},
		{"another scheme on loopback", "ftp://localhost", isInsecure},
		{"no host", "https:///rest", hasNoHost},
		{"a port and no host", "https://:443", hasNoHost},
		{"a query, which each request sets", "https://source.example?f=json", isMoreThanABase},
		{"a fragment", "https://source.example#0", isMoreThanABase},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := fetch.New(fetch.Config{BaseURL: c.baseURL})

			require.EqualError(t, err, fmt.Sprintf("base URL %q %s", c.baseURL, c.want))
		})
	}
}

func TestKeepsAPasswordInTheBaseURLOutOfItsErrors(t *testing.T) {
	for _, c := range []struct{ name, baseURL, want string }{
		{
			name:    "in a URL that parses",
			baseURL: "https://air:secret@source.example",
			want:    `base URL "https://air:xxxxx@source.example" has more than a scheme, a host and a path`,
		},
		{
			name:    "in one that doesn't",
			baseURL: "https://air:secret",
			want:    "base URL is not a URL",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := fetch.New(fetch.Config{BaseURL: c.baseURL})

			require.EqualError(t, err, c.want)
		})
	}
}

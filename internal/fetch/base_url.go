package fetch

import (
	"errors"
	"fmt"
	"net"
	"net/url"
)

// checkBaseURL reports why a source can't be fetched from under baseURL, if it can't.
func checkBaseURL(baseURL string) error {
	base, err := url.Parse(baseURL)
	if err != nil {
		return errors.New("base URL is not a URL") // err could quote a password in it
	}

	redacted := base.Redacted()
	isSecure := base.Scheme == "https" || base.Scheme == "http" && isLoopback(base.Hostname())
	hasMoreThanAPath := base.User != nil || base.RawQuery != "" || base.Fragment != ""
	switch {
	case !isSecure:
		return fmt.Errorf("base URL %q is not https, or http on loopback", redacted)
	case base.Hostname() == "":
		return fmt.Errorf("base URL %q has no host", redacted)
	case hasMoreThanAPath:
		return fmt.Errorf("base URL %q has more than a scheme, a host and a path", redacted)
	}
	return nil
}

func isLoopback(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

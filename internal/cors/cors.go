// Package cors lets pages at the origins air is configured with read its answers, by
// the Fetch standard's CORS protocol (https://fetch.spec.whatwg.org/#http-cors-protocol).
package cors

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"
)

// Origins are the origins whose pages may read air's answers.
type Origins struct {
	allowed []string
}

// ParseOrigins reads a list of origins separated by commas, spaces or both, each as a
// browser sends it in the Origin header: https://example.com. An empty list allows none.
func ParseOrigins(list string) (Origins, error) {
	allowed := strings.FieldsFunc(list, isSeparator)
	var errs []error
	for _, origin := range allowed {
		if !isOrigin(origin) {
			errs = append(errs, fmt.Errorf("%q is not an origin, like https://example.com", origin))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return Origins{}, err
	}
	return Origins{allowed: allowed}, nil
}

// Allow returns routes, letting a page at one of o read their answers. It answers itself
// a preflight from one of o for a request routes answer.
func (o Origins) Allow(routes *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if !slices.Contains(o.allowed, origin) {
			routes.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Access-Control-Allow-Origin", origin)
		if isPreflightForARoute(r, routes) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		routes.ServeHTTP(w, r)
	})
}

// isPreflightForARoute reports whether r is a preflight for a request routes answer: the
// method it names, on its path.
func isPreflightForARoute(r *http.Request, routes *http.ServeMux) bool {
	if r.Method != http.MethodOptions {
		return false
	}
	asked := r.Clone(r.Context())
	asked.Method = r.Header.Get("Access-Control-Request-Method")
	_, pattern := routes.Handler(asked)
	return pattern != ""
}

func isSeparator(r rune) bool { return r == ',' || unicode.IsSpace(r) }

// isOrigin reports whether s is an origin as a browser writes one: an http or https scheme
// and a lowercase host, with no path, user or wildcard. Air compares origins exactly, so
// any other form would never match.
func isOrigin(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	isWebScheme := u.Scheme == "https" || u.Scheme == "http"
	isSchemeAndHostAlone := u.Host != "" && s == u.Scheme+"://"+u.Host
	hasNoCapitalOrWildcard := s == strings.ToLower(s) && !strings.Contains(s, "*")
	return isWebScheme && isSchemeAndHostAlone && hasNoCapitalOrWildcard
}

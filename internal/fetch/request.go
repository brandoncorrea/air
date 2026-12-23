package fetch

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// userAgent tells a source's operator who is asking, and where to reach us.
const userAgent = "air (+https://github.com/brandoncorrea/air)"

// Request names what to get from a source.
type Request struct {
	// Path is joined to the base URL, and may not climb out of it with "..". Check and escape
	// any part of it a source gave us.
	Path  string
	Query url.Values
	Held  Validators // of the answer already held, which Get then fetches only if it changed
}

// Validators tell one version of an answer from another (RFC 9110 §8.8). Keep them with
// what was made of that answer, and drop them with it.
type Validators struct {
	ETag         string
	LastModified string
}

// newHTTPRequest returns the HTTP request for req.
func (c *Client) newHTTPRequest(ctx context.Context, req Request) (*http.Request, error) {
	if err := checkPath(req.Path); err != nil {
		return nil, err
	}
	target, err := url.JoinPath(c.baseURL, req.Path)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	request.URL.RawQuery = req.Query.Encode()
	request.Header.Set("User-Agent", userAgent)
	if req.Held.ETag != "" {
		request.Header.Set("If-None-Match", req.Held.ETag)
	}
	if req.Held.LastModified != "" {
		request.Header.Set("If-Modified-Since", req.Held.LastModified)
	}
	return request, nil
}

// checkPath refuses a path that could leave the base URL it is joined to, or whose escapes
// don't parse.
func checkPath(path string) error {
	unescaped, err := url.PathUnescape(path) // since a server may read %2e%2e as ..
	if err != nil {
		return fmt.Errorf("unescape path %q: %w", path, err)
	}
	if slices.Contains(strings.Split(unescaped, "/"), "..") {
		return fmt.Errorf("path %q has a %q segment", path, "..")
	}
	return nil
}

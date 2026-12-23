// Package fetch gets a source's data over HTTP, within bounds every source is held to.
package fetch

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// What a request may take, unless Config says otherwise.
const (
	defaultTimeout               = time.Minute
	defaultMaxResponseBytes      = 64 << 20
	defaultMaxConcurrentRequests = 4
)

// maxRedirects is how many redirects a request follows before it fails.
const maxRedirects = 10

// Config sets up a Client. BaseURL is required, and the zero value of every other field
// means its default.
type Config struct {
	// BaseURL is what each Request's Path is joined to: https, or http on loopback.
	BaseURL string
	// Transport carries each request: http.DefaultTransport by default. Tests replace it.
	Transport http.RoundTripper

	Timeout               time.Duration // from asking to the answer's last byte, a minute by default
	MaxResponseBytes      int64         // in one answer, once decompressed, 64 MiB by default
	MaxConcurrentRequests int           // 4 by default
}

// Client gets data from one source. Goroutines that fetch from it share one Client, whose
// cap on concurrent requests covers only its own.
type Client struct {
	baseURL          string
	timeout          time.Duration
	maxResponseBytes int64
	http             *http.Client
	turns            chan struct{} // holds one for each request running, and has room for no more
}

// New returns a Client for the source at cfg.BaseURL.
func New(cfg Config) (*Client, error) {
	if err := checkBaseURL(cfg.BaseURL); err != nil {
		return nil, err
	}
	maxConcurrentRequests := cmp.Or(cfg.MaxConcurrentRequests, defaultMaxConcurrentRequests)
	return &Client{
		baseURL:          cfg.BaseURL,
		timeout:          cmp.Or(cfg.Timeout, defaultTimeout),
		maxResponseBytes: cmp.Or(cfg.MaxResponseBytes, defaultMaxResponseBytes),
		http:             &http.Client{Transport: cfg.Transport, CheckRedirect: checkRedirect},
		turns:            make(chan struct{}, maxConcurrentRequests),
	}, nil
}

// ErrNotModified says the source's answer is the one whose Validators the request held.
var ErrNotModified = errors.New("not modified")

// ErrBackOff says the source asks us to slow down. A Reader wraps it when it's the answer
// that says so, as when a source reports an error with status 200.
var ErrBackOff = errors.New("the source asks us to back off")

// Reader reads a source's answer.
type Reader func(header http.Header, body io.Reader) error

// Get asks the source for req, gives read its answer, and returns the answer's Validators.
// It fails with ErrNotModified, and never calls read, when the answer is the one req holds.
// It waits its turn first, for as long as ctx allows, so read must not call Get.
func (c *Client) Get(ctx context.Context, req Request, read Reader) (Validators, error) {
	select {
	case c.turns <- struct{}{}:
		defer func() { <-c.turns }()
	case <-ctx.Done():
		return Validators{}, fmt.Errorf("wait for a turn to fetch from %s: %w", c.baseURL, ctx.Err())
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.get(ctx, req, read)
}

func (c *Client) get(ctx context.Context, req Request, read Reader) (Validators, error) {
	request, err := c.newHTTPRequest(ctx, req)
	if err != nil {
		return Validators{}, err
	}

	response, err := c.http.Do(request)
	if err != nil {
		return Validators{}, err
	}
	defer response.Body.Close()
	if err := checkStatus(response.StatusCode, req.Held); err != nil {
		return Validators{}, fmt.Errorf("get %s: %w", request.URL, err)
	}
	if err := c.readAnswer(response, read); err != nil {
		return Validators{}, fmt.Errorf("get %s: %w", request.URL, err)
	}
	return Validators{
		ETag:         response.Header.Get("ETag"),
		LastModified: response.Header.Get("Last-Modified"),
	}, nil
}

// checkRedirect refuses a redirect off the scheme and host the first request in via went to.
func checkRedirect(next *http.Request, via []*http.Request) error {
	source := via[0].URL
	if next.URL.Scheme != source.Scheme || next.URL.Host != source.Host {
		return fmt.Errorf("refused a redirect off %s://%s", source.Scheme, source.Host)
	}
	if len(via) > maxRedirects {
		return fmt.Errorf("stopped after %d redirects", maxRedirects)
	}
	return nil
}

// checkStatus fails any status but 200, the only one whose body is a whole answer. It
// believes a 304 only if held names an answer the source could mean.
func checkStatus(status int, held Validators) error {
	isHeld := held != Validators{}
	switch {
	case status == http.StatusOK:
		return nil
	case status == http.StatusNotModified && isHeld:
		return ErrNotModified
	}
	return fmt.Errorf("status %d", status)
}

// readAnswer gives read what response holds, and fails unless all of it arrived within the
// size limit.
func (c *Client) readAnswer(response *http.Response, read Reader) error {
	body := http.MaxBytesReader(nil, response.Body, c.maxResponseBytes)
	err := read(response.Header, body)
	if err == nil {
		// A reader that stops early hasn't seen whether the rest arrived.
		_, err = io.Copy(io.Discard, body)
	}
	if _, isTooLarge := errors.AsType[*http.MaxBytesError](err); isTooLarge {
		return fmt.Errorf("the answer is over %d bytes: %w", c.maxResponseBytes, err)
	}
	return err
}

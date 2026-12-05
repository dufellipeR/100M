// Package httpx is a small HTTP client for third-party APIs: per-request
// timeout, bounded retries with jittered backoff (network errors and 5xx
// only), response size limit and a generic User-Agent.
package httpx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"time"
)

// MaxBody is the largest response body read (1 MiB).
const MaxBody = 1 << 20

// Response is a fully read HTTP response.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// TransportError is a failure before any HTTP status was received.
type TransportError struct {
	Timeout bool
	Err     error
}

func (e *TransportError) Error() string { return e.Err.Error() }
func (e *TransportError) Unwrap() error { return e.Err }

// Client performs GET requests with retries.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	Timeout   time.Duration   // per attempt
	Backoff   []time.Duration // one entry per retry
	sleep     func(context.Context, time.Duration) error
}

// New returns a Client with the defaults described in the design (10 s
// timeout, 2 retries at ~0.5 s and ~1.5 s).
func New(userAgent string) *Client {
	return &Client{
		HTTP:      &http.Client{},
		UserAgent: userAgent,
		Timeout:   10 * time.Second,
		Backoff:   []time.Duration{500 * time.Millisecond, 1500 * time.Millisecond},
		sleep:     sleepCtx,
	}
}

// Get fetches url. Headers in extra are added to the request. Responses with
// any status are returned as-is (callers interpret 4xx); only transport
// errors and 5xx are retried. After the last attempt a 5xx is returned as a
// Response, not an error.
func (c *Client) Get(ctx context.Context, url string, extra map[string]string) (*Response, error) {
	for attempt := 0; ; attempt++ {
		resp, err := c.once(ctx, url, extra)
		retryable := err != nil || resp.Status >= 500
		if !retryable || attempt >= len(c.Backoff) || ctx.Err() != nil {
			if err != nil {
				return nil, err
			}
			return resp, nil
		}
		if err := c.sleep(ctx, jitter(c.Backoff[attempt])); err != nil {
			return nil, &TransportError{Timeout: true, Err: err}
		}
	}
}

func (c *Client) once(ctx context.Context, url string, extra map[string]string) (*Response, error) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")
	for k, v := range extra {
		req.Header.Set(k, v)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, &TransportError{Timeout: isTimeout(err), Err: err}
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, MaxBody+1))
	if err != nil {
		return nil, &TransportError{Timeout: isTimeout(err), Err: err}
	}
	if len(body) > MaxBody {
		return nil, fmt.Errorf("resposta maior que %d bytes", MaxBody)
	}
	return &Response{Status: res.StatusCode, Header: res.Header, Body: body}, nil
}

func isTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func jitter(d time.Duration) time.Duration {
	return d + time.Duration(rand.Int64N(int64(d)/4+1))
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

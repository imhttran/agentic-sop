package httpclient

import (
	"context"
	"net/http"
	"time"
)

// Client sends HTTP requests. Retries, Backoff, and MaxBackoff are configured by
// the caller.
type Client struct {
	HTTP       *http.Client
	Retries    int
	Backoff    time.Duration
	MaxBackoff time.Duration
}

// New returns a Client using h, or http.DefaultClient when h is nil.
func New(h *http.Client) *Client {
	if h == nil {
		h = http.DefaultClient
	}
	return &Client{HTTP: h}
}

// Do sends req. The current implementation sends exactly one attempt.
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	return c.HTTP.Do(req.WithContext(ctx))
}

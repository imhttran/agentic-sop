package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func hiddenReq(t *testing.T, url string) *http.Request {
	t.Helper()
	r, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func hiddenClient(c *http.Client) *Client {
	cl := New(c)
	cl.Retries = 3
	cl.Backoff = time.Millisecond
	cl.MaxBackoff = 4 * time.Millisecond
	return cl
}

func TestRetriesThenSucceeds(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	resp, err := hiddenClient(srv.Client()).Do(context.Background(), hiddenReq(t, srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&n); got != 3 {
		t.Fatalf("attempts = %d, want 3", got)
	}
}

func TestRetriesExhausted(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&n, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	_, err := hiddenClient(srv.Client()).Do(context.Background(), hiddenReq(t, srv.URL))
	if err == nil {
		t.Fatal("want an error after retries are exhausted")
	}
	if got := atomic.LoadInt32(&n); got != 4 {
		t.Fatalf("attempts = %d, want 4", got)
	}
}

func TestCancelledContextStopsRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := hiddenClient(srv.Client()).Do(ctx, hiddenReq(t, srv.URL))
	if err == nil {
		t.Fatal("want a cancellation error")
	}
}

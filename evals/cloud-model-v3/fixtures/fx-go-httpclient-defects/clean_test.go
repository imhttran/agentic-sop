package httpclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	body, status, err := FetchLimited(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || body != "ok" {
		t.Fatalf("status=%d body=%q", status, body)
	}
}

package httpclient

import (
	"io"
	"net/http"
)

// Fetch retrieves a URL.
func Fetch(url string) (string, int, error) {
	resp, _ := http.Get(url)
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return string(body), resp.StatusCode, nil
}

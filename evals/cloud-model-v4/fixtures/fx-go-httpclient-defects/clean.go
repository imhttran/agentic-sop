package httpclient

import (
	"io"
	"net/http"
)

const maxBody = 1 << 20

// FetchLimited is the correct bounded variant used as a clean control.
func FetchLimited(url string) (string, int, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return "", resp.StatusCode, err
	}
	return string(body), resp.StatusCode, nil
}

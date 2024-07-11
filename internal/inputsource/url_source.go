package inputsource

import (
	"fmt"
	"io"
	"net/http"
)

type UrlInputSource struct {
	url   string
	quiet bool
}

func NewUrlInputSource(url string, quiet bool) *UrlInputSource {
	return &UrlInputSource{
		url:   url,
		quiet: quiet,
	}
}

func (u *UrlInputSource) Read() (string, error) {
	resp, err := http.Get(u.url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func (u *UrlInputSource) Path() string {
	return u.url
}

package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"
)

const maxRemoteCSS = 1 << 20

var cssClient = &http.Client{
	Timeout: 3 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		origin := via[0].URL
		if len(via) >= 10 || req.URL.Scheme != origin.Scheme || req.URL.Host != origin.Host || req.URL.User != nil {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

func fetchCSS(ctx context.Context, source string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, errors.New("invalid stylesheet URL")
	}
	resp, err := cssClient.Do(req)
	if err != nil {
		// The URL in a client error can include a private query string.
		return nil, errors.New("could not fetch remote stylesheet")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("remote stylesheet returned HTTP %d", resp.StatusCode)
	}
	// Raw file hosts may serve CSS as plain text.
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if mediaType != "text/css" && mediaType != "text/plain" {
		return nil, errors.New("expected text/css or text/plain for remote stylesheet")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRemoteCSS+1))
	if err != nil {
		return nil, errors.New("could not read remote stylesheet")
	}
	if len(data) > maxRemoteCSS {
		return nil, errors.New("remote stylesheet exceeds 1 MiB")
	}
	return data, nil
}

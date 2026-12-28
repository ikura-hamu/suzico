package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRemoteCSS(t *testing.T) {
	const css = ".suzico-summary { color: blue; }"
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("followed a cross-origin redirect")
	}))
	defer other.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("forwarded browser credentials")
		}
		switch r.URL.RequestURI() {
		case "/style.css?v=1":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case "/raw":
			w.Header().Set("Content-Type", "text/plain")
		case "/redirect":
			http.Redirect(w, r, "/raw", http.StatusFound)
			return
		case "/external":
			http.Redirect(w, r, other.URL, http.StatusFound)
			return
		case "/large":
			_, _ = io.WriteString(w, strings.Repeat("a", maxRemoteCSS+1))
			return
		case "/html":
			w.Header().Set("Content-Type", "text/html")
		default:
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, css)
	}))
	defer origin.Close()

	var source string
	handler := New(NewDisplay(), func() string { return source }).Handler
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/style.css?v=1", http.StatusOK},
		{"/raw", http.StatusOK},
		{"/redirect", http.StatusOK},
		{"/external", http.StatusBadGateway},
		{"/large", http.StatusBadGateway},
		{"/missing", http.StatusBadGateway},
		{"/html", http.StatusBadGateway},
	} {
		source = origin.URL + tc.path
		req := httptest.NewRequest(http.MethodGet, "/custom.css?url=ignored", nil)
		req.Header.Set("Cookie", "test=1")
		req.Header.Set("Authorization", "Bearer test")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.path, res.Code, tc.want)
		}
		if tc.want == http.StatusOK {
			if res.Body.String() != css || res.Header().Get("Content-Type") != "text/css; charset=utf-8" {
				t.Errorf("%s: unexpected CSS response", tc.path)
			}
		} else if strings.Contains(res.Body.String(), origin.URL) || strings.Contains(res.Body.String(), css) {
			t.Errorf("%s: leaked remote content or URL", tc.path)
		}
	}
}

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOverlay(t *testing.T) {
	display := NewDisplay()
	text := "本文\n<img src=x>"
	display.Update(text, time.Now().UTC(), false)
	display.Fail()
	endpoint := New(display, nil).Handler
	res := httptest.NewRecorder()
	endpoint.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/summary", nil))
	var actual summary
	if err := json.Unmarshal(res.Body.Bytes(), &actual); err != nil || actual.Text != text || actual.Status != "stale" {
		t.Fatalf("unexpected response: %s", res.Body.String())
	}
	if strings.Contains(res.Body.String(), "summary_html") {
		t.Fatal("text mode should serve no HTML field")
	}
	res = httptest.NewRecorder()
	endpoint.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/.suzico/config.toml", nil))
	if res.Code != http.StatusNotFound {
		t.Fatal("overlay served an unexpected path")
	}
}

func TestMarkdownOverlay(t *testing.T) {
	text := `## 現在の作業

- **確認済み** と ` + "`go test`" + `
- [参照先](https://example.invalid/reference)

| 項目 | 状態 |
| --- | --- |
| Git | 確認中 |

![外部画像](https://example.invalid/image.png)

<div style="color: red">HTML ブロック</div>
`
	display := NewDisplay()
	display.Update(text, time.Now().UTC(), true)
	display.Fail()
	res := httptest.NewRecorder()
	New(display, nil).Handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/summary", nil))
	var actual summary
	if err := json.Unmarshal(res.Body.Bytes(), &actual); err != nil || actual.Text != text || actual.Status != "stale" {
		t.Fatalf("unexpected response: %s", res.Body.String())
	}
	for _, fragment := range []string{"<h2>現在の作業</h2>", "<strong>確認済み</strong>", "<code>go test</code>", "<li>参照先</li>", "<table>"} {
		if !strings.Contains(actual.HTML, fragment) {
			t.Errorf("rendering missing %q: %s", fragment, actual.HTML)
		}
	}
	for _, fragment := range []string{"<a", "<img", "<div", "example.invalid", "style="} {
		if strings.Contains(actual.HTML, fragment) {
			t.Errorf("unexpected markup %q: %s", fragment, actual.HTML)
		}
	}
}

func TestCustomCSS(t *testing.T) {
	var path string
	endpoint := New(NewDisplay(), func() string { return path }).Handler
	get := func(url string) *httptest.ResponseRecorder {
		t.Helper()
		res := httptest.NewRecorder()
		endpoint.ServeHTTP(res, httptest.NewRequest(http.MethodGet, url, nil))
		return res
	}

	page := get("/")
	html := page.Body.String()
	base := strings.Index(html, `href="/overlay.css"`)
	if base < 0 || strings.Index(html, `href="/custom.css"`) <= base {
		t.Fatal("custom CSS should follow the default stylesheet")
	}
	if !strings.Contains(page.Header().Get("Content-Security-Policy"), "style-src-elem 'self' 'unsafe-inline'") {
		t.Fatal("OBS inline styles are blocked")
	}
	for _, classes := range []string{"suzico-root", "suzico-page", "overlay suzico-overlay", "summary suzico-summary", "meta suzico-meta", "status suzico-status"} {
		if !strings.Contains(html, `class="`+classes+`"`) {
			t.Errorf("missing CSS classes %q", classes)
		}
	}

	if res := get("/custom.css"); res.Code != http.StatusOK || res.Body.Len() != 0 {
		t.Fatal("expected an empty stylesheet by default")
	}
	path = filepath.Join(t.TempDir(), "style.css")
	if res := get("/custom.css"); res.Code != http.StatusNotFound || strings.Contains(res.Body.String(), path) {
		t.Fatal("missing stylesheet should return 404 without exposing the local path")
	}
	for _, css := range []string{".summary { color: red; }", ".suzico-summary { color: blue; }"} {
		if err := os.WriteFile(path, []byte(css), 0600); err != nil {
			t.Fatal(err)
		}
		res := get("/custom.css?file=other.css")
		if res.Code != http.StatusOK || res.Header().Get("Content-Type") != "text/css; charset=utf-8" || res.Body.String() != css {
			t.Fatalf("unexpected stylesheet response: %v", res)
		}
	}
}

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOverlay(t *testing.T) {
	display := NewDisplay()
	text := "本文\n<img src=x>"
	display.Update(text, time.Now().UTC(), false)
	display.Fail()
	endpoint := New(display).Handler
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
	New(display).Handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/summary", nil))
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

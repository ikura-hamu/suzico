package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSummaryEvents(t *testing.T) {
	display := NewDisplay()
	handler := New(display, nil).Handler
	connect := func() *eventRecorder {
		ctx, cancel := context.WithCancel(t.Context())
		writer := &eventRecorder{ResponseRecorder: httptest.NewRecorder(), frames: make(chan string, 4)}
		done := make(chan struct{})
		go func() {
			defer close(done)
			handler.ServeHTTP(writer, httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/summary/events", nil))
		}()
		t.Cleanup(func() {
			cancel()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Error("stream stayed open after cancellation")
			}
		})
		return writer
	}
	first, second := connect(), connect()
	for _, client := range []*eventRecorder{first, second} {
		if got := client.next(t); got.Status != "waiting" || client.Header().Get("Content-Type") != "text/event-stream" {
			t.Fatalf("unexpected initial event: %+v", got)
		}
	}
	const text = "**作業中**\n2行目"
	display.Update(text, time.Now(), true)
	for _, client := range []*eventRecorder{first, second} {
		if got := client.next(t); got.Status != "ready" || got.Text != text || got.HTML == "" {
			t.Fatalf("unexpected summary event: %+v", got)
		}
	}
	display.Fail()
	for _, client := range []*eventRecorder{first, second, connect()} {
		if got := client.next(t); got.Status != "stale" || got.Text != text {
			t.Fatalf("expected retained summary on failure: %+v", got)
		}
	}
}

type eventRecorder struct {
	*httptest.ResponseRecorder
	frames chan string
}

func (r *eventRecorder) SetWriteDeadline(time.Time) error { return nil }

func (r *eventRecorder) Flush() {
	r.frames <- r.Body.String()
	r.Body.Reset()
}

func (r *eventRecorder) next(t *testing.T) summary {
	t.Helper()
	select {
	case frame := <-r.frames:
		data, ok := strings.CutPrefix(frame, "data: ")
		var value summary
		if !ok || !strings.HasSuffix(frame, "\n\n") || json.Unmarshal([]byte(data), &value) != nil {
			t.Fatalf("unexpected SSE frame: %q", frame)
		}
		return value
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for summary event")
		return summary{}
	}
}

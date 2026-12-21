package server

import (
	"sync"
	"time"
)

type summary struct {
	Status     string     `json:"status"`
	Text       string     `json:"summary"`
	HTML       string     `json:"summary_html,omitempty"`
	ObservedAt *time.Time `json:"observed_at"`
}

type Display struct {
	markdown bool
	mu       sync.RWMutex
	value    summary
}

func NewDisplay(markdown bool) *Display {
	return &Display{markdown: markdown, value: summary{Status: "waiting"}}
}

func (d *Display) Update(text string, observedAt time.Time) {
	next := summary{Status: "ready", Text: text, ObservedAt: &observedAt}
	if d.markdown {
		next.HTML = renderMarkdown(text)
	}
	d.mu.Lock()
	d.value = next
	d.mu.Unlock()
}

func (d *Display) Fail() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.value.Text == "" {
		d.value.Status = "unavailable"
	} else {
		d.value.Status = "stale"
	}
}

func (d *Display) get() summary {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.value
}

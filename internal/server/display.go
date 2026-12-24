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
	mu      sync.RWMutex
	value   summary
	changed chan struct{}
}

func NewDisplay() *Display {
	return &Display{value: summary{Status: "waiting"}, changed: make(chan struct{})}
}

func (d *Display) Update(text string, observedAt time.Time, markdown bool) {
	next := summary{Status: "ready", Text: text, ObservedAt: &observedAt}
	if markdown {
		next.HTML = renderMarkdown(text)
	}
	d.mu.Lock()
	d.value = next
	d.notify()
	d.mu.Unlock()
}

func (d *Display) Fail() {
	d.mu.Lock()
	defer d.mu.Unlock()
	status := "stale"
	if d.value.Text == "" {
		status = "unavailable"
	}
	if d.value.Status != status {
		d.value.Status = status
		d.notify()
	}
}

// notify wakes every stream without waiting for slow clients. The caller holds mu.
func (d *Display) notify() {
	close(d.changed)
	d.changed = make(chan struct{})
}

func (d *Display) current() (summary, <-chan struct{}) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.value, d.changed
}

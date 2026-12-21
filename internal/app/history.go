package app

import (
	"time"

	"suzico/internal/snapshot"
)

func (p *pipeline) publish(entry snapshot.Entry, useful bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sequence++
	p.latestOK = useful
	if useful {
		p.history = append(p.history, entry)
		if len(p.history) > p.historyLimit {
			p.history = p.history[1:]
		}
	}
}

func (p *pipeline) acquire(previous uint64, now time.Time) (uint64, []snapshot.Entry) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if previous == p.sequence || !p.latestOK || len(p.history) == 0 || p.store.Expired(p.history[len(p.history)-1].ObservedAt, now) {
		return p.sequence, nil
	}
	for _, entry := range p.history {
		if !p.store.Expired(entry.ObservedAt, now) {
			p.pinned = append(p.pinned, entry)
		}
	}
	return p.sequence, p.pinned
}

func (p *pipeline) release() {
	p.mu.Lock()
	p.pinned = nil
	p.mu.Unlock()
}

func (p *pipeline) prune(now time.Time) {
	// Keep input selection and deletion mutually exclusive until the inputs are pinned.
	p.mu.Lock()
	defer p.mu.Unlock()
	p.store.Prune(now, p.pinned)
}

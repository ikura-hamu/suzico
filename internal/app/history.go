package app

import (
	"errors"
	"log"
	"os"
	"slices"
	"time"

	"suzico/internal/observer"
	"suzico/internal/snapshot"
)

func (p *pipeline) record(at time.Time, results []observer.Result) {
	// Make saving and recording an entry atomic with respect to pruning.
	p.mu.Lock()
	defer p.mu.Unlock()
	entry, err := p.store.Save(at, results)
	if err != nil {
		log.Printf("save snapshot: %v", err)
	}
	p.sequence++
	p.latestOK = err == nil && hasSuccessfulObservation(results)
	if p.latestOK {
		p.history = append(p.history, entry)
		if p.historyLimit > 0 && len(p.history) > p.historyLimit {
			p.history = p.history[1:]
		}
	}
}

func hasSuccessfulObservation(results []observer.Result) bool {
	return slices.ContainsFunc(results, func(result observer.Result) bool { return result.Error == "" })
}

func (p *pipeline) acquire(previous uint64, now time.Time, limit int, retention time.Duration) (uint64, []snapshot.Entry) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if previous == p.sequence || !p.latestOK || len(p.history) == 0 || snapshot.Expired(p.history[len(p.history)-1].ObservedAt, now, retention) {
		return p.sequence, nil
	}
	for i := len(p.history) - 1; i >= 0 && len(p.pinned) < limit; i-- {
		entry := p.history[i]
		if !snapshot.Expired(entry.ObservedAt, now, retention) {
			p.pinned = append(p.pinned, entry)
		}
	}
	slices.Reverse(p.pinned)
	return p.sequence, p.pinned
}

func (p *pipeline) release() {
	p.mu.Lock()
	p.pinned = nil
	p.mu.Unlock()
}

func (p *pipeline) prune(now time.Time, retention time.Duration) {
	// Keep input selection and deletion mutually exclusive until the inputs are pinned.
	p.mu.Lock()
	defer p.mu.Unlock()
	p.store.Prune(now, retention, p.pinned)
	if len(p.history) == 0 {
		return
	}
	latest := p.history[len(p.history)-1]
	p.history = slices.DeleteFunc(p.history, func(entry snapshot.Entry) bool {
		if !snapshot.Expired(entry.ObservedAt, now, retention) {
			return false
		}
		_, err := os.Stat(p.store.ManifestPath(entry))
		return errors.Is(err, os.ErrNotExist)
	})
	p.latestOK = p.latestOK && len(p.history) > 0 && p.history[len(p.history)-1] == latest
}

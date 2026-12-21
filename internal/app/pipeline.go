package app

import (
	"context"
	"log"
	"slices"
	"sync"
	"time"

	"suzico/internal/observer"
	"suzico/internal/server"
	"suzico/internal/snapshot"
	"suzico/internal/summarizer"
)

type pipeline struct {
	store        *snapshot.Store
	display      *server.Display
	observer     observer.Options
	summarizer   summarizer.Options
	interval     time.Duration
	historyLimit int
	updates      chan struct{}

	mu       sync.Mutex
	history  []snapshot.Entry
	pinned   []snapshot.Entry
	sequence uint64
	latestOK bool
}

func (p *pipeline) collect(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		at := time.Now()
		results := observer.Collect(ctx, p.observer)
		if ctx.Err() != nil {
			return
		}
		entry, err := p.store.Save(at, results)
		if err != nil {
			log.Printf("save snapshot: %v", err)
		}
		p.publish(entry, err == nil && slices.ContainsFunc(results, func(result observer.Result) bool { return result.Error == "" }))
		select {
		case p.updates <- struct{}{}:
		default:
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *pipeline) summarize(ctx context.Context) {
	var handled uint64
	for {
		select {
		case <-ctx.Done():
			return
		case <-p.updates:
		}
		sequence, entries := p.acquire(handled, time.Now())
		if sequence == handled {
			continue
		}
		handled = sequence
		if len(entries) == 0 {
			p.display.Fail()
			continue
		}
		manifests := make([]string, 0, len(entries))
		for _, entry := range entries {
			manifests = append(manifests, p.store.ManifestPath(entry))
		}
		text, err := summarizer.Summarize(ctx, p.summarizer, manifests)
		p.release()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("summarizer: %v", err)
			p.display.Fail()
			continue
		}
		p.display.Update(text, entries[len(entries)-1].ObservedAt)
	}
}

func (p *pipeline) prunePeriodically(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			p.prune(now)
		}
	}
}

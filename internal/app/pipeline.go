package app

import (
	"context"
	"log"
	"sync"
	"time"

	"suzico/internal/config"
	"suzico/internal/observer"
	"suzico/internal/server"
	"suzico/internal/snapshot"
	"suzico/internal/summarizer"
)

type pipeline struct {
	store        *snapshot.Store
	display      *server.Display
	settings     func() config.Config
	cwd          string
	stateDir     string
	jobsDir      string
	historyLimit int
	updates      chan struct{}

	mu       sync.Mutex
	history  []snapshot.Entry
	pinned   []snapshot.Entry
	sequence uint64
	latestOK bool
}

func (p *pipeline) collect(ctx context.Context) {
	cfg := p.settings()
	interval := cfg.Observer.Interval.Duration
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		at := time.Now()
		results := observer.Collect(ctx, observerOptions(cfg, p.stateDir))
		if ctx.Err() != nil {
			return
		}
		p.record(at, results)
		select {
		case p.updates <- struct{}{}:
		default:
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cfg = p.settings()
			if next := cfg.Observer.Interval.Duration; next != interval {
				ticker.Reset(next)
				interval = next
			}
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
		cfg := p.settings()
		sequence, entries := p.acquire(handled, time.Now(), cfg.Summarizer.History, cfg.Observer.Retention.Duration)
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
		opts := summarizerOptions(cfg, p.cwd, p.jobsDir)
		text, err := summarizer.Summarize(ctx, opts, manifests)
		p.release()
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("summarizer: %v", err)
			p.display.Fail()
			continue
		}
		p.display.Update(text, entries[len(entries)-1].ObservedAt, opts.Markdown)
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
			p.prune(now, p.settings().Observer.Retention.Duration)
		}
	}
}

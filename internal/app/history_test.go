package app

import (
	"errors"
	"io/fs"
	"os"
	"testing"
	"time"

	"suzico/internal/observer"
	"suzico/internal/snapshot"
)

func TestHistoryPinsEntriesUntilSummaryFinishes(t *testing.T) {
	store, err := snapshot.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.StartRun(); err != nil {
		t.Fatal(err)
	}
	p := pipeline{store: store, historyLimit: 2}
	at := time.Now()
	p.record(at, []observer.Result{{Name: "work", File: "work.txt", Text: "current work"}})
	_, acquired := p.acquire(0, at, 2, time.Hour)
	if len(acquired) != 1 {
		t.Fatal("expected one pinned snapshot")
	}
	expiration := at.Add(time.Hour)
	p.prune(expiration, time.Hour)
	path := store.ManifestPath(acquired[0])
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("active snapshot was removed: %v", err)
	}
	p.release()
	if _, eligible := p.acquire(0, expiration, 2, time.Hour); len(eligible) != 0 {
		t.Fatal("expired snapshot eligible for a new summary")
	}
	p.prune(expiration, time.Hour)
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expired snapshot remains: %v", err)
	}
}

func TestHistoryUsesTheNewLimit(t *testing.T) {
	store, err := snapshot.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.StartRun(); err != nil {
		t.Fatal(err)
	}
	p := pipeline{store: store}
	base := time.Now().UTC()
	result := []observer.Result{{Name: "work", File: "work.txt", Text: "current work"}}
	p.record(base, result)
	p.record(base.Add(time.Second), result)
	seq, first := p.acquire(0, base.Add(time.Second), 1, 0)
	if len(first) != 1 || first[0].ObservedAt != base.Add(time.Second) {
		t.Fatalf("expected newest entry only, got %v", first)
	}
	p.release()
	p.record(base.Add(2*time.Second), result)
	_, next := p.acquire(seq, base.Add(2*time.Second), 3, 0)
	if len(next) != 3 || next[0].ObservedAt != base || next[2].ObservedAt != base.Add(2*time.Second) {
		t.Fatalf("expected all three entries in order, got %v", next)
	}
}

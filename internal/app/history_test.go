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
	store, err := snapshot.Open(t.TempDir(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.StartRun(); err != nil {
		t.Fatal(err)
	}
	p := pipeline{store: store, historyLimit: 2}
	at := time.Now()
	entry, err := store.Save(at, []observer.Result{{Name: "work", File: "work.txt", Text: "current work"}})
	if err != nil {
		t.Fatal(err)
	}
	p.publish(entry, true)
	_, acquired := p.acquire(0, at)
	if len(acquired) != 1 {
		t.Fatal("expected one pinned snapshot")
	}
	expiration := at.Add(time.Hour)
	p.prune(expiration)
	path := store.ManifestPath(entry)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("active snapshot was removed: %v", err)
	}
	p.release()
	if _, eligible := p.acquire(0, expiration); len(eligible) != 0 {
		t.Fatal("expired snapshot eligible for a new summary")
	}
	p.prune(expiration)
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expired snapshot remains: %v", err)
	}
}

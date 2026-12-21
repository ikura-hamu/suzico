package snapshot

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"suzico/internal/observer"
	"suzico/internal/workspace"
)

func TestRetention(t *testing.T) {
	cwd := t.TempDir()
	state := testStore(t, cwd, 3*time.Hour)
	at := time.Now().UTC()
	entry := saveFixture(t, state, at)
	other := filepath.Join(state.root.Name(), state.run, "notes.txt")
	writeTestFile(t, other, "keep")
	state.Prune(at.Add(3*time.Hour), []Entry{entry})
	assertSnapshot(t, state, entry, true)
	state.Prune(at.Add(3*time.Hour-time.Nanosecond), nil)
	assertSnapshot(t, state, entry, true)
	if err := state.StartRun(); err != nil {
		t.Fatal(err)
	}
	newer := saveFixture(t, state, at.Add(time.Hour))
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		path := filepath.Join(state.root.Name(), entry.path)
		if err := os.Chmod(path, 0500); err != nil {
			t.Fatal(err)
		}
		state.Prune(at.Add(3*time.Hour), nil)
		if err := os.Chmod(path, 0700); err != nil {
			t.Fatal(err)
		}
		assertSnapshot(t, state, entry, true)
	}
	state.Prune(at.Add(3*time.Hour), nil)
	assertSnapshot(t, state, entry, false)
	assertSnapshot(t, state, newer, true)
	if readTestFile(t, other) != "keep" {
		t.Fatal("unmanaged file changed")
	}
	state.retention = 0
	state.Prune(at.Add(24*time.Hour), nil)
	assertSnapshot(t, state, newer, true)
}

func testStore(t *testing.T, cwd string, retention time.Duration) *Store {
	t.Helper()
	dir := filepath.Join(cwd, workspace.Directory)
	if err := workspace.EnsureDir(dir); err != nil {
		t.Fatal(err)
	}
	state, err := Open(dir, retention)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = state.Close() })
	if err := state.StartRun(); err != nil {
		t.Fatal(err)
	}
	return state
}

func saveFixture(t *testing.T, state *Store, at time.Time) Entry {
	t.Helper()
	entry, err := state.Save(at, []observer.Result{{Name: "fixture", File: "fixture.txt", Text: "current work"}})
	if err != nil {
		t.Fatal(err)
	}
	return entry
}

func assertSnapshot(t *testing.T, state *Store, entry Entry, present bool) {
	t.Helper()
	_, err := state.root.Stat(filepath.Join(entry.path, "fixture.txt"))
	if (present && err != nil) || (!present && !errors.Is(err, fs.ErrNotExist)) {
		t.Fatalf("snapshot %s present=%v: %v", entry.path, present, err)
	}
}

func writeTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

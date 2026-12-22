package snapshot

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"suzico/internal/observer"
	"suzico/internal/workspace"

	"github.com/gofrs/flock"
)

const manifestFile = "manifest.json"
const snapshotTime = "20060102T150405.000000000Z"

type manifest struct {
	Version      int                   `json:"version"`
	ObservedAt   time.Time             `json:"observed_at"`
	Observations []manifestObservation `json:"observations"`
}

type manifestObservation struct {
	Name      string `json:"name"`
	File      string `json:"file"`
	Error     string `json:"error,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

type Entry struct {
	path       string
	ObservedAt time.Time
}

type Store struct {
	run       string
	root      *os.Root
	lock      *flock.Flock
	retention time.Duration
}

func Open(dir string, retention time.Duration) (*Store, error) {
	snapshots := filepath.Join(dir, workspace.Snapshots)
	if err := workspace.EnsureDir(snapshots); err != nil {
		return nil, err
	}
	lock := flock.New(filepath.Join(dir, workspace.Lock))
	locked, err := lock.TryLock()
	if err != nil {
		return nil, err
	}
	if !locked {
		return nil, fmt.Errorf("another suzico process is using %s", dir)
	}
	root, err := os.OpenRoot(snapshots)
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	return &Store{root: root, lock: lock, retention: retention}, nil
}

func (s *Store) Close() error { return errors.Join(s.root.Close(), s.lock.Close()) }

func (s *Store) StartRun() error {
	path, err := os.MkdirTemp(s.root.Name(), "run-")
	if err == nil {
		s.run = filepath.Base(path)
	}
	return err
}

func (s *Store) Save(at time.Time, results []observer.Result) (Entry, error) {
	if s.run == "" {
		return Entry{}, errors.New("snapshot run has not started")
	}
	at = at.UTC()
	tmp, err := os.MkdirTemp(filepath.Join(s.root.Name(), s.run), ".incoming-")
	if err != nil {
		return Entry{}, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	observations := make([]manifestObservation, 0, len(results))
	for _, result := range results {
		observations = append(observations, manifestObservation{Name: result.Name, File: result.File, Error: result.Error, Truncated: result.Truncated})
		if err := os.WriteFile(filepath.Join(tmp, result.File), []byte(result.Text), 0600); err != nil {
			return Entry{}, err
		}
	}
	data, err := json.MarshalIndent(manifest{Version: 1, ObservedAt: at, Observations: observations}, "", "  ")
	if err != nil {
		return Entry{}, err
	}
	if err := os.WriteFile(filepath.Join(tmp, manifestFile), data, 0600); err != nil {
		return Entry{}, err
	}
	id := at.Format(snapshotTime) + "-" + strings.TrimPrefix(filepath.Base(tmp), ".incoming-")
	path := filepath.Join(s.run, id)
	if err := os.Rename(tmp, filepath.Join(s.root.Name(), path)); err != nil {
		return Entry{}, err
	}
	return Entry{path: path, ObservedAt: at}, nil
}

func (s *Store) ManifestPath(entry Entry) string {
	return filepath.Join(s.root.Name(), entry.path, manifestFile)
}

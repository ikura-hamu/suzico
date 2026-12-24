package snapshot

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	runName      = regexp.MustCompile(`^run-[0-9]+$`)
	snapshotName = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}\.[0-9]{9}Z-[0-9]+$`)
)

func Expired(at, now time.Time, retention time.Duration) bool {
	return retention > 0 && !now.Before(at.Add(retention))
}

// Prune deletes expired snapshots, excluding entries currently used by a summarizer.
func (s *Store) Prune(now time.Time, retention time.Duration, inUse []Entry) {
	if retention == 0 {
		return
	}
	runs, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		log.Printf("list snapshot runs: %v", err)
		return
	}
	for _, run := range runs {
		if !run.IsDir() || !runName.MatchString(run.Name()) {
			continue
		}
		s.pruneRun(run.Name(), now, retention, inUse)
	}
}

func (s *Store) pruneRun(run string, now time.Time, retention time.Duration, inUse []Entry) {
	dirs, err := fs.ReadDir(s.root.FS(), run)
	if err != nil {
		log.Printf("list snapshots in %s: %v", run, err)
		return
	}
	for _, dir := range dirs {
		if !dir.IsDir() || !snapshotName.MatchString(dir.Name()) {
			continue
		}
		path := filepath.Join(run, dir.Name())
		if slices.ContainsFunc(inUse, func(entry Entry) bool { return entry.path == path }) {
			continue
		}
		if err := s.pruneSnapshot(path, dir.Name(), now, retention); err != nil {
			log.Printf("prune snapshot %s: %v", path, err)
		}
	}
	if run != s.run {
		// Remove atomically only when empty, including if a previous scan removed its last snapshot.
		_ = s.root.Remove(run)
	}
}

func (s *Store) pruneSnapshot(path, id string, now time.Time, retention time.Duration) error {
	marker := filepath.Join(path, manifestFile)
	info, err := s.root.Lstat(marker)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	data, err := s.root.ReadFile(marker)
	if err != nil {
		return err
	}
	var metadata manifest
	if json.Unmarshal(data, &metadata) != nil || metadata.Version != 1 || metadata.ObservedAt.IsZero() ||
		!strings.HasPrefix(id, metadata.ObservedAt.UTC().Format(snapshotTime)+"-") || !Expired(metadata.ObservedAt, now, retention) {
		return nil
	}
	entries, err := fs.ReadDir(s.root.FS(), filepath.ToSlash(path))
	if err != nil {
		return err
	}
	// Keep the manifest until the other files are gone so a failed cleanup can be retried.
	for _, entry := range entries {
		if entry.Name() != manifestFile {
			if err := s.root.RemoveAll(filepath.Join(path, entry.Name())); err != nil {
				return err
			}
		}
	}
	if err := s.root.Remove(marker); err != nil {
		return err
	}
	return s.root.Remove(path)
}

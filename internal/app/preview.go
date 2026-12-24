package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"suzico/internal/config"
	"suzico/internal/observer"
	"suzico/internal/snapshot"
	"suzico/internal/summarizer"
	"suzico/internal/workspace"
)

// Preview summarizes a single fresh observation in a temporary store.
func Preview(ctx context.Context, cfg config.Config, cwd string) (string, error) {
	at := time.Now()
	results := observer.Collect(ctx, observerOptions(cfg, filepath.Join(cwd, workspace.Directory)))
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !hasSuccessfulObservation(results) {
		return "", errors.New("preview: no observer collected a snapshot successfully")
	}

	dir, err := os.MkdirTemp("", "suzico-preview-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	store, err := snapshot.Open(dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = store.Close() }()
	if err := store.StartRun(); err != nil {
		return "", err
	}
	entry, err := store.Save(at, results)
	if err != nil {
		return "", fmt.Errorf("save preview snapshot: %w", err)
	}
	text, err := summarizer.Summarize(ctx, summarizerOptions(cfg, cwd, dir), []string{store.ManifestPath(entry)})
	if err != nil {
		return "", fmt.Errorf("summarize preview: %w", err)
	}
	return text, nil
}

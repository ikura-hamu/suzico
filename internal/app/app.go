package app

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"suzico/internal/config"
	"suzico/internal/observer"
	"suzico/internal/server"
	"suzico/internal/snapshot"
	"suzico/internal/summarizer"
	"suzico/internal/workspace"
)

func Run(parent context.Context, cfg config.Config, cwd, reloadPath string) error {
	dir := filepath.Join(cwd, workspace.Directory)
	jobs := filepath.Join(dir, workspace.Jobs)
	for _, path := range []string{dir, jobs} {
		if err := workspace.EnsureDir(path); err != nil {
			return err
		}
	}
	store, err := snapshot.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()
	listener, err := net.Listen("tcp", cfg.Server.Listen)
	if err != nil {
		return err
	}
	defer func() { _ = listener.Close() }()
	retention := cfg.Observer.Retention.Duration
	store.Prune(time.Now(), retention, nil)
	if err := store.StartRun(); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	settings := func() config.Config { return cfg }
	historyLimit := cfg.Summarizer.History
	if reloadPath != "" {
		settings = config.NewReloader(reloadPath, cwd, cfg).Current
		// Keep available entries so a larger history setting can take effect immediately.
		historyLimit = 0
	}
	display := server.NewDisplay()
	httpServer := server.New(display, func() string { return settings().Server.CSSFile })
	httpServer.BaseContext = func(net.Listener) context.Context { return ctx }
	serverDone := make(chan error, 1)
	pipe := pipeline{
		store:        store,
		display:      display,
		settings:     settings,
		cwd:          cwd,
		stateDir:     dir,
		jobsDir:      jobs,
		historyLimit: historyLimit,
		updates:      make(chan struct{}, 1),
	}
	var workers sync.WaitGroup
	workers.Go(func() { pipe.collect(ctx) })
	workers.Go(func() { pipe.summarize(ctx) })
	if retention > 0 || reloadPath != "" {
		workers.Go(func() { pipe.prunePeriodically(ctx) })
	}
	go func() { serverDone <- httpServer.Serve(listener) }()
	log.Printf("OBS browser source: http://%s/", listener.Addr())
	select {
	case <-ctx.Done():
	case err = <-serverDone:
	}
	cancel()
	shutdownCtx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	shutdownErr := httpServer.Shutdown(shutdownCtx)
	workers.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return errors.Join(err, shutdownErr)
}

func observerOptions(cfg config.Config, dir string) observer.Options {
	opts := observer.Options{
		Timeout: cfg.Observer.Timeout.Duration,
		Git: observer.GitOptions{
			Enabled: cfg.Observer.Git.Enabled, Dir: cfg.Observer.Git.Dir,
			IncludeDiff: cfg.Observer.Git.IncludeDiff, ExcludePaths: workspace.RuntimePaths(dir),
		},
		Commands: make([]observer.Command, 0, len(cfg.Observer.Commands)),
	}
	for _, command := range cfg.Observer.Commands {
		opts.Commands = append(opts.Commands, observer.Command{Name: command.Name, Args: command.Command, Dir: command.Dir})
	}
	return opts
}

func summarizerOptions(cfg config.Config, cwd, jobsDir string) summarizer.Options {
	return summarizer.Options{
		Command: cfg.Summarizer.Command, Prompt: cfg.Summarizer.Prompt,
		Timeout: cfg.Summarizer.Timeout.Duration, Dir: cwd, JobsDir: jobsDir,
		Markdown: cfg.Summarizer.Format == "markdown",
	}
}

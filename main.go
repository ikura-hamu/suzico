package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"

	"suzico/internal/app"
	"suzico/internal/config"
	"suzico/internal/workspace"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args[1:]); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if slices.Equal(args, []string{"init"}) {
		if err := config.Init(cwd); err != nil {
			return err
		}
		fmt.Printf("Edit %s and run suzico.\n", filepath.Join(workspace.Directory, workspace.ConfigFile))
		return nil
	}
	flags := flag.NewFlagSet("suzico", flag.ContinueOnError)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(flags.Output(), "Usage: suzico [-config path] | suzico init")
		flags.PrintDefaults()
	}
	defaultConfig := filepath.Join(workspace.Directory, workspace.ConfigFile)
	path := flags.String("config", defaultConfig, "TOML configuration file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q; see suzico -help", flags.Arg(0))
	}
	cfg, err := config.Load(workspace.Resolve(cwd, *path), cwd)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && *path == defaultConfig {
			return fmt.Errorf("%s not found; run suzico init", defaultConfig)
		}
		return fmt.Errorf("read %s: %w", *path, err)
	}
	return app.Run(ctx, cfg, cwd)
}

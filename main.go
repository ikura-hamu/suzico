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
	"strings"
	"syscall"
	"unicode"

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
	preview := len(args) > 0 && args[0] == "preview"
	name := "suzico"
	usage := "suzico [-config path] [--hot-reload] | suzico preview [-config path] | suzico init"
	if preview {
		args = args[1:]
		name = "suzico preview"
		usage = "suzico preview [-config path]"
	}
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(flags.Output(), "Usage:", usage)
		flags.PrintDefaults()
	}
	defaultConfig := filepath.Join(workspace.Directory, workspace.ConfigFile)
	path := flags.String("config", defaultConfig, "TOML configuration file")
	var hotReload bool
	if !preview {
		flags.BoolVar(&hotReload, "hot-reload", false, "Read configuration changes before the next update")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q; see %s -help", flags.Arg(0), name)
	}
	configPath := workspace.Resolve(cwd, *path)
	cfg, err := config.Load(configPath, cwd)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && *path == defaultConfig {
			return fmt.Errorf("%s not found; run suzico init", defaultConfig)
		}
		return fmt.Errorf("read %s: %w", *path, err)
	}
	if preview {
		text, err := app.Preview(ctx, cfg, cwd)
		if err != nil {
			return err
		}
		// Preserve line breaks while keeping agent output from sending terminal controls.
		text = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) && r != '\n' && r != '\t' {
				return -1
			}
			return r
		}, text)
		_, err = fmt.Println(text)
		return err
	}
	reloadPath := ""
	if hotReload {
		reloadPath = configPath
	}
	return app.Run(ctx, cfg, cwd, reloadPath)
}

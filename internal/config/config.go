package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"suzico/internal/workspace"

	"github.com/pelletier/go-toml/v2"
)

const defaultPrompt = "配信を見始めた人にも伝わるよう、今やっていることと直近の進展を短い日本語でまとめてください。"

type duration struct{ time.Duration }

func (d *duration) UnmarshalText(text []byte) error {
	value, err := time.ParseDuration(string(text))
	d.Duration = value
	return err
}

type commandObserver struct {
	Name    string   `toml:"name"`
	Command []string `toml:"command"`
	Dir     string   `toml:"dir"`
}

type Config struct {
	Server struct {
		Listen  string `toml:"listen"`
		CSSFile string `toml:"css_file"`
	} `toml:"server"`
	Observer struct {
		Interval  duration `toml:"interval"`
		Timeout   duration `toml:"timeout"`
		Retention duration `toml:"retention"`
		Git       struct {
			Enabled     bool   `toml:"enabled"`
			Dir         string `toml:"dir"`
			IncludeDiff bool   `toml:"include_diff"`
		} `toml:"git"`
		Commands []commandObserver `toml:"command"`
	} `toml:"observer"`
	Summarizer struct {
		Command []string `toml:"command"`
		Prompt  string   `toml:"prompt"`
		Format  string   `toml:"format"`
		History int      `toml:"history"`
		Timeout duration `toml:"timeout"`
	} `toml:"summarizer"`
}

var observerName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

func Load(path, cwd string) (Config, error) {
	var cfg Config
	cfg.Server.Listen = "127.0.0.1:8765"
	cfg.Observer.Interval.Duration = time.Minute
	cfg.Observer.Timeout.Duration = 10 * time.Second
	cfg.Observer.Retention.Duration = 3 * time.Hour
	cfg.Observer.Git.Enabled = true
	cfg.Observer.Git.IncludeDiff = true
	cfg.Summarizer.Prompt = defaultPrompt
	cfg.Summarizer.Format = "text"
	cfg.Summarizer.History = 5
	cfg.Summarizer.Timeout.Duration = 45 * time.Second

	file, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer func() { _ = file.Close() }()
	if err := toml.NewDecoder(file).DisallowUnknownFields().Decode(&cfg); err != nil {
		return cfg, err
	}
	if strings.TrimSpace(cfg.Server.Listen) == "" {
		return cfg, errors.New("server.listen must be set")
	}
	if cfg.Observer.Interval.Duration <= 0 || cfg.Observer.Timeout.Duration <= 0 || cfg.Summarizer.Timeout.Duration <= 0 {
		return cfg, errors.New("observer.interval, observer.timeout and summarizer.timeout must be positive durations")
	}
	if cfg.Observer.Retention.Duration < 0 {
		return cfg, errors.New("observer.retention must be zero or a positive duration")
	}
	if !validCommand(cfg.Summarizer.Command) || cfg.Summarizer.History < 1 {
		return cfg, errors.New("set summarizer.command to an executable and optional arguments, and summarizer.history to a positive count")
	}
	if cfg.Summarizer.Format != "text" && cfg.Summarizer.Format != "markdown" {
		return cfg, errors.New("summarizer.format must be text or markdown")
	}
	if !cfg.Observer.Git.Enabled && len(cfg.Observer.Commands) == 0 {
		return cfg, errors.New("enable Git or configure at least one command observer")
	}
	if css := cfg.Server.CSSFile; !filepath.IsAbs(css) && strings.Contains(css, "://") {
		u, err := url.Parse(css)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
			return cfg, errors.New("server.css_file must be a local path or an HTTP(S) URL without credentials")
		}
		cfg.Server.CSSFile = u.String()
	} else if css != "" {
		cfg.Server.CSSFile = workspace.Resolve(cwd, cfg.Server.CSSFile)
	}
	cfg.Observer.Git.Dir = workspace.Resolve(cwd, cfg.Observer.Git.Dir)
	seen := make(map[string]bool, len(cfg.Observer.Commands))
	for i := range cfg.Observer.Commands {
		observer := &cfg.Observer.Commands[i]
		key := strings.ToLower(observer.Name)
		if !observerName.MatchString(observer.Name) || seen[key] || !validCommand(observer.Command) {
			return cfg, fmt.Errorf("observer.command %q needs a unique name (letters, digits, hyphens, underscores) and an executable", observer.Name)
		}
		seen[key] = true
		observer.Dir = workspace.Resolve(cwd, observer.Dir)
	}
	return cfg, nil
}

func validCommand(args []string) bool {
	return len(args) > 0 && strings.TrimSpace(args[0]) != ""
}

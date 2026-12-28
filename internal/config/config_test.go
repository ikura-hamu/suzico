package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"suzico/internal/workspace"
)

func TestConfig(t *testing.T) {
	cwd := t.TempDir()
	if err := Init(cwd); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cwd, workspace.Directory, workspace.ConfigFile)
	if _, err := Load(path, cwd); err == nil {
		t.Fatal("template accepted without a summarizer executable")
	}
	source := `
[[observer.command]]
name = "build"
command = ["build"]
dir = "tools"

[summarizer]
command = ["summarize"]
`
	writeTestFile(t, path, source)
	if err := Init(cwd); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, path); got != source {
		t.Fatal("init changed existing config")
	}
	cfg, err := Load(path, cwd)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Observer.Retention.Duration != 3*time.Hour || cfg.Summarizer.History != 5 || !cfg.Observer.Git.IncludeDiff {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.Observer.Git.Dir != cwd || cfg.Observer.Commands[0].Dir != filepath.Join(cwd, "tools") {
		t.Fatal("observer paths not relative to the project")
	}
	if cfg.Server.CSSFile != "" {
		t.Fatalf("unexpected default CSS file: %q", cfg.Server.CSSFile)
	}
	writeTestFile(t, path, "[server]\ncss_file = '.suzico/style.css'\n"+source)
	if styled, err := Load(path, cwd); err != nil || styled.Server.CSSFile != filepath.Join(cwd, ".suzico", "style.css") {
		t.Fatalf("project-relative CSS file: %q, %v", styled.Server.CSSFile, err)
	}
	if cfg.Summarizer.Format != "text" {
		t.Fatalf("expected text format by default, got %q", cfg.Summarizer.Format)
	}
	writeTestFile(t, path, source+"format = 'markdown'\n")
	if cfg, err := Load(path, cwd); err != nil || cfg.Summarizer.Format != "markdown" {
		t.Fatalf("Markdown format: %q, %v", cfg.Summarizer.Format, err)
	}
	writeTestFile(t, path, source+"format = 'html'\n")
	if _, err := Load(path, cwd); err == nil {
		t.Fatal("arbitrary HTML format accepted")
	}
	writeTestFile(t, path, "[observer]\nretention = '0s'\n"+source)
	if cfg, err := Load(path, cwd); err != nil || cfg.Observer.Retention.Duration != 0 {
		t.Fatalf("disable retention: %v, %v", cfg.Observer.Retention, err)
	}
	writeTestFile(t, path, source+"unknown = true\n")
	if _, err := Load(path, cwd); err == nil {
		t.Fatal("unknown setting accepted")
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

func TestRemoteCSSConfig(t *testing.T) {
	cwd := t.TempDir()
	path := filepath.Join(cwd, "config.toml")
	load := func(value string) (Config, error) {
		t.Helper()
		writeTestFile(t, path, "[server]\ncss_file = '"+value+"'\n[summarizer]\ncommand = ['agent']\n")
		return Load(path, cwd)
	}
	for _, raw := range []string{"https://example.org/theme.css?v=1&lang=ja", "http://localhost:9000/style.css"} {
		cfg, err := load(raw)
		if err != nil || cfg.Server.CSSFile != raw {
			t.Errorf("CSS URL %q: got %q, %v", raw, cfg.Server.CSSFile, err)
		}
	}
	for _, raw := range []string{"https://", "http:///missing-host", "ftp://example.org/a.css", "https://user:pass@example.org/style.css"} {
		if _, err := load(raw); err == nil {
			t.Errorf("accepted invalid CSS URL %q", raw)
		}
	}
}

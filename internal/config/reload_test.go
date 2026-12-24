package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestReloaderKeepsLastValidConfig(t *testing.T) {
	cwd := t.TempDir()
	path := filepath.Join(cwd, "custom.toml")
	writeTestFile(t, path, `[summarizer]
command = ["agent", "--model", "first"]
prompt = "initial"
`)
	initial, err := Load(path, cwd)
	if err != nil {
		t.Fatal(err)
	}
	reloader := NewReloader(path, cwd, initial)
	writeTestFile(t, path, "[summarizer]\ncommand = [")
	if got := reloader.Current(); got.Summarizer.Prompt != "initial" || !slices.Equal(got.Summarizer.Command, initial.Summarizer.Command) {
		t.Fatalf("invalid TOML changed active settings: %+v", got.Summarizer)
	}
	writeTestFile(t, path+".tmp", `[server]
listen = "127.0.0.1:9876"
[observer]
retention = "0s"
[summarizer]
command = ["agent", "--model", "second"]
prompt = "updated"
format = "markdown"
`)
	if err := os.Rename(path+".tmp", path); err != nil {
		t.Fatal(err)
	}
	got := reloader.Current()
	if got.Summarizer.Prompt != "updated" || got.Summarizer.Format != "markdown" || !slices.Equal(got.Summarizer.Command, []string{"agent", "--model", "second"}) || got.Observer.Retention.Duration != 0 {
		t.Fatalf("valid edit was not applied: %+v", got)
	}
	if got.Server.Listen != initial.Server.Listen {
		t.Fatal("hot reload changed the startup listener")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got := reloader.Current(); got.Summarizer.Prompt != "updated" {
		t.Fatalf("missing configuration lost the latest valid edit: %q", got.Summarizer.Prompt)
	}
}

package summarizer

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSummarize(t *testing.T) {
	t.Setenv("SUZICO_TEST_AGENT", "1")
	cwd := t.TempDir()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{filepath.Join(cwd, "older.json"), filepath.Join(cwd, "newer.json")}
	for _, path := range paths {
		if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	opts := Options{
		Command: append([]string{binary, "-test.run=^TestAgentProcess$", "--", "{system_prompt_file}", "{system_prompt}"}, paths...),
		Prompt:  "本文\n**進展**", Dir: cwd, JobsDir: cwd, Timeout: 5 * time.Second, Markdown: true,
	}
	text, err := Summarize(t.Context(), opts, paths)
	if err != nil || text != opts.Prompt {
		t.Fatalf("summary %q: %v", text, err)
	}
}

func TestAgentProcess(t *testing.T) {
	if os.Getenv("SUZICO_TEST_AGENT") != "1" || len(os.Args) != 7 || os.Args[2] != "--" {
		return
	}
	file := os.Getenv("SUZICO_SYSTEM_PROMPT_FILE")
	system, err := os.ReadFile(file)
	if err != nil || os.Args[3] != file || os.Args[4] != string(system) || !strings.Contains(string(system), "Return the summary as Markdown.") {
		os.Exit(1)
	}
	_, history, ok := strings.Cut(string(system), "Snapshot manifests:\n")
	var paths []string
	if !ok || json.Unmarshal([]byte(history), &paths) != nil || len(paths) != 2 {
		os.Exit(2)
	}
	for i, path := range paths {
		if path != os.Args[i+5] {
			os.Exit(3)
		}
		if _, err := os.Stat(path); err != nil {
			os.Exit(4)
		}
	}
	_, _ = io.Copy(os.Stdout, os.Stdin)
	os.Exit(0)
}

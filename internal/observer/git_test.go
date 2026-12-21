package observer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"suzico/internal/workspace"
)

func TestGitObserver(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is unavailable")
	}
	cwd := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = cwd
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init")
	stateDir := filepath.Join(cwd, workspace.Directory)
	snapshots := filepath.Join(stateDir, workspace.Snapshots)
	if err := os.MkdirAll(snapshots, 0700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(snapshots, "fixture.txt"), "fixture")
	opts := GitOptions{Dir: cwd, IncludeDiff: true, ExcludePaths: workspace.RuntimePaths(stateDir)}
	file := filepath.Join(cwd, "work.txt")
	writeTestFile(t, file, "stage me\n")
	git("add", "work.txt")
	writeTestFile(t, file, "unstaged version\n")
	results := observeGit(t.Context(), opts, 5*time.Second)
	if len(results) != 4 {
		t.Fatalf("unexpected results: %+v", results)
	}
	for _, result := range results {
		if result.Error != "" {
			t.Fatalf("%s: %s", result.Name, result.Error)
		}
	}
	if !strings.Contains(results[0].Text, "AM work.txt") || strings.Contains(results[0].Text, workspace.Directory) ||
		!strings.Contains(results[2].Text, "+stage me") || !strings.Contains(results[3].Text, "+unstaged version") {
		t.Fatalf("incorrect Git data: %+v", results)
	}
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m", "First commit")
	opts.IncludeDiff = false
	results = observeGit(t.Context(), opts, 5*time.Second)
	if len(results) != 2 || !strings.Contains(results[1].Text, "First commit") {
		t.Fatalf("expected status and commit log: %+v", results)
	}
}

func writeTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

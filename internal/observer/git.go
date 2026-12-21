package observer

import (
	"context"
	"errors"
	"log"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"suzico/internal/process"
)

type GitOptions struct {
	Enabled      bool
	Dir          string
	IncludeDiff  bool
	ExcludePaths []string
}

func observeGit(ctx context.Context, opts GitOptions, timeout time.Duration) []Result {
	command := func(dir string, args ...string) process.Command {
		return process.Command{
			Args: append([]string{"git", "--no-pager", "--no-optional-locks", "-c", "core.quotePath=false"}, args...),
			Dir:  dir, Env: []string{"GIT_TERMINAL_PROMPT=0"}, Timeout: timeout, OutputLimit: observationLimit,
		}
	}
	rootOutput, err := process.Run(ctx, command(opts.Dir, "rev-parse", "--show-toplevel"))
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("Git repository: %v %q", err, rootOutput.Stderr)
		}
		return []Result{{Name: "git", File: "git.txt", Error: err.Error()}}
	}
	root := strings.TrimRight(rootOutput.Stdout, "\r\n")
	paths := gitPathspec(root, opts.ExcludePaths)
	status := append([]string{"status", "--porcelain=v1", "--branch", "--untracked-files=normal", "--"}, paths...)
	results := []Result{capture(ctx, "git-status", "git-status.txt", command(root, status...))}
	headCommand := command(root, "rev-parse", "--verify", "--quiet", "HEAD")
	headCommand.OutputLimit = 1024
	_, headErr := process.Run(ctx, headCommand)
	var exit *exec.ExitError
	if errors.As(headErr, &exit) && exit.ExitCode() == 1 {
		results = append(results, Result{Name: "git-log", File: "git-log.txt"})
	} else {
		results = append(results, capture(ctx, "git-log", "git-log.txt", command(root, "log", "-5", "--format=%h %s", "--")))
	}
	if opts.IncludeDiff {
		for _, diff := range []struct{ name, flag string }{{"git-staged", "--cached"}, {"git-unstaged", ""}} {
			args := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-color"}
			if diff.flag != "" {
				args = append(args, diff.flag)
			}
			args = append(append(args, "--"), paths...)
			results = append(results, capture(ctx, diff.name, diff.name+".diff", command(root, args...)))
		}
	}
	return results
}

func gitPathspec(root string, excluded []string) []string {
	paths := []string{"."}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return paths
	}
	for _, path := range excluded {
		dir, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err != nil {
			continue
		}
		relative, err := filepath.Rel(resolvedRoot, filepath.Join(dir, filepath.Base(path)))
		if err == nil && filepath.IsLocal(relative) && relative != "." {
			paths = append(paths, ":(top,exclude,literal)"+filepath.ToSlash(relative))
		}
	}
	return paths
}

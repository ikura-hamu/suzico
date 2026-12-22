package summarizer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"suzico/internal/process"
)

const outputLimit = 8 * 1024

type Options struct {
	Command  []string
	Prompt   string
	Dir      string
	JobsDir  string
	Timeout  time.Duration
	Markdown bool
}

func Summarize(ctx context.Context, opts Options, manifests []string) (string, error) {
	systemPrompt := buildPrompt(manifests, opts.Markdown)
	job, err := os.MkdirTemp(opts.JobsDir, "summary-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(job) }()
	systemPath := filepath.Join(job, "system.txt")
	if err := os.WriteFile(systemPath, []byte(systemPrompt), 0600); err != nil {
		return "", err
	}
	argv := slices.Clone(opts.Command)
	for i := 1; i < len(argv); i++ {
		switch argv[i] {
		case "{system_prompt_file}":
			argv[i] = systemPath
		case "{system_prompt}":
			argv[i] = systemPrompt
		}
	}
	output, err := process.Run(ctx, process.Command{
		Args: argv, Dir: opts.Dir, Timeout: opts.Timeout,
		Stdin: strings.NewReader(opts.Prompt), Env: []string{"SUZICO_SYSTEM_PROMPT_FILE=" + systemPath},
		OutputLimit: outputLimit,
	})
	if err != nil {
		return "", fmt.Errorf("%w %q", err, output.Stderr)
	}
	text := strings.TrimSpace(output.Stdout)
	if text == "" || output.Truncated {
		return "", errors.New("expected a nonempty summary of at most 8 KiB on stdout")
	}
	return text, nil
}

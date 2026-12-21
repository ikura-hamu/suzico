package process

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"suzico/internal/workspace"
)

type Command struct {
	Args        []string
	Dir         string
	Stdin       io.Reader
	Env         []string
	Timeout     time.Duration
	OutputLimit int
}

type Output struct {
	Stdout    string
	Stderr    string
	Truncated bool
}

// Run captures bounded output even when the process fails or is cancelled.
func Run(ctx context.Context, spec Command) (Output, error) {
	ctx, cancel := context.WithTimeout(ctx, spec.Timeout)
	defer cancel()
	executable := spec.Args[0]
	if strings.ContainsRune(executable, '/') || filepath.VolumeName(executable) != "" || strings.ContainsRune(executable, filepath.Separator) {
		executable = workspace.Resolve(spec.Dir, executable)
	}
	cmd := exec.CommandContext(ctx, executable, spec.Args[1:]...)
	cmd.Dir = spec.Dir
	cmd.Stdin = spec.Stdin
	cmd.WaitDelay = time.Second
	if spec.Env != nil {
		cmd.Env = append(cmd.Environ(), spec.Env...)
	}
	stdout, stderr := cappedOutput{limit: spec.OutputLimit}, cappedOutput{limit: 4096}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return Output{Stdout: stdout.text(), Stderr: strings.TrimSpace(stderr.text()), Truncated: stdout.truncated}, err
}

type cappedOutput struct {
	buffer    bytes.Buffer
	limit     int
	truncated bool
}

func (b *cappedOutput) Write(p []byte) (int, error) {
	remaining := b.limit - b.buffer.Len()
	if len(p) > remaining {
		b.truncated = true
	}
	_, _ = b.buffer.Write(p[:min(len(p), remaining)])
	return len(p), nil
}

func (b *cappedOutput) text() string {
	return strings.ToValidUTF8(b.buffer.String(), "")
}

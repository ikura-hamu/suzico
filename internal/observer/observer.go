package observer

import (
	"context"
	"log"
	"sync"
	"time"

	"suzico/internal/process"
)

const observationLimit = 64 * 1024

type Options struct {
	Timeout  time.Duration
	Git      GitOptions
	Commands []Command
}

type Command struct {
	Name string
	Args []string
	Dir  string
}

type Result struct {
	Name      string
	File      string
	Error     string
	Truncated bool
	Text      string
}

func Collect(ctx context.Context, opts Options) []Result {
	groups := make([][]Result, 1+len(opts.Commands))
	var wg sync.WaitGroup
	if opts.Git.Enabled {
		wg.Go(func() { groups[0] = observeGit(ctx, opts.Git, opts.Timeout) })
	}
	for i, observer := range opts.Commands {
		wg.Go(func() {
			name := "command-" + observer.Name
			command := process.Command{Args: observer.Args, Dir: observer.Dir, Timeout: opts.Timeout, OutputLimit: observationLimit}
			groups[i+1] = []Result{capture(ctx, name, name+".txt", command)}
		})
	}
	wg.Wait()
	var results []Result
	for _, group := range groups {
		results = append(results, group...)
	}
	return results
}

func capture(ctx context.Context, name, file string, command process.Command) Result {
	output, err := process.Run(ctx, command)
	result := Result{Name: name, File: file, Truncated: output.Truncated, Text: output.Stdout}
	if err != nil {
		result.Error = err.Error()
		if ctx.Err() == nil {
			log.Printf("observer %s: %v %q", name, err, output.Stderr)
		}
	}
	return result
}

package process

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

const testOutputLimit = 64 * 1024

func TestRun(t *testing.T) {
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	command := Command{
		Args: []string{binary, "-test.run=^TestCommandProcess$", "--", "large"},
		Dir:  t.TempDir(), Env: []string{"SUZICO_TEST_COMMAND=1"},
		Timeout: 5 * time.Second, OutputLimit: testOutputLimit,
	}
	output, err := Run(t.Context(), command)
	if err != nil || !output.Truncated || len(output.Stdout) != testOutputLimit {
		t.Fatalf("stdout cap was not applied: %v, %v, %d", err, output.Truncated, len(output.Stdout))
	}
	command.Args[3] = "slow"
	command.Timeout = 40 * time.Millisecond
	if _, err := Run(t.Context(), command); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected timeout, got %v", err)
	}
}

func TestCommandProcess(t *testing.T) {
	if os.Getenv("SUZICO_TEST_COMMAND") != "1" || len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	switch os.Args[3] {
	case "slow":
		time.Sleep(10 * time.Second)
	case "large":
		fmt.Print(strings.Repeat("A", 2*testOutputLimit))
	}
	os.Exit(0)
}

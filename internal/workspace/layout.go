package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	Directory  = ".suzico"
	ConfigFile = "config.toml"
	Snapshots  = "snapshots"
	Jobs       = "jobs"
	Lock       = "run.lock"
)

func RuntimePaths(dir string) []string {
	return []string{filepath.Join(dir, Snapshots), filepath.Join(dir, Jobs), filepath.Join(dir, Lock)}
}

func Resolve(cwd, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(cwd, path)
}

func EnsureDir(path string) error {
	if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected a directory at %s", path)
	}
	return nil
}

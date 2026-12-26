package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"suzico/internal/workspace"
)

const (
	starterConfig = `[server]
# css_file = ".suzico/style.css" # Local path or HTTP(S) URL.

[summarizer]
# Set the executable and its arguments, for example ["./summarize"]
command = []
# prompt = "今やっていることと直近の進展を短い日本語で伝えてください。"
# format = "markdown" # Use Markdown formatting in the browser.
`
	ignoreRuntime = "/" + workspace.Snapshots + "/\n/" + workspace.Jobs + "/\n/" + workspace.Lock + "\n"
)

func Init(cwd string) error {
	dir := filepath.Join(cwd, workspace.Directory)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	for _, entry := range []struct{ name, content string }{
		{workspace.ConfigFile, starterConfig}, {".gitignore", ignoreRuntime},
	} {
		path := filepath.Join(dir, entry.name)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		_, writeErr := file.WriteString(entry.content)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return err
		}
	}
	return nil
}

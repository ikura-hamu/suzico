package config

import (
	"log"
	"sync"
)

type Reloader struct {
	path string
	cwd  string

	mu              sync.Mutex
	current         Config
	lastError       string
	requestedListen string
}

func NewReloader(path, cwd string, initial Config) *Reloader {
	return &Reloader{path: path, cwd: cwd, current: initial, requestedListen: initial.Server.Listen}
}

// Current reads a fresh configuration and falls back to the last valid one on failure.
// Callers use the returned configuration as a read-only snapshot for one operation.
func (r *Reloader) Current() Config {
	r.mu.Lock()
	defer r.mu.Unlock()

	next, err := Load(r.path, r.cwd)
	if err != nil {
		if message := err.Error(); message != r.lastError {
			log.Printf("reload %s: %v (keeping the last valid configuration)", r.path, err)
			r.lastError = message
		}
		return r.current
	}
	r.lastError = ""
	if next.Server.Listen != r.requestedListen && next.Server.Listen != r.current.Server.Listen {
		log.Printf("server.listen takes effect after restarting suzico")
	}
	r.requestedListen = next.Server.Listen
	next.Server.Listen = r.current.Server.Listen
	r.current = next
	return next
}

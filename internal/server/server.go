package server

import (
	"embed"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed web/index.html web/overlay.css web/overlay.js
var web embed.FS

const writeTimeout = 5 * time.Second

func New(display *Display, cssFile func() string) *http.Server {
	return &http.Server{
		Handler:           handler(display, cssFile),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       60 * time.Second,
	}
}

func handler(display *Display, cssFile func() string) http.Handler {
	mux := http.NewServeMux()
	for _, asset := range []struct{ pattern, name, mime string }{
		{"GET /{$}", "web/index.html", "text/html; charset=utf-8"},
		{"GET /overlay.css", "web/overlay.css", "text/css; charset=utf-8"},
		{"GET /overlay.js", "web/overlay.js", "text/javascript; charset=utf-8"},
	} {
		data, err := web.ReadFile(asset.name)
		if err != nil {
			panic(err)
		}
		mux.HandleFunc(asset.pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", asset.mime)
			_, _ = w.Write(data)
		})
	}
	mux.HandleFunc("GET /custom.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		if cssFile == nil {
			return
		}
		path := cssFile()
		if path == "" {
			return
		}
		if strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://") {
			data, err := fetchCSS(r.Context(), path)
			if err != nil {
				log.Printf("server.css_file: %v", err)
				http.Error(w, "stylesheet unavailable", http.StatusBadGateway)
				return
			}
			_, _ = w.Write(data)
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("server.css_file: %v", err)
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	})
	mux.HandleFunc("GET /api/summary", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		value, _ := display.current()
		_ = json.NewEncoder(w).Encode(value)
	})
	mux.HandleFunc("GET /api/summary/events", func(w http.ResponseWriter, r *http.Request) {
		streamSummary(w, r, display)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// OBS applies browser-source custom CSS by adding an inline style element.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; style-src-elem 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'")
		mux.ServeHTTP(w, r)
	})
}

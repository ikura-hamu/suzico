package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func streamSummary(w http.ResponseWriter, r *http.Request, display *Display) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	if r.Method == http.MethodHead {
		return
	}
	response := http.NewResponseController(w)
	send := func(message string) error {
		if err := response.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
			return err
		}
		if _, err := io.WriteString(w, message); err != nil {
			return err
		}
		if err := response.Flush(); err != nil {
			return err
		}
		return response.SetWriteDeadline(time.Time{})
	}
	sendSummary := func(value summary) error {
		data, err := json.Marshal(value)
		if err != nil {
			return err
		}
		return send(fmt.Sprintf("data: %s\n\n", data))
	}
	value, changed := display.current()
	if err := sendSummary(value); err != nil {
		return
	}
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-changed:
			value, changed = display.current()
			if err := sendSummary(value); err != nil {
				return
			}
		case <-heartbeat.C:
			if err := send(": keep-alive\n\n"); err != nil {
				return
			}
		}
	}
}

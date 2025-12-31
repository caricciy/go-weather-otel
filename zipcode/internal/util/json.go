package util

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// SendJSON writes JSON response to http.ResponseWriter
func SendJSON(w http.ResponseWriter, resp any, status int) {
	w.Header().Set("Content-Type", "application/json")

	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("Failed to marshal response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	_, _ = w.Write(data)
}

package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Handler groups HTTP handlers and their shared dependencies.
type Handler struct {
	version string
}

func NewHandler(version string) *Handler {
	return &Handler{version: version}
}

type healthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

// Health reports that the process is up. Used by curl now, K8s probes later.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:  "ok",
		Service: "rafter",
		Version: h.version,
	})
}

// writeJSON writes a JSON body with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

package api

import (
	"net/http"

	"github.com/dxhxm/rafter/internal/release"
)

// NewRouter wires routes and middleware together.
func NewRouter(version string, releases *release.Service) http.Handler {
	h := NewHandler(version, releases)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /api/v1/releases", h.CreateRelease)

	// Day 03: GET /api/v1/releases/{id}, GET /api/v1/releases, GET /api/v1/policies

	return recoverPanic(logging(mux))
}

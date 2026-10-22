package api

import "net/http"

// NewRouter wires routes and middleware together.
func NewRouter(version string) http.Handler {
	h := NewHandler(version)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)

	// Later days: POST /api/v1/releases, GET /api/v1/releases/{id}, etc.

	return recoverPanic(logging(mux))
}

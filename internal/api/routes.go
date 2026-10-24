package api

import (
	"net/http"

	"github.com/dxhxm/rafter/internal/policy"
	"github.com/dxhxm/rafter/internal/release"
)

// NewRouter wires routes and middleware together.
func NewRouter(version string, releases *release.Service, pol policy.Policy) http.Handler {
	h := NewHandler(version, releases, pol)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /api/v1/releases", h.CreateRelease)
	mux.HandleFunc("GET /api/v1/releases", h.ListReleases)
	mux.HandleFunc("GET /api/v1/releases/{id}", h.GetRelease)
	mux.HandleFunc("GET /api/v1/policies", h.GetPolicy)

	return recoverPanic(logging(mux))
}

package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/dxhxm/rafter/internal/release"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type listResponse struct {
	Count    int              `json:"count"`
	Releases []release.Record `json:"releases"`
}

// GetRelease handles GET /api/v1/releases/{id}.
func (h *Handler) GetRelease(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	rec, err := h.releases.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, release.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "release not found"})
			return
		}
		slog.Error("get release failed", "id", id, "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

// ListReleases handles GET /api/v1/releases?limit=N (newest first).
func (h *Handler) ListReleases(w http.ResponseWriter, r *http.Request) {
	limit := defaultListLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxListLimit {
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Error:   "invalid request",
				Details: []string{fmt.Sprintf("limit must be a number between 1 and %d", maxListLimit)},
			})
			return
		}
		limit = n
	}

	recs, err := h.releases.List(r.Context(), limit)
	if err != nil {
		slog.Error("list releases failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, listResponse{Count: len(recs), Releases: recs})
}

// GetPolicy handles GET /api/v1/policies: the policy Rafter is enforcing.
func (h *Handler) GetPolicy(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.pol)
}

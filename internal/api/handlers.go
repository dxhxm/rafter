package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/dxhxm/rafter/internal/policy"
	"github.com/dxhxm/rafter/internal/release"
)

// maxBodyBytes limits request size so a client cannot send huge payloads.
const maxBodyBytes = 1 << 20 // 1 MiB

type Handler struct {
	version  string
	releases *release.Service
	pol      policy.Policy
}

func NewHandler(version string, releases *release.Service, pol policy.Policy) *Handler {
	return &Handler{version: version, releases: releases, pol: pol}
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

// errorResponse is the shape of every error body.
type errorResponse struct {
	Error   string   `json:"error"`
	Details []string `json:"details,omitempty"`
}

// CreateRelease handles POST /api/v1/releases.
// A FAIL decision is still a successful request: it returns 201.
func (h *Handler) CreateRelease(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // typos like "chekcs" become a 400, not a silent miss

	var req release.Request
	if err := dec.Decode(&req); err != nil {
		writeDecodeError(w, err)
		return
	}
	// Reject trailing data after the JSON object.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "request body must contain a single JSON object"})
		return
	}

	rec, err := h.releases.Submit(r.Context(), req)
	if err != nil {
		var ve *release.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request", Details: ve.Problems})
			return
		}
		slog.Error("submit release failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	writeJSON(w, http.StatusCreated, rec)
}

// writeDecodeError maps JSON decoding problems to clear 4xx responses.
func writeDecodeError(w http.ResponseWriter, err error) {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var maxErr *http.MaxBytesError

	switch {
	case errors.As(err, &maxErr):
		writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{Error: "request body too large"})
	case errors.Is(err, io.EOF):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "request body is empty"})
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "malformed JSON"})
	case errors.As(err, &typeErr):
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error:   "invalid request",
			Details: []string{"field " + typeErr.Field + " has the wrong type"},
		})
	default:
		// Includes unknown fields. The message names the field and is safe to return.
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid request", Details: []string{err.Error()}})
	}
}

// writeJSON writes a JSON body with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

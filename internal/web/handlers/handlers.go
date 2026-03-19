package handlers

import "magi/internal/web/job"

// Handler holds dependencies shared across all HTTP handlers.
type Handler struct {
	store *job.Store
}

// New creates a Handler backed by the given job store.
func New(store *job.Store) *Handler {
	return &Handler{store: store}
}

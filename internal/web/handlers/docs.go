package handlers

import (
	"net/http"
	"os"
	"path/filepath"
)

// OpenAPISpec handles GET /openapi.yaml.
// It serves the OpenAPI 3.0 specification from api/schemas/openapi.yaml.
func (h *Handler) OpenAPISpec(w http.ResponseWriter, r *http.Request) {
	// Resolve relative to the working directory (typically the repo root).
	specPath := filepath.Join("api", "schemas", "openapi.yaml")
	data, err := os.ReadFile(specPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "openapi spec not available")
		return
	}
	w.Header().Set("Content-Type", "application/yaml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

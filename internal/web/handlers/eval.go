package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"magi/internal/web/job"
	"magi/internal/web/models"
	"magi/pkg/core"
)

// CreateEvaluation handles POST /api/v1/evaluations.
// It accepts a JSON request body, validates it, starts an async evaluation job,
// and returns 202 Accepted with the job ID.
func (h *Handler) CreateEvaluation(w http.ResponseWriter, r *http.Request) {
	var req models.EvaluationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	if req.Topic == "" {
		writeError(w, http.StatusBadRequest, "topic is required")
		return
	}
	if len(req.Agents) < 2 {
		writeError(w, http.StatusBadRequest, "at least 2 agents are required")
		return
	}

	coreReq := toCoreRequest(req)
	j := h.store.Create(r.Context(), coreReq)

	writeJSON(w, http.StatusAccepted, jobToResponse(j.Snapshot()))
}

// GetEvaluation handles GET /api/v1/evaluations/{id}.
func (h *Handler) GetEvaluation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	j, ok := h.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "evaluation not found")
		return
	}
	writeJSON(w, http.StatusOK, jobToResponse(j.Snapshot()))
}

// CancelEvaluation handles DELETE /api/v1/evaluations/{id}.
func (h *Handler) CancelEvaluation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !h.store.Cancel(id) {
		writeError(w, http.StatusNotFound, "evaluation not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// jobResponse is the JSON shape returned for evaluation jobs.
type jobResponse struct {
	ID        string                  `json:"id"`
	Status    string                  `json:"status"`
	CreatedAt time.Time               `json:"created_at"`
	Result    *core.EvaluationResult  `json:"result,omitempty"`
	Error     string                  `json:"error,omitempty"`
}

func jobToResponse(snap job.Job) jobResponse {
	return jobResponse{
		ID:        snap.ID,
		Status:    string(snap.Status),
		CreatedAt: snap.CreatedAt,
		Result:    snap.Result,
		Error:     snap.Error,
	}
}

// toCoreRequest converts an HTTP request model to a core.EvaluationRequest.
func toCoreRequest(req models.EvaluationRequest) core.EvaluationRequest {
	agents := make([]core.AgentConfig, len(req.Agents))
	for i, a := range req.Agents {
		agents[i] = core.AgentConfig{
			Name:         a.Name,
			Provider:     a.Provider,
			Model:        a.Model,
			SystemPrompt: a.SystemPrompt,
			Temperature:  a.Temperature,
		}
	}

	threshold := req.ConsensusThreshold
	if threshold == 0 {
		threshold = 0.85
	}

	timeout := time.Duration(req.TimeoutSeconds) * time.Second
	if timeout == 0 {
		timeout = 60 * time.Second
	}

	return core.EvaluationRequest{
		Topic:               req.Topic,
		Agents:              agents,
		ConsensusStrategy:   req.ConsensusStrategy,
		ConsensusThreshold:  threshold,
		MaxDiscussionRounds: req.MaxDiscussionRounds,
		Timeout:             timeout,
	}
}

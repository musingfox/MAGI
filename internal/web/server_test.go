package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/internal/web/handlers"
	"magi/internal/web/job"
	"magi/internal/web/middleware"
	"magi/internal/web/models"
	"magi/pkg/core"
)

// mockOrchestrator is a test double for core.Orchestrator.
type mockOrchestrator struct {
	result *core.EvaluationResult
	err    error
	delay  time.Duration
}

func (m *mockOrchestrator) Evaluate(ctx context.Context, req core.EvaluationRequest) (*core.EvaluationResult, error) {
	if m.delay > 0 {
		select {
		case <-time.After(m.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return m.result, m.err
}

func (m *mockOrchestrator) GetStatus(id string) (*core.EvaluationStatus, error) {
	return nil, nil
}

func (m *mockOrchestrator) Cancel(id string) error {
	return nil
}

// newTestMux builds an http.ServeMux with all routes wired to a mock orchestrator.
func newTestMux(orch core.Orchestrator) http.Handler {
	store := job.NewStore(orch)
	h := handlers.New(store)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", h.Health)
	mux.HandleFunc("POST /api/v1/evaluations", h.CreateEvaluation)
	mux.HandleFunc("GET /api/v1/evaluations/{id}", h.GetEvaluation)
	mux.HandleFunc("DELETE /api/v1/evaluations/{id}", h.CancelEvaluation)
	mux.HandleFunc("GET /api/v1/evaluations/{id}/ws", h.StreamEvaluation)

	return middleware.RequestLogger(mux)
}

func TestHealth(t *testing.T) {
	srv := newTestMux(&mockOrchestrator{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	srv.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var body map[string]string
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Equal(t, "ok", body["status"])
}

func TestCreateEvaluation_Success(t *testing.T) {
	orch := &mockOrchestrator{
		result: &core.EvaluationResult{
			ID:     "eval-123",
			Topic:  "test topic",
			Status: core.StatusConsensus,
		},
	}
	srv := newTestMux(orch)

	reqBody, _ := json.Marshal(models.EvaluationRequest{
		Topic: "Should we adopt microservices?",
		Agents: []models.AgentConfig{
			{Name: "Alpha", Provider: "openai", Model: "gpt-4o"},
			{Name: "Beta", Provider: "anthropic", Model: "claude-3"},
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/evaluations", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.ServeHTTP(w, req)

	assert.Equal(t, http.StatusAccepted, w.Code)

	var body map[string]any
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.NotEmpty(t, body["id"])
	assert.Equal(t, "pending", body["status"])
}

func TestCreateEvaluation_MissingTopic(t *testing.T) {
	srv := newTestMux(&mockOrchestrator{})

	reqBody := `{"agents": [{"name":"A","provider":"openai","model":"gpt-4o"},{"name":"B","provider":"openai","model":"gpt-4o"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/evaluations", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateEvaluation_TooFewAgents(t *testing.T) {
	srv := newTestMux(&mockOrchestrator{})

	reqBody := `{"topic":"test","agents":[{"name":"A","provider":"openai","model":"gpt-4o"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/evaluations", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetEvaluation_NotFound(t *testing.T) {
	srv := newTestMux(&mockOrchestrator{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/evaluations/nonexistent", nil)
	w := httptest.NewRecorder()

	srv.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetEvaluation_EventuallyComplete(t *testing.T) {
	orch := &mockOrchestrator{
		result: &core.EvaluationResult{
			ID:     "eval-done",
			Status: core.StatusConsensus,
		},
		delay: 50 * time.Millisecond,
	}
	srv := newTestMux(orch)

	// Create evaluation
	reqBody := `{"topic":"t","agents":[{"name":"A","provider":"openai","model":"gpt-4o"},{"name":"B","provider":"anthropic","model":"claude-3"}]}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/evaluations", strings.NewReader(reqBody))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	srv.ServeHTTP(createW, createReq)

	require.Equal(t, http.StatusAccepted, createW.Code)

	var createBody map[string]any
	require.NoError(t, json.NewDecoder(createW.Body).Decode(&createBody))
	id := createBody["id"].(string)

	// Poll until complete
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		getReq := httptest.NewRequest(http.MethodGet, "/api/v1/evaluations/"+id, nil)
		getW := httptest.NewRecorder()
		srv.ServeHTTP(getW, getReq)

		require.Equal(t, http.StatusOK, getW.Code)
		var body map[string]any
		require.NoError(t, json.NewDecoder(getW.Body).Decode(&body))

		if body["status"] != "pending" && body["status"] != "running" {
			assert.Equal(t, "consensus_reached", body["status"])
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("evaluation did not complete in time")
}

func TestCancelEvaluation(t *testing.T) {
	orch := &mockOrchestrator{
		result: &core.EvaluationResult{Status: core.StatusConsensus},
		delay:  5 * time.Second, // long enough to cancel
	}
	srv := newTestMux(orch)

	// Create
	reqBody := `{"topic":"t","agents":[{"name":"A","provider":"openai","model":"gpt-4o"},{"name":"B","provider":"anthropic","model":"claude-3"}]}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/evaluations", strings.NewReader(reqBody))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	srv.ServeHTTP(createW, createReq)

	var createBody map[string]any
	require.NoError(t, json.NewDecoder(createW.Body).Decode(&createBody))
	id := createBody["id"].(string)

	// Cancel
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/evaluations/"+id, nil)
	delW := httptest.NewRecorder()
	srv.ServeHTTP(delW, delReq)

	assert.Equal(t, http.StatusNoContent, delW.Code)
}

func TestCORSMiddleware(t *testing.T) {
	srv := middleware.CORS(newTestMux(&mockOrchestrator{}))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/health", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()

	srv.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
}

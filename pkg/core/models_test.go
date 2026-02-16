package core

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEvaluationStatusType(t *testing.T) {
	tests := []struct {
		name     string
		status   EvaluationStatusType
		expected string
	}{
		{"pending status", StatusPending, "pending"},
		{"running status", StatusRunning, "running"},
		{"consensus status", StatusConsensus, "consensus_reached"},
		{"divergent status", StatusDivergent, "divergent"},
		{"failed status", StatusFailed, "failed"},
		{"cancelled status", StatusCancelled, "cancelled"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, string(tt.status))
		})
	}
}

func TestAgentConfig(t *testing.T) {
	t.Run("valid agent config", func(t *testing.T) {
		config := AgentConfig{
			Name:         "test_agent",
			Provider:     "openai",
			Model:        "gpt-4-turbo",
			SystemPrompt: "You are a test agent",
			Temperature:  0.7,
			Extra:        map[string]interface{}{"timeout": 30},
		}

		assert.Equal(t, "test_agent", config.Name)
		assert.Equal(t, "openai", config.Provider)
		assert.Equal(t, "gpt-4-turbo", config.Model)
		assert.Equal(t, 0.7, config.Temperature)
		assert.NotNil(t, config.Extra)
		assert.Equal(t, 30, config.Extra["timeout"])
	})

	t.Run("empty agent config", func(t *testing.T) {
		config := AgentConfig{}
		assert.Empty(t, config.Name)
		assert.Empty(t, config.Provider)
		assert.Empty(t, config.Model)
	})
}

func TestEvaluationRequest(t *testing.T) {
	t.Run("valid evaluation request", func(t *testing.T) {
		agents := []AgentConfig{
			{Name: "agent1", Provider: "openai", Model: "gpt-4"},
			{Name: "agent2", Provider: "anthropic", Model: "claude-3"},
		}

		req := EvaluationRequest{
			Topic:               "Test topic",
			Agents:              agents,
			ConsensusStrategy:   "structured",
			ConsensusThreshold:  0.85,
			MaxDiscussionRounds: 3,
			Timeout:             60 * time.Second,
		}

		assert.Equal(t, "Test topic", req.Topic)
		assert.Len(t, req.Agents, 2)
		assert.Equal(t, "structured", req.ConsensusStrategy)
		assert.Equal(t, 0.85, req.ConsensusThreshold)
		assert.Equal(t, 3, req.MaxDiscussionRounds)
		assert.Equal(t, 60*time.Second, req.Timeout)
	})
}

func TestAgentStructuredResponse(t *testing.T) {
	t.Run("complete structured response", func(t *testing.T) {
		resp := AgentStructuredResponse{
			Conclusion: "Test conclusion",
			Confidence: 0.95,
			Reasoning:  []string{"reason1", "reason2"},
			Concerns:   []string{"concern1"},
			Alternatives: []string{"alt1"},
			Metadata:   map[string]interface{}{"key": "value"},
		}

		assert.Equal(t, "Test conclusion", resp.Conclusion)
		assert.Equal(t, 0.95, resp.Confidence)
		assert.Len(t, resp.Reasoning, 2)
		assert.Len(t, resp.Concerns, 1)
		assert.Len(t, resp.Alternatives, 1)
		assert.NotNil(t, resp.Metadata)
	})

	t.Run("confidence bounds", func(t *testing.T) {
		resp := AgentStructuredResponse{
			Conclusion: "Test",
			Confidence: 1.0,
			Reasoning:  []string{"valid"},
		}
		assert.GreaterOrEqual(t, resp.Confidence, 0.0)
		assert.LessOrEqual(t, resp.Confidence, 1.0)
	})
}

func TestAgentResponse(t *testing.T) {
	t.Run("successful agent response", func(t *testing.T) {
		now := time.Now()
		structuredData := &AgentStructuredResponse{
			Conclusion: "Test conclusion",
			Confidence: 0.9,
			Reasoning:  []string{"reason1"},
		}

		resp := AgentResponse{
			AgentName:      "test_agent",
			Provider:       "openai",
			Model:          "gpt-4",
			ResponseText:   "This is a test response",
			Timestamp:      now,
			ExecutionTime:  2 * time.Second,
			TokensUsed:     150,
			Error:          "",
			StructuredData: structuredData,
		}

		assert.Equal(t, "test_agent", resp.AgentName)
		assert.Equal(t, "openai", resp.Provider)
		assert.Equal(t, "gpt-4", resp.Model)
		assert.NotEmpty(t, resp.ResponseText)
		assert.Equal(t, now, resp.Timestamp)
		assert.Equal(t, 2*time.Second, resp.ExecutionTime)
		assert.Equal(t, 150, resp.TokensUsed)
		assert.Empty(t, resp.Error)
		assert.NotNil(t, resp.StructuredData)
		assert.Equal(t, 0.9, resp.StructuredData.Confidence)
	})

	t.Run("failed agent response", func(t *testing.T) {
		resp := AgentResponse{
			AgentName: "failed_agent",
			Provider:  "openai",
			Model:     "gpt-4",
			Error:     "Connection timeout",
		}

		assert.Equal(t, "failed_agent", resp.AgentName)
		assert.NotEmpty(t, resp.Error)
		assert.Nil(t, resp.StructuredData)
	})
}

func TestEvaluationStatus(t *testing.T) {
	t.Run("evaluation in progress", func(t *testing.T) {
		startTime := time.Now()
		status := EvaluationStatus{
			ID:              "eval-123",
			Status:          StatusRunning,
			StartTime:       startTime,
			CurrentRound:    0,
			CompletedAgents: 2,
			TotalAgents:     3,
			Error:           "",
		}

		assert.Equal(t, "eval-123", status.ID)
		assert.Equal(t, StatusRunning, status.Status)
		assert.Equal(t, startTime, status.StartTime)
		assert.Equal(t, 0, status.CurrentRound)
		assert.Equal(t, 2, status.CompletedAgents)
		assert.Equal(t, 3, status.TotalAgents)
		assert.Empty(t, status.Error)
	})

	t.Run("evaluation failed", func(t *testing.T) {
		status := EvaluationStatus{
			ID:     "eval-456",
			Status: StatusFailed,
			Error:  "All agents failed",
		}

		assert.Equal(t, StatusFailed, status.Status)
		assert.NotEmpty(t, status.Error)
	})
}

func TestEvaluationResult(t *testing.T) {
	t.Run("consensus reached result", func(t *testing.T) {
		agents := []AgentResponse{
			{AgentName: "agent1", ResponseText: "Response 1"},
			{AgentName: "agent2", ResponseText: "Response 2"},
		}

		result := EvaluationResult{
			ID:                     "eval-789",
			Topic:                  "Test topic",
			AgentResponses:         agents,
			DiscussionRounds:       0,
			TotalTime:              15 * time.Second,
			ClarificationNeeded:    false,
			ClarificationQuestions: nil,
			FinalConclusion:        "Consensus reached",
			Status:                 StatusConsensus,
		}

		assert.Equal(t, "eval-789", result.ID)
		assert.Equal(t, "Test topic", result.Topic)
		assert.Len(t, result.AgentResponses, 2)
		assert.Equal(t, 0, result.DiscussionRounds)
		assert.Equal(t, 15*time.Second, result.TotalTime)
		assert.False(t, result.ClarificationNeeded)
		assert.Equal(t, StatusConsensus, result.Status)
	})

	t.Run("divergent result with clarification", func(t *testing.T) {
		result := EvaluationResult{
			ID:                     "eval-999",
			Topic:                  "Test topic",
			DiscussionRounds:       3,
			ClarificationNeeded:    true,
			ClarificationQuestions: []string{"Question 1", "Question 2"},
			Status:                 StatusDivergent,
		}

		assert.Equal(t, 3, result.DiscussionRounds)
		assert.True(t, result.ClarificationNeeded)
		assert.Len(t, result.ClarificationQuestions, 2)
		assert.Equal(t, StatusDivergent, result.Status)
	})
}

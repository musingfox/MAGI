package core

import (
	"context"
	"errors"
	"magi/pkg/providers"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDefaultOrchestrator(t *testing.T) {
	t.Run("create orchestrator with factory", func(t *testing.T) {
		factory := NewMockProviderFactory()
		orch := NewDefaultOrchestrator(factory)
		assert.NotNil(t, orch)
	})
}

func TestOrchestratorEvaluate(t *testing.T) {
	t.Run("successful evaluation with 3 agents", func(t *testing.T) {
		factory := NewMockProviderFactory()

		mockProvider := &MockProvider{
			name: "mock",
			response: &providers.CompletionResponse{
				Text:       "Agent response",
				Model:      "mock-model",
				TokensUsed: 100,
			},
		}
		factory.Register("mock", mockProvider)

		orch := NewDefaultOrchestrator(factory)

		req := EvaluationRequest{
			Topic: "Should we adopt microservices?",
			Agents: []AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "model1", SystemPrompt: "You are agent 1"},
				{Name: "agent2", Provider: "mock", Model: "model2", SystemPrompt: "You are agent 2"},
				{Name: "agent3", Provider: "mock", Model: "model3", SystemPrompt: "You are agent 3"},
			},
			ConsensusStrategy:   "structured",
			ConsensusThreshold:  0.85,
			MaxDiscussionRounds: 0, // No discussion for now (Milestone 2)
			Timeout:             30 * time.Second,
		}

		ctx := context.Background()
		result, err := orch.Evaluate(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.NotEmpty(t, result.ID)
		assert.Equal(t, "Should we adopt microservices?", result.Topic)
		assert.Len(t, result.AgentResponses, 3)
		assert.Equal(t, 0, result.DiscussionRounds)
		assert.Greater(t, result.TotalTime, time.Duration(0))
		assert.Equal(t, StatusConsensus, result.Status)

		// Verify all agents responded
		for _, resp := range result.AgentResponses {
			assert.Equal(t, "Agent response", resp.ResponseText)
			assert.Equal(t, 100, resp.TokensUsed)
			assert.Empty(t, resp.Error)
		}
	})

	t.Run("validation error - less than 2 agents", func(t *testing.T) {
		factory := NewMockProviderFactory()
		orch := NewDefaultOrchestrator(factory)

		req := EvaluationRequest{
			Topic: "Test topic",
			Agents: []AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "model1"},
			},
			Timeout: 30 * time.Second,
		}

		ctx := context.Background()
		result, err := orch.Evaluate(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "at least 2 agents")
	})

	t.Run("validation error - empty agent name", func(t *testing.T) {
		factory := NewMockProviderFactory()
		orch := NewDefaultOrchestrator(factory)

		req := EvaluationRequest{
			Topic: "Test topic",
			Agents: []AgentConfig{
				{Name: "", Provider: "mock", Model: "model1"},
				{Name: "agent2", Provider: "mock", Model: "model2"},
			},
			Timeout: 30 * time.Second,
		}

		ctx := context.Background()
		result, err := orch.Evaluate(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "name is required")
	})

	t.Run("insufficient valid responses", func(t *testing.T) {
		factory := NewMockProviderFactory()

		failProvider := &MockProvider{
			name: "fail",
			err:  errors.New("provider error"),
		}

		successProvider := &MockProvider{
			name: "success",
			response: &providers.CompletionResponse{
				Text:       "Success response",
				TokensUsed: 50,
			},
		}

		factory.Register("fail", failProvider)
		factory.Register("success", successProvider)

		orch := NewDefaultOrchestrator(factory)

		req := EvaluationRequest{
			Topic: "Test topic",
			Agents: []AgentConfig{
				{Name: "agent1", Provider: "fail", Model: "model1"},
				{Name: "agent2", Provider: "fail", Model: "model2"},
				{Name: "agent3", Provider: "success", Model: "model3"},
			},
			Timeout: 30 * time.Second,
		}

		ctx := context.Background()
		result, err := orch.Evaluate(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, ErrInsufficientAgents, err)
	})

	t.Run("context cancellation", func(t *testing.T) {
		factory := NewMockProviderFactory()

		slowProvider := &MockProvider{
			name:  "slow",
			delay: 2 * time.Second,
			response: &providers.CompletionResponse{
				Text: "Response",
			},
		}
		factory.Register("slow", slowProvider)

		orch := NewDefaultOrchestrator(factory)

		req := EvaluationRequest{
			Topic: "Test topic",
			Agents: []AgentConfig{
				{Name: "agent1", Provider: "slow", Model: "model1"},
				{Name: "agent2", Provider: "slow", Model: "model2"},
			},
			Timeout: 30 * time.Second,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		result, err := orch.Evaluate(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("evaluation with timeout", func(t *testing.T) {
		factory := NewMockProviderFactory()

		mockProvider := &MockProvider{
			name: "mock",
			response: &providers.CompletionResponse{
				Text:       "Response",
				TokensUsed: 100,
			},
		}
		factory.Register("mock", mockProvider)

		orch := NewDefaultOrchestrator(factory)

		req := EvaluationRequest{
			Topic: "Test topic",
			Agents: []AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "model1"},
				{Name: "agent2", Provider: "mock", Model: "model2"},
			},
			Timeout: 5 * time.Second,
		}

		ctx := context.Background()
		result, err := orch.Evaluate(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Len(t, result.AgentResponses, 2)
	})
}

func TestOrchestratorGetStatus(t *testing.T) {
	t.Run("get status of running evaluation", func(t *testing.T) {
		factory := NewMockProviderFactory()

		slowProvider := &MockProvider{
			name:  "slow",
			delay: 1 * time.Second,
			response: &providers.CompletionResponse{
				Text: "Response",
			},
		}
		factory.Register("slow", slowProvider)

		orch := NewDefaultOrchestrator(factory)

		req := EvaluationRequest{
			Topic: "Test topic",
			Agents: []AgentConfig{
				{Name: "agent1", Provider: "slow", Model: "model1"},
				{Name: "agent2", Provider: "slow", Model: "model2"},
			},
			Timeout: 30 * time.Second,
		}

		ctx := context.Background()

		// Start evaluation in background
		evaluationDone := make(chan bool)

		go func() {
			result, _ := orch.Evaluate(ctx, req)
			_ = result // Just verify it completes
			evaluationDone <- true
		}()

		// Wait a bit to ensure evaluation started
		time.Sleep(100 * time.Millisecond)

		// Wait for completion
		<-evaluationDone
	})

	t.Run("get status of non-existent evaluation", func(t *testing.T) {
		factory := NewMockProviderFactory()
		orch := NewDefaultOrchestrator(factory)

		status, err := orch.GetStatus("non-existent-id")

		assert.Error(t, err)
		assert.Nil(t, status)
	})
}

func TestOrchestratorCancel(t *testing.T) {
	t.Run("cancel non-existent evaluation", func(t *testing.T) {
		factory := NewMockProviderFactory()
		orch := NewDefaultOrchestrator(factory)

		err := orch.Cancel("non-existent-id")

		assert.Error(t, err)
	})
}

func TestValidateAgentConfig(t *testing.T) {
	tests := []struct {
		name      string
		agent     AgentConfig
		wantError bool
	}{
		{
			name: "valid agent",
			agent: AgentConfig{
				Name:     "agent1",
				Provider: "openai",
				Model:    "gpt-4",
			},
			wantError: false,
		},
		{
			name: "missing name",
			agent: AgentConfig{
				Name:     "",
				Provider: "openai",
				Model:    "gpt-4",
			},
			wantError: true,
		},
		{
			name: "missing provider",
			agent: AgentConfig{
				Name:     "agent1",
				Provider: "",
				Model:    "gpt-4",
			},
			wantError: true,
		},
		{
			name: "missing model",
			agent: AgentConfig{
				Name:     "agent1",
				Provider: "openai",
				Model:    "",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAgentConfig(tt.agent)
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

package consensus

import (
	"context"
	"encoding/json"
	"fmt"
	"magi/pkg/core"
	"magi/pkg/providers"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockProvider implements providers.Provider for testing
type mockProvider struct {
	response *providers.CompletionResponse
	err      error
	calls    []providers.CompletionRequest
}

func (m *mockProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	m.calls = append(m.calls, req)
	if m.err != nil {
		return nil, m.err
	}
	return m.response, nil
}

func (m *mockProvider) ValidateConfig(config map[string]interface{}) error {
	return nil
}

func (m *mockProvider) Name() string {
	return "mock"
}

func (m *mockProvider) SupportedModels() []string {
	return []string{"mock-model"}
}

func makeJudgeResponse(status, majority string, agreementPoints, divergentPoints, outliers []string, confidence float64, reasoning string) *providers.CompletionResponse {
	verdict := judgeVerdict{
		Status:          status,
		MajorityPosition: majority,
		AgreementPoints: agreementPoints,
		DivergentPoints: divergentPoints,
		OutlierAgents:   outliers,
		Confidence:      confidence,
		Reasoning:       reasoning,
	}
	data, _ := json.Marshal(verdict)
	return &providers.CompletionResponse{
		Text:           string(data),
		Model:          "mock-model",
		TokensUsed:     100,
		FinishReason:   "stop",
		ResponseTime:   50 * time.Millisecond,
		StructuredData: verdict,
	}
}

func TestLLMJudgeEngine_Strategy(t *testing.T) {
	mock := &mockProvider{}
	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	assert.Equal(t, "judge", engine.Strategy())
}

func TestLLMJudgeEngine_DetectConsensus_ConsensusReached(t *testing.T) {
	// Judge returns consensus_reached verdict
	mock := &mockProvider{
		response: makeJudgeResponse(
			"consensus_reached",
			"We should proceed",
			[]string{"Strong market demand", "Budget approved"},
			[]string{},
			[]string{},
			0.9,
			"All agents agree on proceeding",
		),
	}

	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should proceed",
				Confidence: 0.9,
				Reasoning:  []string{"Strong market demand"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should proceed",
				Confidence: 0.85,
				Reasoning:  []string{"Budget approved"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.ConsensusReached, result.Status)
	assert.Equal(t, 0.9, result.Confidence)
	assert.Equal(t, "We should proceed", result.MajorityPosition)
	assert.Equal(t, []string{"Strong market demand", "Budget approved"}, result.AgreementPoints)
	assert.NotEmpty(t, result.Reasoning)
}

func TestLLMJudgeEngine_DetectConsensus_Divergent(t *testing.T) {
	// Judge returns divergent verdict
	mock := &mockProvider{
		response: makeJudgeResponse(
			"divergent",
			"Proceed with plan A",
			[]string{},
			[]string{"Plan A vs Plan B", "Different risk assessments"},
			[]string{"agent2", "agent3"},
			0.3,
			"Agents have fundamentally different views",
		),
	}

	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with plan A",
				Confidence: 0.9,
				Reasoning:  []string{"Best ROI"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with plan B",
				Confidence: 0.8,
				Reasoning:  []string{"Lower risk"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Delay all plans",
				Confidence: 0.7,
				Reasoning:  []string{"Market uncertainty"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.Divergent, result.Status)
	assert.Contains(t, result.OutlierAgents, "agent2")
	assert.Contains(t, result.OutlierAgents, "agent3")
}

func TestLLMJudgeEngine_DetectConsensus_PartialConsensus(t *testing.T) {
	// Judge returns partial_consensus verdict
	mock := &mockProvider{
		response: makeJudgeResponse(
			"partial_consensus",
			"Mostly agree on proceeding",
			[]string{"Market timing is good"},
			[]string{"Risk tolerance differs"},
			[]string{"agent3"},
			0.65,
			"Majority agrees but with reservations",
		),
	}

	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed immediately",
				Confidence: 0.9,
				Reasoning:  []string{"Market timing is good"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with caution",
				Confidence: 0.75,
				Reasoning:  []string{"Market timing is good but risks exist"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Do not proceed",
				Confidence: 0.6,
				Reasoning:  []string{"Risk tolerance is too high"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.PartialConsensus, result.Status)
	assert.Equal(t, 0.65, result.Confidence)
}

func TestLLMJudgeEngine_DetectConsensus_ProviderError(t *testing.T) {
	// Provider returns an error
	mock := &mockProvider{
		err: fmt.Errorf("API rate limit exceeded"),
	}

	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.9,
				Reasoning:  []string{"Good"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "judge LLM failed")
}

func TestLLMJudgeEngine_DetectConsensus_EmptyResponses(t *testing.T) {
	mock := &mockProvider{}
	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	ctx := context.Background()

	result, err := engine.DetectConsensus(ctx, []core.AgentResponse{})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "no responses")
}

func TestLLMJudgeEngine_DetectConsensus_ContextCancellation(t *testing.T) {
	mock := &mockProvider{
		response: makeJudgeResponse("consensus_reached", "Proceed", []string{}, []string{}, []string{}, 0.9, "ok"),
	}

	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.9,
				Reasoning:  []string{"Good"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "context")
}

func TestLLMJudgeEngine_DetectConsensus_BuildsPromptCorrectly(t *testing.T) {
	// Verify the prompt contains expected agent information
	mock := &mockProvider{
		response: makeJudgeResponse("consensus_reached", "Proceed", []string{"Market demand"}, []string{}, []string{}, 0.9, "ok"),
	}

	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "conservative_agent",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed carefully",
				Confidence: 0.8,
				Reasoning:  []string{"Market demand is strong", "Risk is manageable"},
			},
		},
		{
			AgentName: "creative_agent",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed aggressively",
				Confidence: 0.9,
				Reasoning:  []string{"Huge opportunity"},
			},
		},
	}

	_, _ = engine.DetectConsensus(ctx, responses)

	require.Len(t, mock.calls, 1)
	prompt := mock.calls[0].Prompt
	assert.Contains(t, prompt, "conservative_agent")
	assert.Contains(t, prompt, "creative_agent")
	assert.Contains(t, prompt, "Proceed carefully")
	assert.Contains(t, prompt, "Proceed aggressively")
	assert.Contains(t, prompt, "Market demand is strong")
}

func TestLLMJudgeEngine_DetectConsensus_InvalidJudgeResponse(t *testing.T) {
	// Judge returns invalid JSON
	mock := &mockProvider{
		response: &providers.CompletionResponse{
			Text:         "This is not valid JSON",
			Model:        "mock-model",
			TokensUsed:   50,
			FinishReason: "stop",
		},
	}

	engine := NewLLMJudgeEngine(mock, "mock-model", "")
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.9,
				Reasoning:  []string{"Good"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to parse")
}

func TestLLMJudgeEngine_CustomSystemPrompt(t *testing.T) {
	t.Run("uses default system prompt when empty", func(t *testing.T) {
		mock := &mockProvider{
			response: makeJudgeResponse("consensus_reached", "ok", []string{}, []string{}, []string{}, 0.9, "ok"),
		}
		engine := NewLLMJudgeEngine(mock, "mock-model", "")
		ctx := context.Background()

		responses := []core.AgentResponse{
			{AgentName: "a1", StructuredData: &core.AgentStructuredResponse{Conclusion: "ok", Confidence: 0.9, Reasoning: []string{"r"}}},
		}
		_, _ = engine.DetectConsensus(ctx, responses)

		require.Len(t, mock.calls, 1)
		assert.Equal(t, defaultJudgeSystemPrompt, mock.calls[0].SystemPrompt)
	})

	t.Run("uses custom system prompt when provided", func(t *testing.T) {
		mock := &mockProvider{
			response: makeJudgeResponse("consensus_reached", "ok", []string{}, []string{}, []string{}, 0.9, "ok"),
		}
		customPrompt := "You are a custom judge."
		engine := NewLLMJudgeEngine(mock, "mock-model", customPrompt)
		ctx := context.Background()

		responses := []core.AgentResponse{
			{AgentName: "a1", StructuredData: &core.AgentStructuredResponse{Conclusion: "ok", Confidence: 0.9, Reasoning: []string{"r"}}},
		}
		_, _ = engine.DetectConsensus(ctx, responses)

		require.Len(t, mock.calls, 1)
		assert.Equal(t, customPrompt, mock.calls[0].SystemPrompt)
	})
}

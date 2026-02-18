package discussion

import (
	"context"
	"fmt"
	"magi/pkg/consensus"
	"magi/pkg/core"
	"magi/pkg/providers"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockConsensusEngine implements consensus.Engine for testing
type mockConsensusEngine struct {
	results []*core.ConsensusResult
	errors  []error
	calls   int
}

func (m *mockConsensusEngine) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	idx := m.calls
	m.calls++
	if idx < len(m.errors) && m.errors[idx] != nil {
		return nil, m.errors[idx]
	}
	if idx < len(m.results) {
		return m.results[idx], nil
	}
	// Default: return divergent
	return &core.ConsensusResult{
		Status:     core.Divergent,
		Confidence: 0.3,
		Reasoning:  "Default: divergent",
	}, nil
}

func (m *mockConsensusEngine) Strategy() string {
	return "mock"
}

// mockProviderFactory implements core.ProviderFactory for testing
type mockProviderFactory struct {
	provider providers.Provider
	err      error
}

func (f *mockProviderFactory) Get(name string) (providers.Provider, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.provider, nil
}

// mockAgentProvider simulates agents responding to discussion prompts
type mockAgentProvider struct {
	responses []*providers.CompletionResponse
	callCount int
}

func (m *mockAgentProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	idx := m.callCount
	m.callCount++
	if idx < len(m.responses) {
		return m.responses[idx], nil
	}
	// Default response
	return &providers.CompletionResponse{
		Text:         "Default agent response",
		Model:        "mock-model",
		TokensUsed:   50,
		FinishReason: "stop",
		ResponseTime: 10 * time.Millisecond,
	}, nil
}

func (m *mockAgentProvider) ValidateConfig(config map[string]interface{}) error { return nil }
func (m *mockAgentProvider) Name() string                                        { return "mock" }
func (m *mockAgentProvider) SupportedModels() []string                           { return []string{"mock-model"} }

// makeAgentResponse creates a test AgentResponse with structured data
func makeAgentResponse(name, conclusion string, confidence float64, reasoning []string) core.AgentResponse {
	return core.AgentResponse{
		AgentName:    name,
		Provider:     "mock",
		Model:        "mock-model",
		ResponseText: fmt.Sprintf("Agent %s: %s", name, conclusion),
		Timestamp:    time.Now(),
		ExecutionTime: 10 * time.Millisecond,
		StructuredData: &core.AgentStructuredResponse{
			Conclusion: conclusion,
			Confidence: confidence,
			Reasoning:  reasoning,
		},
	}
}

func TestDiscussionManager_FacilitateDiscussion_ConsensusOnFirstRound(t *testing.T) {
	// Mock: consensus engine says consensus is reached on round 1
	mockEngine := &mockConsensusEngine{
		results: []*core.ConsensusResult{
			{
				Status:           core.ConsensusReached,
				Confidence:       0.95,
				MajorityPosition: "Proceed",
				AgreementPoints:  []string{"Market demand"},
				DivergentPoints:  []string{},
				Reasoning:        "All agree",
			},
		},
	}

	// Agent provider returns updated responses
	agentProvider := &mockAgentProvider{
		responses: []*providers.CompletionResponse{
			{Text: "Updated: Proceed", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
			{Text: "Updated: Proceed", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
		},
	}
	factory := &mockProviderFactory{provider: agentProvider}

	manager := NewDiscussionManager(factory)

	initialResponses := []core.AgentResponse{
		makeAgentResponse("agent1", "Proceed", 0.8, []string{"Good market"}),
		makeAgentResponse("agent2", "Proceed with caution", 0.7, []string{"Some risk"}),
	}

	req := DiscussionRequest{
		Topic:            "Should we launch the product?",
		Agents:           []core.AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "mock-model"},
			{Name: "agent2", Provider: "mock", Model: "mock-model"},
		},
		InitialResponses: initialResponses,
		MaxRounds:        3,
		ConsensusEngine:  mockEngine,
	}

	result, err := manager.FacilitateDiscussion(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, core.ConsensusReached, result.FinalConsensus.Status)
	assert.Equal(t, 1, result.TotalRounds)
	assert.Len(t, result.Rounds, 1)
	assert.Equal(t, 1, result.Rounds[0].RoundNumber)
}

func TestDiscussionManager_FacilitateDiscussion_ConsensusAfterMultipleRounds(t *testing.T) {
	// Mock: divergent on round 1, consensus on round 2
	mockEngine := &mockConsensusEngine{
		results: []*core.ConsensusResult{
			{Status: core.Divergent, Confidence: 0.4, Reasoning: "Round 1: divergent"},
			{Status: core.ConsensusReached, Confidence: 0.9, Reasoning: "Round 2: consensus"},
		},
	}

	// Each call to ExecuteParallel needs responses for all agents
	agentProvider := &mockAgentProvider{
		responses: []*providers.CompletionResponse{
			// Round 1: 2 agents
			{Text: "Round 1 Agent 1", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
			{Text: "Round 1 Agent 2", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
			// Round 2: 2 agents
			{Text: "Round 2 Agent 1", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
			{Text: "Round 2 Agent 2", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
		},
	}
	factory := &mockProviderFactory{provider: agentProvider}

	manager := NewDiscussionManager(factory)

	initialResponses := []core.AgentResponse{
		makeAgentResponse("agent1", "Plan A", 0.7, []string{"Reason 1"}),
		makeAgentResponse("agent2", "Plan B", 0.6, []string{"Reason 2"}),
	}

	req := DiscussionRequest{
		Topic:            "Which plan to choose?",
		Agents:           []core.AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "mock-model"},
			{Name: "agent2", Provider: "mock", Model: "mock-model"},
		},
		InitialResponses: initialResponses,
		MaxRounds:        3,
		ConsensusEngine:  mockEngine,
	}

	result, err := manager.FacilitateDiscussion(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, core.ConsensusReached, result.FinalConsensus.Status)
	assert.Equal(t, 2, result.TotalRounds)
	assert.Len(t, result.Rounds, 2)
}

func TestDiscussionManager_FacilitateDiscussion_MaxRoundsReached(t *testing.T) {
	// Mock: always divergent - max rounds reached
	mockEngine := &mockConsensusEngine{
		results: []*core.ConsensusResult{
			{Status: core.Divergent, Confidence: 0.3, Reasoning: "divergent"},
			{Status: core.Divergent, Confidence: 0.3, Reasoning: "still divergent"},
		},
	}

	agentProvider := &mockAgentProvider{
		responses: []*providers.CompletionResponse{
			{Text: "Agent 1 round 1", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
			{Text: "Agent 2 round 1", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
			{Text: "Agent 1 round 2", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
			{Text: "Agent 2 round 2", Model: "mock-model", TokensUsed: 50, FinishReason: "stop"},
		},
	}
	factory := &mockProviderFactory{provider: agentProvider}

	manager := NewDiscussionManager(factory)

	initialResponses := []core.AgentResponse{
		makeAgentResponse("agent1", "Plan A", 0.7, []string{"Reason 1"}),
		makeAgentResponse("agent2", "Plan B", 0.6, []string{"Reason 2"}),
	}

	req := DiscussionRequest{
		Topic:            "Topic",
		Agents:           []core.AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "mock-model"},
			{Name: "agent2", Provider: "mock", Model: "mock-model"},
		},
		InitialResponses: initialResponses,
		MaxRounds:        2, // Only 2 rounds
		ConsensusEngine:  mockEngine,
	}

	result, err := manager.FacilitateDiscussion(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, core.Divergent, result.FinalConsensus.Status)
	assert.Equal(t, 2, result.TotalRounds)
	assert.Len(t, result.Rounds, 2)
}

func TestDiscussionManager_FacilitateDiscussion_TracksPositionChanges(t *testing.T) {
	// Mock: consensus reached after agents change positions
	mockEngine := &mockConsensusEngine{
		results: []*core.ConsensusResult{
			{Status: core.ConsensusReached, Confidence: 0.9, Reasoning: "consensus"},
		},
	}

	// Round 1: agent2 changes position to match agent1
	agentProvider := &mockAgentProvider{
		responses: []*providers.CompletionResponse{
			{
				Text:         "Proceed",
				Model:        "mock-model",
				TokensUsed:   50,
				FinishReason: "stop",
				StructuredData: map[string]interface{}{
					"conclusion": "Proceed",
					"confidence": 0.9,
					"reasoning":  []interface{}{"Changed my mind"},
				},
			},
			{
				Text:         "Proceed",
				Model:        "mock-model",
				TokensUsed:   50,
				FinishReason: "stop",
				StructuredData: map[string]interface{}{
					"conclusion": "Proceed",
					"confidence": 0.85,
					"reasoning":  []interface{}{"Agreed after discussion"},
				},
			},
		},
	}
	factory := &mockProviderFactory{provider: agentProvider}

	manager := NewDiscussionManager(factory)

	initialResponses := []core.AgentResponse{
		makeAgentResponse("agent1", "Proceed", 0.9, []string{"Strong case"}),
		makeAgentResponse("agent2", "Delay", 0.7, []string{"Need more time"}), // Different from final
	}

	req := DiscussionRequest{
		Topic:            "Launch now?",
		Agents:           []core.AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "mock-model"},
			{Name: "agent2", Provider: "mock", Model: "mock-model"},
		},
		InitialResponses: initialResponses,
		MaxRounds:        3,
		ConsensusEngine:  mockEngine,
	}

	result, err := manager.FacilitateDiscussion(context.Background(), req)

	require.NoError(t, err)
	assert.NotNil(t, result.PositionChanges)
	// agent2 changed from "Delay" to "Proceed"
	if changes, ok := result.PositionChanges["agent2"]; ok {
		assert.Len(t, changes, 2)
		assert.Contains(t, changes[0], "Delay")
		assert.Contains(t, changes[1], "Proceed")
	}
}

func TestDiscussionManager_FacilitateDiscussion_ContextCancellation(t *testing.T) {
	mockEngine := &mockConsensusEngine{
		results: []*core.ConsensusResult{
			{Status: core.Divergent, Confidence: 0.3, Reasoning: "divergent"},
		},
	}

	agentProvider := &mockAgentProvider{}
	factory := &mockProviderFactory{provider: agentProvider}

	manager := NewDiscussionManager(factory)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	initialResponses := []core.AgentResponse{
		makeAgentResponse("agent1", "Proceed", 0.8, []string{"Good"}),
		makeAgentResponse("agent2", "Proceed", 0.7, []string{"Good too"}),
	}

	req := DiscussionRequest{
		Topic:            "Topic",
		Agents:           []core.AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "mock-model"},
			{Name: "agent2", Provider: "mock", Model: "mock-model"},
		},
		InitialResponses: initialResponses,
		MaxRounds:        3,
		ConsensusEngine:  mockEngine,
	}

	result, err := manager.FacilitateDiscussion(ctx, req)

	// Should return error or empty result due to cancellation
	assert.True(t, err != nil || (result != nil && result.TotalRounds == 0))
}

func TestDiscussionManager_FacilitateDiscussion_ZeroMaxRounds(t *testing.T) {
	mockEngine := &mockConsensusEngine{}
	factory := &mockProviderFactory{provider: &mockAgentProvider{}}

	manager := NewDiscussionManager(factory)

	initialResponses := []core.AgentResponse{
		makeAgentResponse("agent1", "Proceed", 0.8, []string{"Good"}),
		makeAgentResponse("agent2", "Proceed", 0.7, []string{"Good too"}),
	}

	req := DiscussionRequest{
		Topic:            "Topic",
		Agents:           []core.AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "mock-model"},
		},
		InitialResponses: initialResponses,
		MaxRounds:        0, // Zero rounds
		ConsensusEngine:  mockEngine,
	}

	result, err := manager.FacilitateDiscussion(context.Background(), req)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 0, result.TotalRounds)
	assert.Empty(t, result.Rounds)
}

// Verify Engine interface is satisfied
var _ consensus.Engine = (*mockConsensusEngine)(nil)

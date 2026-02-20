// Package core_test contains integration tests for the core package.
// Uses external test package (core_test) to avoid import cycles with consensus/discussion.
package core_test

import (
	"context"
	"magi/pkg/consensus"
	"magi/pkg/core"
	"magi/pkg/discussion"
	"magi/pkg/providers"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// structuredMockProvider returns structured data in responses
type structuredMockProvider struct {
	conclusion string
	confidence float64
	reasoning  []string
	name       string
}

func (p *structuredMockProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	return &providers.CompletionResponse{
		Text:         p.conclusion,
		Model:        "mock-model",
		TokensUsed:   100,
		FinishReason: "stop",
		ResponseTime: 10 * time.Millisecond,
		StructuredData: map[string]interface{}{
			"conclusion": p.conclusion,
			"confidence": p.confidence,
			"reasoning":  toInterfaceSlice(p.reasoning),
		},
	}, nil
}

func (p *structuredMockProvider) ValidateConfig(config map[string]interface{}) error { return nil }
func (p *structuredMockProvider) Name() string                                         { return p.name }
func (p *structuredMockProvider) SupportedModels() []string                           { return []string{"mock-model"} }

// dynamicMockProvider changes behavior based on call count
type dynamicMockProvider struct {
	name       string
	callCount  int
	responseFn func(call int) (conclusion string, confidence float64, reasoning []string, concerns []string)
}

func (p *dynamicMockProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	p.callCount++
	conclusion, confidence, reasoning, concerns := p.responseFn(p.callCount)

	structuredData := map[string]interface{}{
		"conclusion": conclusion,
		"confidence": confidence,
		"reasoning":  toInterfaceSlice(reasoning),
	}
	if len(concerns) > 0 {
		structuredData["concerns"] = toInterfaceSlice(concerns)
	}

	return &providers.CompletionResponse{
		Text:           conclusion,
		Model:          "mock-model",
		TokensUsed:     100,
		FinishReason:   "stop",
		ResponseTime:   10 * time.Millisecond,
		StructuredData: structuredData,
	}, nil
}

func (p *dynamicMockProvider) ValidateConfig(config map[string]interface{}) error { return nil }
func (p *dynamicMockProvider) Name() string                                         { return p.name }
func (p *dynamicMockProvider) SupportedModels() []string                           { return []string{"mock-model"} }

func toInterfaceSlice(ss []string) []interface{} {
	result := make([]interface{}, len(ss))
	for i, s := range ss {
		result[i] = s
	}
	return result
}

// intMockProviderFactory is an integration test provider factory
type intMockProviderFactory struct {
	providers map[string]providers.Provider
}

func newIntMockFactory() *intMockProviderFactory {
	return &intMockProviderFactory{
		providers: make(map[string]providers.Provider),
	}
}

func (f *intMockProviderFactory) Register(name string, provider providers.Provider) {
	f.providers[name] = provider
}

func (f *intMockProviderFactory) Get(name string) (providers.Provider, error) {
	p, ok := f.providers[name]
	if !ok {
		return nil, core.ErrProviderNotFound
	}
	return p, nil
}

// consensusEngineAdapter wraps consensus.Engine to satisfy core.ConsensusDetector
type consensusEngineAdapter struct {
	engine consensus.Engine
}

func (a *consensusEngineAdapter) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	return a.engine.DetectConsensus(ctx, responses)
}

func (a *consensusEngineAdapter) Strategy() string {
	return a.engine.Strategy()
}

// discussionFacilitatorAdapter wraps discussion.DiscussionManager to satisfy core.DiscussionFacilitator
type discussionFacilitatorAdapter struct {
	manager *discussion.DiscussionManager
}

func (d *discussionFacilitatorAdapter) FacilitateDiscussion(ctx context.Context, req core.DiscussionFacilitatorRequest) (*core.DiscussionFacilitatorResult, error) {
	discReq := discussion.DiscussionRequest{
		Topic:            req.Topic,
		Agents:           req.Agents,
		InitialResponses: req.InitialResponses,
		MaxRounds:        req.MaxRounds,
		ConsensusEngine:  &coreDetectorBridge{detector: req.ConsensusEngine},
	}

	result, err := d.manager.FacilitateDiscussion(ctx, discReq)
	if err != nil {
		return nil, err
	}

	var lastResponses []core.AgentResponse
	if len(result.Rounds) > 0 {
		lastResponses = result.Rounds[len(result.Rounds)-1].Responses
	}

	// Convert discussion rounds to snapshots
	snapshots := make([]core.DiscussionRoundSnapshot, len(result.Rounds))
	for i, round := range result.Rounds {
		snapshots[i] = core.DiscussionRoundSnapshot{
			RoundNumber:     round.RoundNumber,
			Responses:       round.Responses,
			ConsensusResult: round.Consensus,
			// StartTime/EndTime not available in current implementation
		}
	}

	return &core.DiscussionFacilitatorResult{
		FinalConsensus: result.FinalConsensus,
		TotalRounds:    result.TotalRounds,
		LastResponses:  lastResponses,
		RoundSnapshots: snapshots,
	}, nil
}

// coreDetectorBridge adapts core.ConsensusDetector to consensus.Engine interface
type coreDetectorBridge struct {
	detector core.ConsensusDetector
}

func (c *coreDetectorBridge) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	return c.detector.DetectConsensus(ctx, responses)
}

func (c *coreDetectorBridge) Strategy() string {
	return c.detector.Strategy()
}

// buildTestConsensusEngine creates a consensus engine for integration tests
func buildTestConsensusEngine(strategy string, threshold float64) core.ConsensusDetector {
	if threshold == 0 {
		threshold = 0.8
	}
	switch strings.ToLower(strategy) {
	case "structured":
		return &consensusEngineAdapter{
			engine: consensus.NewStructuredConsensusEngine(threshold),
		}
	default:
		return &consensusEngineAdapter{
			engine: consensus.NewStructuredConsensusEngine(threshold),
		}
	}
}

// buildTestDiscussionFacilitator creates a discussion facilitator for integration tests
func buildTestDiscussionFacilitator(factory core.ProviderFactory) core.DiscussionFacilitator {
	return &discussionFacilitatorAdapter{
		manager: discussion.NewDiscussionManager(factory),
	}
}

// newTestOrchestrator creates an orchestrator with full consensus + discussion support
func newTestOrchestrator(factory core.ProviderFactory) *core.DefaultOrchestrator {
	return core.NewDefaultOrchestrator(factory).
		WithConsensusBuilder(buildTestConsensusEngine).
		WithDiscussionFactory(buildTestDiscussionFacilitator)
}

// intPlainProvider is a plain text provider for integration tests
type intPlainProvider struct {
	response *providers.CompletionResponse
	delay    time.Duration
}

func (p *intPlainProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	if p.delay > 0 {
		select {
		case <-time.After(p.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return p.response, nil
}

func (p *intPlainProvider) ValidateConfig(config map[string]interface{}) error { return nil }
func (p *intPlainProvider) Name() string                                        { return "int-plain" }
func (p *intPlainProvider) SupportedModels() []string                           { return []string{"mock-model"} }

func TestOrchestratorEvaluate_WithConsensusStructured(t *testing.T) {
	t.Run("consensus reached on initial round", func(t *testing.T) {
		factory := newIntMockFactory()

		// All agents agree
		agreeProvider := &structuredMockProvider{
			name:       "mock",
			conclusion: "We should adopt microservices",
			confidence: 0.9,
			reasoning:  []string{"Scalability", "Team autonomy"},
		}
		factory.Register("mock", agreeProvider)

		orch := newTestOrchestrator(factory)

		req := core.EvaluationRequest{
			Topic: "Should we adopt microservices?",
			Agents: []core.AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 1"},
				{Name: "agent2", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 2"},
				{Name: "agent3", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 3"},
			},
			ConsensusStrategy:   "structured",
			ConsensusThreshold:  0.8,
			MaxDiscussionRounds: 0,
			Timeout:             10 * time.Second,
		}

		result, err := orch.Evaluate(context.Background(), req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, core.StatusConsensus, result.Status)
		assert.NotNil(t, result.ConsensusResult)
		assert.Equal(t, core.ConsensusReached, result.ConsensusResult.Status)
		assert.Equal(t, 0, result.DiscussionRounds)
		assert.False(t, result.ClarificationNeeded)
	})
}

func TestOrchestratorEvaluate_WithDivergentAndDiscussion(t *testing.T) {
	t.Run("divergent initial, consensus after discussion", func(t *testing.T) {
		factory := newIntMockFactory()

		callCount := 0
		// First 3 calls (initial round): 2 agree on Plan A, 1 disagrees
		// Discussion round: all agree on Plan A
		adaptiveProvider := &adaptiveMockProvider{
			initialResponses: []*providers.CompletionResponse{
				makeStructuredResponse("Plan A", 0.9, []string{"Benefit A"}),
				makeStructuredResponse("Plan B", 0.8, []string{"Benefit B"}),
				makeStructuredResponse("Plan A", 0.7, []string{"Benefit A"}),
			},
			discussionResponse: makeStructuredResponse("Plan A", 0.85, []string{"Agreed on Plan A"}),
			callCount:          &callCount,
		}
		factory.Register("mock", adaptiveProvider)

		orch := newTestOrchestrator(factory)

		req := core.EvaluationRequest{
			Topic: "Which plan to choose?",
			Agents: []core.AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 1"},
				{Name: "agent2", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 2"},
				{Name: "agent3", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 3"},
			},
			ConsensusStrategy:   "structured",
			ConsensusThreshold:  0.8,
			MaxDiscussionRounds: 2,
			Timeout:             10 * time.Second,
		}

		result, err := orch.Evaluate(context.Background(), req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, core.StatusConsensus, result.Status)
		assert.NotNil(t, result.ConsensusResult)
		assert.Greater(t, result.DiscussionRounds, 0)
	})
}

func TestOrchestratorEvaluate_WithDivergentNoClarification(t *testing.T) {
	t.Run("divergent with 3-way split returns divergent + clarification", func(t *testing.T) {
		factory := newIntMockFactory()

		callCount := 0
		adaptiveProvider := &adaptiveMockProvider{
			initialResponses: []*providers.CompletionResponse{
				makeStructuredResponse("Plan A", 0.9, []string{"Unique reason A"}),
				makeStructuredResponse("Plan B", 0.8, []string{"Unique reason B"}),
				makeStructuredResponse("Plan C", 0.7, []string{"Unique reason C"}),
			},
			discussionResponse: makeStructuredResponse("Plan A", 0.85, []string{"After discussion"}),
			callCount:          &callCount,
		}
		factory.Register("mock", adaptiveProvider)

		orch := newTestOrchestrator(factory)

		req := core.EvaluationRequest{
			Topic: "Which plan to choose?",
			Agents: []core.AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 1"},
				{Name: "agent2", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 2"},
				{Name: "agent3", Provider: "mock", Model: "mock-model", SystemPrompt: "Agent 3"},
			},
			ConsensusStrategy:   "structured",
			ConsensusThreshold:  0.8,
			MaxDiscussionRounds: 0, // No discussion
			Timeout:             10 * time.Second,
		}

		result, err := orch.Evaluate(context.Background(), req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		// 3-way split: 1/3 = 0.333 agreement -> divergent
		assert.Equal(t, core.StatusDivergent, result.Status)
		assert.NotNil(t, result.ConsensusResult)
		assert.Equal(t, core.Divergent, result.ConsensusResult.Status)
		assert.True(t, result.ClarificationNeeded)
		assert.NotEmpty(t, result.ClarificationQuestions)
	})
}

func TestOrchestratorEvaluate_NoStructuredData_GracefulDegradation(t *testing.T) {
	t.Run("no structured data - graceful degradation to consensus", func(t *testing.T) {
		factory := newIntMockFactory()

		plainProvider := &intPlainProvider{
			response: &providers.CompletionResponse{
				Text:         "Plain text response",
				Model:        "mock-model",
				TokensUsed:   50,
				FinishReason: "stop",
			},
		}
		factory.Register("mock", plainProvider)

		orch := newTestOrchestrator(factory)

		req := core.EvaluationRequest{
			Topic: "Test topic",
			Agents: []core.AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "mock-model"},
				{Name: "agent2", Provider: "mock", Model: "mock-model"},
			},
			ConsensusStrategy:   "structured",
			ConsensusThreshold:  0.8,
			MaxDiscussionRounds: 0,
			Timeout:             10 * time.Second,
		}

		result, err := orch.Evaluate(context.Background(), req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Len(t, result.AgentResponses, 2)
		// Graceful degradation: consensus engine fails, returns StatusConsensus
		assert.Equal(t, core.StatusConsensus, result.Status)
		assert.Nil(t, result.ConsensusResult) // No consensus result when detection failed
	})
}

func TestOrchestratorEvaluate_PartialConsensus_BelowThreshold(t *testing.T) {
	t.Run("2/3 agreement below threshold returns divergent", func(t *testing.T) {
		factory := newIntMockFactory()

		callCount := 0
		adaptiveProvider := &adaptiveMockProvider{
			initialResponses: []*providers.CompletionResponse{
				makeStructuredResponse("Plan A", 0.9, []string{"Reason A"}),
				makeStructuredResponse("Plan A", 0.85, []string{"Reason A also"}),
				makeStructuredResponse("Plan B", 0.7, []string{"Different reason"}),
			},
			discussionResponse: makeStructuredResponse("Plan A", 0.85, []string{"After discussion"}),
			callCount:          &callCount,
		}
		factory.Register("mock", adaptiveProvider)

		orch := newTestOrchestrator(factory)

		req := core.EvaluationRequest{
			Topic: "Plan?",
			Agents: []core.AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "mock-model", SystemPrompt: "1"},
				{Name: "agent2", Provider: "mock", Model: "mock-model", SystemPrompt: "2"},
				{Name: "agent3", Provider: "mock", Model: "mock-model", SystemPrompt: "3"},
			},
			ConsensusStrategy:   "structured",
			ConsensusThreshold:  0.8,
			MaxDiscussionRounds: 0,
			Timeout:             10 * time.Second,
		}

		result, err := orch.Evaluate(context.Background(), req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.NotNil(t, result.ConsensusResult)
		// 2/3 = 0.667 < 0.8 threshold -> not consensus reached -> divergent path
		assert.Equal(t, core.StatusDivergent, result.Status)
		assert.True(t, result.ClarificationNeeded)
	})
}

// adaptiveMockProvider returns different responses for initial vs discussion rounds
type adaptiveMockProvider struct {
	initialResponses   []*providers.CompletionResponse
	discussionResponse *providers.CompletionResponse
	callCount          *int
	initialCallIdx     int
}

func (p *adaptiveMockProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	*p.callCount++
	idx := p.initialCallIdx
	p.initialCallIdx++

	if idx < len(p.initialResponses) {
		return p.initialResponses[idx], nil
	}
	return p.discussionResponse, nil
}

func (p *adaptiveMockProvider) ValidateConfig(config map[string]interface{}) error { return nil }
func (p *adaptiveMockProvider) Name() string                                         { return "adaptive" }
func (p *adaptiveMockProvider) SupportedModels() []string                           { return []string{"mock-model"} }

func makeStructuredResponse(conclusion string, confidence float64, reasoning []string) *providers.CompletionResponse {
	return &providers.CompletionResponse{
		Text:         conclusion,
		Model:        "mock-model",
		TokensUsed:   100,
		FinishReason: "stop",
		ResponseTime: 10 * time.Millisecond,
		StructuredData: map[string]interface{}{
			"conclusion": conclusion,
			"confidence": confidence,
			"reasoning":  toInterfaceSlice(reasoning),
		},
	}
}

// TestOrchestratorEvaluate_ObservabilityTimeline tests Timeline and RoundHistory population
func TestOrchestratorEvaluate_ObservabilityTimeline(t *testing.T) {
	t.Run("timeline populated on initial consensus", func(t *testing.T) {
		factory := newIntMockFactory()

		agreeProvider := &structuredMockProvider{
			conclusion: "Answer A",
			confidence: 0.9,
			reasoning:  []string{"reason 1"},
			name:       "mock",
		}
		factory.Register("mock", agreeProvider)

		orch := newTestOrchestrator(factory)

		req := core.EvaluationRequest{
			Topic: "test topic",
			Agents: []core.AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "mock-model"},
				{Name: "agent2", Provider: "mock", Model: "mock-model"},
				{Name: "agent3", Provider: "mock", Model: "mock-model"},
			},
			ConsensusThreshold:   0.85,
			MaxDiscussionRounds:  0,
			ConsensusStrategy:    "structured",
		}

		result, err := orch.Evaluate(context.Background(), req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, core.StatusConsensus, result.Status)

		// Verify Timeline is populated
		require.NotNil(t, result.Timeline, "Timeline should not be nil")
		assert.Len(t, result.Timeline.Observations, 3, "Should have 3 observations (one per agent)")
		assert.Len(t, result.Timeline.ConsensusHistory, 1, "Should have 1 consensus history entry")

		// Verify observations structure
		for _, obs := range result.Timeline.Observations {
			assert.Equal(t, 0, obs.Round, "Initial round should be 0")
			assert.Equal(t, "Answer A", obs.Conclusion)
			assert.Equal(t, 0.9, obs.Confidence)
			assert.Nil(t, obs.PositionChange, "Round 0 should have no position change")
		}

		// Verify consensus history
		assert.Equal(t, core.ConsensusReached, result.Timeline.ConsensusHistory[0].Status)
		assert.Equal(t, 1.0, result.Timeline.ConsensusHistory[0].AgreementRatio)
	})

	t.Run("timeline and round history populated after discussion", func(t *testing.T) {
		factory := newIntMockFactory()

		callCount := 0
		adaptiveProvider := &adaptiveMockProvider{
			initialResponses: []*providers.CompletionResponse{
				makeStructuredResponse("Answer A", 0.7, []string{"reason A"}),
				makeStructuredResponse("Answer B", 0.6, []string{"reason B"}),
				makeStructuredResponse("Answer C", 0.5, []string{"reason C"}),
			},
			discussionResponse: makeStructuredResponse("Answer B", 0.9, []string{"reason B converged"}),
			callCount:          &callCount,
		}
		factory.Register("mock", adaptiveProvider)

		orch := newTestOrchestrator(factory)

		req := core.EvaluationRequest{
			Topic: "test topic",
			Agents: []core.AgentConfig{
				{Name: "agent1", Provider: "mock", Model: "mock-model"},
				{Name: "agent2", Provider: "mock", Model: "mock-model"},
				{Name: "agent3", Provider: "mock", Model: "mock-model"},
			},
			ConsensusThreshold:   0.85,
			MaxDiscussionRounds:  2,
			ConsensusStrategy:    "structured",
		}

		result, err := orch.Evaluate(context.Background(), req)

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, core.StatusConsensus, result.Status)
		assert.Equal(t, 1, result.DiscussionRounds, "Should have 1 discussion round")

		// Verify Timeline is populated (contains round 0 observations)
		require.NotNil(t, result.Timeline, "Timeline should not be nil")

		// Orchestrator-level observer only tracks round 0
		// Discussion rounds are preserved in RoundHistory
		assert.Len(t, result.Timeline.Observations, 3, "Should have 3 observations from initial round")

		// Position changes would be recorded if observer tracked discussion rounds
		// Currently, orchestrator observer only sees initial round
		// (Future enhancement: integrate observer into discussion manager)

		// Verify convergence metrics calculated
		require.NotNil(t, result.Timeline.ConvergenceMetrics)

		// Verify RoundHistory is populated
		require.NotNil(t, result.RoundHistory, "RoundHistory should not be nil")
		assert.Len(t, result.RoundHistory, 1, "Should have 1 discussion round snapshot")

		// Verify round snapshot structure
		snapshot := result.RoundHistory[0]
		assert.Equal(t, 1, snapshot.RoundNumber)
		assert.Len(t, snapshot.Responses, 3, "Should have 3 responses")
		assert.NotNil(t, snapshot.ConsensusResult)
		assert.Equal(t, core.ConsensusReached, snapshot.ConsensusResult.Status)
	})

	t.Run("divergence_continuation_enabled", func(t *testing.T) {
		factory := newIntMockFactory()

		// Create agents that start divergent, then converge on retry
		var callCount int
		factory.Register("test1", &structuredMockProvider{
			name:       "test1",
			conclusion: "Reject", // Will be overridden in Complete
			confidence: 0.6,
			reasoning:  []string{"Initial reasoning"},
		})

		// Override Complete to change behavior on retry
		agent1 := &dynamicMockProvider{
			name: "test1",
			responseFn: func(call int) (string, float64, []string, []string) {
				callCount++
				if call > 1 {
					return "Approve", 0.9, []string{"Converged reasoning"}, []string{}
				}
				return "Reject", 0.6, []string{"Initial reasoning"}, []string{"Cost concern"}
			},
		}
		factory.Register("test1", agent1)

		factory.Register("test2", &structuredMockProvider{
			name:       "test2",
			conclusion: "Approve",
			confidence: 0.85,
			reasoning:  []string{"Good reasoning"},
		})

		factory.Register("test3", &structuredMockProvider{
			name:       "test3",
			conclusion: "Approve",
			confidence: 0.9,
			reasoning:  []string{"Strong reasoning"},
		})

		orchestrator := core.NewDefaultOrchestrator(factory).
			WithConsensusBuilder(buildTestConsensusEngine)

		req := core.EvaluationRequest{
			Topic:              "Should we proceed?",
			ConsensusStrategy:  "structured",
			ConsensusThreshold: 0.8,
			ContinuationConfig: &core.ContinuationConfig{
				EnableDivergenceHandling: true,
				MaxExtraRounds:           2,
				MinConvergenceDelta:      0.05,
			},
			Agents: []core.AgentConfig{
				{
					Name:     "agent-1",
					Provider: "test1",
					Model:    "mock-model",
					ResponseSchema: &providers.ResponseSchema{
						Type: "object",
						Properties: map[string]providers.SchemaProperty{
							"conclusion": {Type: "string"},
							"confidence": {Type: "number"},
							"reasoning":  {Type: "array"},
							"concerns":   {Type: "array"},
						},
						Required: []string{"conclusion", "confidence", "reasoning"},
					},
				},
				{
					Name:     "agent-2",
					Provider: "test2",
					Model:    "mock-model",
					ResponseSchema: &providers.ResponseSchema{
						Type: "object",
						Properties: map[string]providers.SchemaProperty{
							"conclusion": {Type: "string"},
							"confidence": {Type: "number"},
							"reasoning":  {Type: "array"},
						},
						Required: []string{"conclusion", "confidence", "reasoning"},
					},
				},
				{
					Name:     "agent-3",
					Provider: "test3",
					Model:    "mock-model",
					ResponseSchema: &providers.ResponseSchema{
						Type: "object",
						Properties: map[string]providers.SchemaProperty{
							"conclusion": {Type: "string"},
							"confidence": {Type: "number"},
							"reasoning":  {Type: "array"},
						},
						Required: []string{"conclusion", "confidence", "reasoning"},
					},
				},
			},
		}

		result, err := orchestrator.Evaluate(context.Background(), req)

		require.NoError(t, err)
		require.NotNil(t, result)

		// Should reach consensus after continuation round
		assert.Equal(t, core.StatusConsensus, result.Status)
		assert.Equal(t, core.ConsensusReached, result.ConsensusResult.Status)
		assert.Equal(t, "Approve", result.ConsensusResult.MajorityPosition)

		// Verify continuation round was executed
		assert.Greater(t, callCount, 1, "Should have executed at least 2 rounds")
	})

	t.Run("divergence_continuation_disabled_by_default", func(t *testing.T) {
		factory := newIntMockFactory()

		factory.Register("test1", &structuredMockProvider{
			name:       "test1",
			conclusion: "Reject",
			confidence: 0.6,
			reasoning:  []string{"Reason"},
		})

		factory.Register("test2", &structuredMockProvider{
			name:       "test2",
			conclusion: "Approve",
			confidence: 0.7,
			reasoning:  []string{"Reason"},
		})

		orchestrator := core.NewDefaultOrchestrator(factory).
			WithConsensusBuilder(buildTestConsensusEngine)

		req := core.EvaluationRequest{
			Topic:              "Should we proceed?",
			ConsensusStrategy:  "structured",
			ConsensusThreshold: 0.8,
			// No ContinuationConfig - should be disabled by default
			Agents: []core.AgentConfig{
				{
					Name:     "agent-1",
					Provider: "test1",
					Model:    "mock-model",
					ResponseSchema: &providers.ResponseSchema{
						Type: "object",
						Properties: map[string]providers.SchemaProperty{
							"conclusion": {Type: "string"},
							"confidence": {Type: "number"},
							"reasoning":  {Type: "array"},
						},
						Required: []string{"conclusion", "confidence", "reasoning"},
					},
				},
				{
					Name:     "agent-2",
					Provider: "test2",
					Model:    "mock-model",
					ResponseSchema: &providers.ResponseSchema{
						Type: "object",
						Properties: map[string]providers.SchemaProperty{
							"conclusion": {Type: "string"},
							"confidence": {Type: "number"},
							"reasoning":  {Type: "array"},
						},
						Required: []string{"conclusion", "confidence", "reasoning"},
					},
				},
			},
		}

		result, err := orchestrator.Evaluate(context.Background(), req)

		require.NoError(t, err)
		require.NotNil(t, result)

		// Should NOT reach consensus (divergent)
		assert.Equal(t, core.StatusDivergent, result.Status)
		assert.NotEqual(t, core.ConsensusReached, result.ConsensusResult.Status)
	})
}

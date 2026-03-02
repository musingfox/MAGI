package consensus

import (
	"context"
	"fmt"
	"magi/pkg/core"
	"magi/pkg/providers"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makeConsensusJudgeResponse is a helper to build a judge response
func makeConsensusJudgeResponse(status, majority string, confidence float64) *providers.CompletionResponse {
	return makeJudgeResponse(status, majority, []string{"Common point"}, []string{}, []string{}, confidence, "Judge reasoning")
}

func TestHybridConsensusEngine_Strategy(t *testing.T) {
	structured := NewStructuredConsensusEngine(0.8)
	mock := &mockProvider{
		response: makeConsensusJudgeResponse("consensus_reached", "Proceed", 0.9),
	}
	judge := NewLLMJudgeEngine(mock, "mock-model", "")
	engine := NewHybridConsensusEngine(structured, judge, 0.7)

	assert.Equal(t, "hybrid", engine.Strategy())
}

func TestHybridConsensusEngine_StructuredEngineSufficient(t *testing.T) {
	// When structured engine returns high confidence, judge is NOT called
	structured := NewStructuredConsensusEngine(0.8)

	mock := &mockProvider{}
	judge := NewLLMJudgeEngine(mock, "mock-model", "")
	engine := NewHybridConsensusEngine(structured, judge, 0.7)

	ctx := context.Background()

	// All agents agree -> structured returns high confidence
	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with the plan",
				Confidence: 0.9,
				Reasoning:  []string{"Strong market demand"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with the plan",
				Confidence: 0.85,
				Reasoning:  []string{"Budget approved"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with the plan",
				Confidence: 0.8,
				Reasoning:  []string{"Low risk"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.ConsensusReached, result.Status)
	// Judge should NOT have been called
	assert.Len(t, mock.calls, 0)
	assert.Contains(t, result.Reasoning, "structured")
}

func TestHybridConsensusEngine_FallbackToJudge(t *testing.T) {
	// When structured engine returns low confidence, judge IS called
	structured := NewStructuredConsensusEngine(0.8)

	mock := &mockProvider{
		response: makeConsensusJudgeResponse("consensus_reached", "Proceed semantically", 0.85),
	}
	judge := NewLLMJudgeEngine(mock, "mock-model", "")

	// fallback threshold: if structured confidence < 0.7, use judge
	engine := NewHybridConsensusEngine(structured, judge, 0.7)

	ctx := context.Background()

	// 2/3 agree -> agreement ratio = 0.667, structured confidence = 0.667 * avg_confidence
	// avg_confidence ~= 0.85, so structured confidence = 0.667 * 0.85 = 0.567 < 0.7 -> fallback
	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with plan A",
				Confidence: 0.9,
				Reasoning:  []string{"Good opportunity"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with plan A",
				Confidence: 0.85,
				Reasoning:  []string{"Market timing"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Delay the plan",
				Confidence: 0.8,
				Reasoning:  []string{"Need more analysis"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	// Judge should have been called
	assert.Len(t, mock.calls, 1)
	// Result comes from judge
	assert.Equal(t, core.ConsensusReached, result.Status)
	assert.Contains(t, result.Reasoning, "judge")
}

func TestHybridConsensusEngine_JudgeFallsBackOnJudgeError(t *testing.T) {
	// When judge also fails, return structured result
	structured := NewStructuredConsensusEngine(0.8)

	mock := &mockProvider{
		err: fmt.Errorf("API unavailable"),
	}
	judge := NewLLMJudgeEngine(mock, "mock-model", "")
	engine := NewHybridConsensusEngine(structured, judge, 0.7)

	ctx := context.Background()

	// Low confidence scenario (2/3 agree)
	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.9,
				Reasoning:  []string{"Good"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.85,
				Reasoning:  []string{"Ready"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Delay",
				Confidence: 0.7,
				Reasoning:  []string{"Not ready"},
			},
		},
	}

	// Should return structured result even if judge fails
	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.NotNil(t, result)
	// Should note that judge failed
	assert.Contains(t, result.Reasoning, "structured")
}

func TestHybridConsensusEngine_EmptyResponses(t *testing.T) {
	structured := NewStructuredConsensusEngine(0.8)
	mock := &mockProvider{}
	judge := NewLLMJudgeEngine(mock, "mock-model", "")
	engine := NewHybridConsensusEngine(structured, judge, 0.7)

	ctx := context.Background()

	result, err := engine.DetectConsensus(ctx, []core.AgentResponse{})

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestHybridConsensusEngine_ContextCancellation(t *testing.T) {
	structured := NewStructuredConsensusEngine(0.8)
	mock := &mockProvider{}
	judge := NewLLMJudgeEngine(mock, "mock-model", "")
	engine := NewHybridConsensusEngine(structured, judge, 0.7)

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
}

func TestHybridConsensusEngine_ReasoningExplainsFallback(t *testing.T) {
	// Verify that hybrid reasoning explains why judge was used
	structured := NewStructuredConsensusEngine(0.8)

	mock := &mockProvider{
		response: makeJudgeResponse(
			"divergent",
			"No clear majority",
			[]string{},
			[]string{"Fundamentally different views"},
			[]string{"agent2", "agent3"},
			0.3,
			"Agents have very different perspectives",
		),
	}
	judge := NewLLMJudgeEngine(mock, "mock-model", "")
	engine := NewHybridConsensusEngine(structured, judge, 0.7)

	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Approach A",
				Confidence: 0.9,
				Reasoning:  []string{"Best approach"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Approach B",
				Confidence: 0.8,
				Reasoning:  []string{"Alternative approach"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Approach C",
				Confidence: 0.7,
				Reasoning:  []string{"Third approach"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.Divergent, result.Status)
	// Reasoning should mention judge was used
	assert.Contains(t, result.Reasoning, "judge")
}

func init() {
	// Ensure time package is used
	_ = time.Now()
}

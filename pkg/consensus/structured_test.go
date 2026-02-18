package consensus

import (
	"context"
	"magi/pkg/core"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStructuredConsensusEngine_Strategy(t *testing.T) {
	engine := NewStructuredConsensusEngine(0.8)
	assert.Equal(t, "structured", engine.Strategy())
}

func TestStructuredConsensusEngine_DetectConsensus_HighSimilarity(t *testing.T) {
	// Test consensus detection with high similarity (all agents agree)
	engine := NewStructuredConsensusEngine(0.8)
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should proceed with the project",
				Confidence: 0.9,
				Reasoning:  []string{"Strong market demand", "Technical feasibility confirmed", "Budget approved"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should proceed with the project",
				Confidence: 0.85,
				Reasoning:  []string{"Market demand is strong", "Budget is approved", "Technical team ready"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should proceed with the project",
				Confidence: 0.8,
				Reasoning:  []string{"Strong market demand", "Budget approved", "Low technical risk"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.ConsensusReached, result.Status)
	assert.GreaterOrEqual(t, result.Confidence, 0.8)
	assert.Contains(t, result.MajorityPosition, "proceed with the project")
	assert.NotEmpty(t, result.AgreementPoints)
	assert.Empty(t, result.OutlierAgents)
}

func TestStructuredConsensusEngine_DetectConsensus_LowSimilarity(t *testing.T) {
	// Test divergence detection with low similarity (all agents disagree)
	engine := NewStructuredConsensusEngine(0.8)
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should proceed with the project",
				Confidence: 0.9,
				Reasoning:  []string{"Strong market demand"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should delay the project",
				Confidence: 0.85,
				Reasoning:  []string{"Budget concerns", "Market uncertainty"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should cancel the project",
				Confidence: 0.8,
				Reasoning:  []string{"High technical risk", "Lack of resources"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.Divergent, result.Status)
	assert.Less(t, result.Confidence, 0.8)
	assert.NotEmpty(t, result.MajorityPosition)
	assert.NotEmpty(t, result.DivergentPoints)
}

func TestStructuredConsensusEngine_DetectConsensus_PartialConsensus(t *testing.T) {
	// Test partial consensus (2/3 agree)
	engine := NewStructuredConsensusEngine(0.8)
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should proceed with the project",
				Confidence: 0.9,
				Reasoning:  []string{"Strong market demand", "Budget approved"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should proceed with the project",
				Confidence: 0.85,
				Reasoning:  []string{"Strong market demand", "Technical feasibility"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should delay the project",
				Confidence: 0.7,
				Reasoning:  []string{"Some budget concerns", "Need more time"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.PartialConsensus, result.Status)
	assert.Contains(t, result.MajorityPosition, "proceed with the project")
	assert.Contains(t, result.OutlierAgents, "agent3")
	assert.NotEmpty(t, result.AgreementPoints)
	assert.NotEmpty(t, result.DivergentPoints)
}

func TestStructuredConsensusEngine_DetectConsensus_ThresholdVariations(t *testing.T) {
	// Test different threshold values
	tests := []struct {
		name              string
		threshold         float64
		expectedStatus    core.ConsensusStatus
		agreementRatio    float64 // 2/3 = 0.667
	}{
		{
			name:           "low threshold - consensus reached",
			threshold:      0.6,
			expectedStatus: core.ConsensusReached,
		},
		{
			name:           "medium threshold - partial consensus",
			threshold:      0.7,
			expectedStatus: core.PartialConsensus,
		},
		{
			name:           "high threshold - partial consensus",
			threshold:      0.9,
			expectedStatus: core.PartialConsensus, // 2/3 = 0.667, 0.9*0.6=0.54, so 0.667 >= 0.54
		},
	}

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with plan A",
				Confidence: 0.9,
				Reasoning:  []string{"Reason 1"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with plan A",
				Confidence: 0.85,
				Reasoning:  []string{"Reason 2"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with plan B",
				Confidence: 0.8,
				Reasoning:  []string{"Reason 3"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewStructuredConsensusEngine(tt.threshold)
			ctx := context.Background()

			result, err := engine.DetectConsensus(ctx, responses)

			require.NoError(t, err)
			assert.Equal(t, tt.expectedStatus, result.Status)
		})
	}
}

func TestStructuredConsensusEngine_DetectConsensus_MissingStructuredData(t *testing.T) {
	// Test error when structured data is missing
	engine := NewStructuredConsensusEngine(0.8)
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName:      "agent1",
			ResponseText:   "Some text response",
			StructuredData: nil, // Missing structured data
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "missing structured data")
}

func TestStructuredConsensusEngine_DetectConsensus_EmptyResponses(t *testing.T) {
	// Test error with empty responses
	engine := NewStructuredConsensusEngine(0.8)
	ctx := context.Background()

	result, err := engine.DetectConsensus(ctx, []core.AgentResponse{})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "no responses")
}

func TestStructuredConsensusEngine_DetectConsensus_SingleResponse(t *testing.T) {
	// Test with single response
	engine := NewStructuredConsensusEngine(0.8)
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.9,
				Reasoning:  []string{"Good idea"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.ConsensusReached, result.Status)
	// Confidence = agreementRatio (1.0) * avgConfidence (0.9) = 0.9
	assert.Equal(t, 0.9, result.Confidence)
}

func TestStructuredConsensusEngine_DetectConsensus_ContextCancellation(t *testing.T) {
	// Test context cancellation
	engine := NewStructuredConsensusEngine(0.8)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.9,
				Reasoning:  []string{"Good idea"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "context")
}

func TestStructuredConsensusEngine_DetectConsensus_AgreementPoints(t *testing.T) {
	// Test identification of common reasoning points
	engine := NewStructuredConsensusEngine(0.8)
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.9,
				Reasoning:  []string{"Strong market demand", "Budget approved", "Team ready"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.85,
				Reasoning:  []string{"Strong market demand", "Budget approved", "Low risk"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed",
				Confidence: 0.8,
				Reasoning:  []string{"Strong market demand", "Good timing", "Budget approved"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.ConsensusReached, result.Status)

	// Should identify "Strong market demand" and "Budget approved" as common points
	// (mentioned by all 3 agents)
	assert.GreaterOrEqual(t, len(result.AgreementPoints), 2)

	// Check for normalized versions of common reasoning
	hasMarketDemand := false
	hasBudgetApproved := false
	for _, point := range result.AgreementPoints {
		if containsNormalized(point, "market demand") {
			hasMarketDemand = true
		}
		if containsNormalized(point, "budget approved") {
			hasBudgetApproved = true
		}
	}

	assert.True(t, hasMarketDemand, "Should identify 'market demand' as agreement point")
	assert.True(t, hasBudgetApproved, "Should identify 'budget approved' as agreement point")
}

func TestStructuredConsensusEngine_DetectConsensus_ConclusionNormalization(t *testing.T) {
	// Test that conclusion normalization works (punctuation, case, whitespace)
	engine := NewStructuredConsensusEngine(0.8)
	ctx := context.Background()

	responses := []core.AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "We should PROCEED with the project!",
				Confidence: 0.9,
				Reasoning:  []string{"Reason 1"},
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "we should proceed with the project.",
				Confidence: 0.85,
				Reasoning:  []string{"Reason 2"},
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "  We Should Proceed With The Project  ",
				Confidence: 0.8,
				Reasoning:  []string{"Reason 3"},
			},
		},
	}

	result, err := engine.DetectConsensus(ctx, responses)

	require.NoError(t, err)
	assert.Equal(t, core.ConsensusReached, result.Status)
	assert.Empty(t, result.OutlierAgents) // All should agree after normalization
}

// Helper function for testing
func containsNormalized(str, substr string) bool {
	return contains(normalize(str), normalize(substr))
}

func contains(str, substr string) bool {
	return len(str) >= len(substr) && str[:len(substr)] == substr ||
		   (len(str) > len(substr) && contains(str[1:], substr))
}

func init() {
	// Ensure timestamps are set for test responses
	now := time.Now()
	_ = now
}

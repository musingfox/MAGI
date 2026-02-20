package discussion

import (
	"context"
	"magi/pkg/core"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEnrichedContextIntegration verifies the full enriched context flow
func TestEnrichedContextIntegration(t *testing.T) {
	// Setup: Create a timeline with multiple rounds
	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  "Agent1",
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.85,
				Reasoning:  []string{"Better scalability", "Easier deployment"},
				Concerns:   []string{"Operational complexity"},
				Timestamp:  time.Now(),
			},
			{
				Round:      0,
				AgentName:  "Agent2",
				Conclusion: "No, keep monolith",
				Confidence: 0.90,
				Reasoning:  []string{"Team too small", "Unclear requirements"},
				Concerns:   []string{"Migration cost"},
				Timestamp:  time.Now(),
			},
			{
				Round:      0,
				AgentName:  "Agent3",
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.75,
				Reasoning:  []string{"Future-proofing"},
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.PartialConsensus,
		MajorityPosition: "Yes, adopt microservices",
		Confidence:       0.70,
		AgreementPoints:  []string{"Need for scalability"},
		DivergentPoints:  []string{"Team readiness", "Operational costs"},
		OutlierAgents:    []string{"Agent2"},
		DivergenceAnalysis: &core.DivergenceAnalysis{
			AgreementRatio: 0.667,
			MinorityPositions: []core.MinorityPosition{
				{
					Position:   "No, keep monolith",
					AgentNames: []string{"Agent2"},
					Concerns:   []string{"Team too small", "Migration cost"},
				},
			},
			SuggestedFocus: []string{
				"Clarify team size requirements",
				"Evaluate operational complexity",
				"Define migration timeline",
			},
		},
	}

	topic := "Should we adopt microservices architecture?"
	agentNames := []string{"Agent1", "Agent2", "Agent3"}

	responses := []core.AgentResponse{
		{
			AgentName:    "Agent1",
			ResponseText: "Yes",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.85,
				Reasoning:  []string{"Better scalability", "Easier deployment"},
			},
			Timestamp: time.Now(),
		},
		{
			AgentName:    "Agent2",
			ResponseText: "No",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "No, keep monolith",
				Confidence: 0.90,
				Reasoning:  []string{"Team too small"},
			},
			Timestamp: time.Now(),
		},
		{
			AgentName:    "Agent3",
			ResponseText: "Yes",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.75,
				Reasoning:  []string{"Future-proofing"},
			},
			Timestamp: time.Now(),
		},
	}

	// Test: BuildEnrichedContextPerAgent
	contexts := BuildEnrichedContextPerAgent(agentNames, responses, topic, timeline, consensus)

	require.Len(t, contexts, 3)

	// Verify Agent1's context (non-outlier, majority position)
	assert.Contains(t, contexts["Agent1"], "Yes, adopt microservices")
	assert.Contains(t, contexts["Agent1"], "85%")
	assert.Contains(t, contexts["Agent1"], "Better scalability")
	assert.NotContains(t, contexts["Agent1"], "Your previous conclusion differed")
	assert.Contains(t, contexts["Agent1"], "partial_consensus")
	assert.Contains(t, contexts["Agent1"], "You are close to consensus")

	// Verify Agent2's context (outlier, minority position)
	assert.Contains(t, contexts["Agent2"], "No, keep monolith")
	assert.Contains(t, contexts["Agent2"], "90%")
	assert.Contains(t, contexts["Agent2"], "Team too small")
	assert.Contains(t, contexts["Agent2"], "Your previous conclusion differed from the majority")
	assert.Contains(t, contexts["Agent2"], "You are close to consensus")

	// Verify Agent3's context (non-outlier)
	assert.Contains(t, contexts["Agent3"], "Yes, adopt microservices")
	assert.Contains(t, contexts["Agent3"], "75%")
	assert.Contains(t, contexts["Agent3"], "Future-proofing")
	assert.NotContains(t, contexts["Agent3"], "Your previous conclusion differed")

	// All contexts should reference the majority position and divergent points
	for _, ctx := range contexts {
		assert.Contains(t, ctx, "Yes, adopt microservices") // majority position
		assert.Contains(t, ctx, "Team readiness")            // divergent point
		assert.Contains(t, ctx, "Operational costs")         // divergent point
		assert.Contains(t, ctx, topic)                       // original topic
	}

	// Verify minority position display
	assert.Contains(t, contexts["Agent1"], "Minority Positions")
	assert.Contains(t, contexts["Agent1"], "Agent2")
	assert.Contains(t, contexts["Agent1"], "No, keep monolith")
}

// TestEnrichedContextIntegration_NilTimelineFallback verifies fallback behavior
func TestEnrichedContextIntegration_NilTimelineFallback(t *testing.T) {
	topic := "Should we adopt microservices?"
	agentNames := []string{"Agent1", "Agent2"}

	responses := []core.AgentResponse{
		{
			AgentName:    "Agent1",
			ResponseText: "Yes",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Yes",
				Confidence: 0.85,
			},
			Timestamp: time.Now(),
		},
		{
			AgentName:    "Agent2",
			ResponseText: "No",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "No",
				Confidence: 0.90,
			},
			Timestamp: time.Now(),
		},
	}

	// No timeline provided
	contexts := BuildEnrichedContextPerAgent(agentNames, responses, topic, nil, nil)

	require.Len(t, contexts, 2)

	// Should fall back to uniform context
	uniformContext := BuildDiscussionContext(responses, topic)
	assert.Equal(t, uniformContext, contexts["Agent1"])
	assert.Equal(t, uniformContext, contexts["Agent2"])
}

// TestEnrichedContextIntegration_ContextInjection verifies context.Context injection
func TestEnrichedContextIntegration_ContextInjection(t *testing.T) {
	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  "Agent1",
				Conclusion: "Test",
				Confidence: 0.80,
				Timestamp:  time.Now(),
			},
		},
	}

	// Create a context with injected timeline
	ctx := context.Background()
	ctx = context.WithValue(ctx, core.TimelineContextKey, timeline)

	// Verify we can retrieve the timeline
	retrievedTimeline, ok := ctx.Value(core.TimelineContextKey).(*core.ObservationTimeline)
	require.True(t, ok)
	require.NotNil(t, retrievedTimeline)
	assert.Len(t, retrievedTimeline.Observations, 1)
	assert.Equal(t, "Agent1", retrievedTimeline.Observations[0].AgentName)
}

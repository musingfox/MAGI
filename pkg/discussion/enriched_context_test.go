package discussion

import (
	"magi/pkg/core"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBuildEnrichedContext_FirstAnalysis verifies first-time analysis context
func TestBuildEnrichedContext_FirstAnalysis(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices architecture?"
	agentName := "Agent1"

	// No timeline observations for this agent
	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{},
	}

	consensus := &core.ConsensusResult{
		Status:           core.Divergent,
		MajorityPosition: "Adopt microservices",
		Confidence:       0.6,
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	assert.Contains(t, context, topic)
	assert.Contains(t, context, "This is your first analysis of this topic")
	assert.NotContains(t, context, "Round")
	assert.NotContains(t, context, "You concluded")
}

// TestBuildEnrichedContext_WithHistory verifies context includes previous observation
func TestBuildEnrichedContext_WithHistory(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.85,
				Reasoning:  []string{"Better scalability", "Easier maintenance"},
				Concerns:   []string{"Increased complexity"},
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.PartialConsensus,
		MajorityPosition: "Yes, adopt microservices",
		Confidence:       0.75,
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	assert.Contains(t, context, "Round 0")
	assert.Contains(t, context, "Yes, adopt microservices")
	assert.Contains(t, context, "85%")
	assert.Contains(t, context, "Better scalability")
	assert.Contains(t, context, "Increased complexity")
}

// TestBuildEnrichedContext_PositionChanged verifies latest observation is used
func TestBuildEnrichedContext_PositionChanged(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.85,
				Reasoning:  []string{"Scalability"},
				Timestamp:  time.Now().Add(-1 * time.Hour),
			},
			{
				Round:      1,
				AgentName:  agentName,
				Conclusion: "No, keep monolith",
				Confidence: 0.70,
				Reasoning:  []string{"Team size is too small"},
				Concerns:   []string{"Operational overhead"},
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.Divergent,
		MajorityPosition: "Yes, adopt microservices",
		Confidence:       0.60,
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	// Should show latest round (1) not round 0
	assert.Contains(t, context, "Round 1")
	assert.Contains(t, context, "No, keep monolith")
	assert.Contains(t, context, "70%")
	assert.Contains(t, context, "Team size is too small")
	assert.NotContains(t, context, "Scalability")
}

// TestBuildEnrichedContext_IsOutlier verifies outlier agent receives note
func TestBuildEnrichedContext_IsOutlier(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "No, keep monolith",
				Confidence: 0.90,
				Reasoning:  []string{"Team too small"},
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.PartialConsensus,
		MajorityPosition: "Yes, adopt microservices",
		Confidence:       0.80,
		OutlierAgents:    []string{agentName}, // This agent is outlier
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	assert.Contains(t, context, "Your previous conclusion differed from the majority position")
}

// TestBuildEnrichedContext_NotOutlier verifies non-outlier does not see note
func TestBuildEnrichedContext_NotOutlier(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.85,
				Reasoning:  []string{"Scalability"},
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.PartialConsensus,
		MajorityPosition: "Yes, adopt microservices",
		Confidence:       0.80,
		OutlierAgents:    []string{"Agent2"}, // Different agent is outlier
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	assert.NotContains(t, context, "Your previous conclusion differed from the majority")
}

// TestBuildEnrichedContext_PartialConsensusGuidance verifies partial consensus guidance
func TestBuildEnrichedContext_PartialConsensusGuidance(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "Maybe",
				Confidence: 0.50,
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.PartialConsensus,
		MajorityPosition: "Yes",
		Confidence:       0.75,
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	assert.Contains(t, context, "You are close to consensus")
	assert.Contains(t, context, "Are your concerns addressed by the majority reasoning?")
	assert.Contains(t, context, "What additional evidence would change your position?")
}

// TestBuildEnrichedContext_DivergentGuidance verifies divergent guidance with suggested focus
func TestBuildEnrichedContext_DivergentGuidance(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "No",
				Confidence: 0.80,
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.Divergent,
		MajorityPosition: "Yes",
		Confidence:       0.50,
		DivergenceAnalysis: &core.DivergenceAnalysis{
			AgreementRatio: 0.50,
			SuggestedFocus: []string{
				"Clarify team size requirements",
				"Evaluate operational complexity",
				"Define migration timeline",
			},
		},
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	assert.Contains(t, context, "There is significant disagreement")
	assert.Contains(t, context, "Clarify team size requirements")
	assert.Contains(t, context, "Evaluate operational complexity")
	assert.Contains(t, context, "Define migration timeline")
}

// TestBuildEnrichedContext_WithDivergenceAnalysis verifies minority positions display
func TestBuildEnrichedContext_WithDivergenceAnalysis(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "Yes",
				Confidence: 0.80,
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.Divergent,
		MajorityPosition: "Yes",
		Confidence:       0.60,
		DivergenceAnalysis: &core.DivergenceAnalysis{
			AgreementRatio: 0.60,
			MinorityPositions: []core.MinorityPosition{
				{
					Position:   "No, keep monolith",
					AgentNames: []string{"Agent2", "Agent3"},
					Concerns:   []string{"Team too small", "High operational cost"},
				},
			},
			SuggestedFocus: []string{"Team size", "Operations"},
		},
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	assert.Contains(t, context, "Minority Positions")
	assert.Contains(t, context, "No, keep monolith")
	assert.Contains(t, context, "Agent2, Agent3")
	assert.Contains(t, context, "Team too small")
	assert.Contains(t, context, "High operational cost")
}

// TestBuildEnrichedContext_NilTimeline verifies fallback with nil timeline
func TestBuildEnrichedContext_NilTimeline(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	consensus := &core.ConsensusResult{
		Status:           core.Divergent,
		MajorityPosition: "Yes",
		Confidence:       0.60,
	}

	context := builder.BuildEnrichedContext(agentName, topic, nil, consensus)

	assert.Contains(t, context, topic)
	assert.Contains(t, context, "This is your first analysis")
	assert.Contains(t, context, "divergent")
}

// TestBuildEnrichedContext_NilConsensus verifies graceful handling of nil consensus
func TestBuildEnrichedContext_NilConsensus(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "Yes",
				Confidence: 0.80,
				Timestamp:  time.Now(),
			},
		},
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, nil)

	// Should still render, just without consensus section
	assert.Contains(t, context, topic)
	assert.Contains(t, context, "Yes")
	assert.Contains(t, context, "80%")
}

// TestBuildEnrichedContext_DifferentAgentsGetDifferentContext verifies per-agent personalization
func TestBuildEnrichedContext_DifferentAgentsGetDifferentContext(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Should we adopt microservices?"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  "Agent1",
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.85,
				Reasoning:  []string{"Scalability"},
				Timestamp:  time.Now(),
			},
			{
				Round:      0,
				AgentName:  "Agent2",
				Conclusion: "No, keep monolith",
				Confidence: 0.90,
				Reasoning:  []string{"Team too small"},
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.Divergent,
		MajorityPosition: "Yes, adopt microservices",
		Confidence:       0.55,
		OutlierAgents:    []string{"Agent2"},
	}

	context1 := builder.BuildEnrichedContext("Agent1", topic, timeline, consensus)
	context2 := builder.BuildEnrichedContext("Agent2", topic, timeline, consensus)

	// Agent1 should see their own "Yes" position
	assert.Contains(t, context1, "Yes, adopt microservices")
	assert.Contains(t, context1, "Scalability")
	assert.NotContains(t, context1, "Your previous conclusion differed")

	// Agent2 should see their own "No" position and outlier note
	assert.Contains(t, context2, "No, keep monolith")
	assert.Contains(t, context2, "Team too small")
	assert.Contains(t, context2, "Your previous conclusion differed")

	// Contexts must be different
	assert.NotEqual(t, context1, context2)
}

// TestBuildEnrichedContextPerAgent verifies map-based batch generation
func TestBuildEnrichedContextPerAgent(t *testing.T) {
	agentNames := []string{"Agent1", "Agent2", "Agent3"}
	topic := "Should we adopt microservices?"

	responses := []core.AgentResponse{
		{
			AgentName:    "Agent1",
			ResponseText: "Yes",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.85,
				Reasoning:  []string{"Scalability"},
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

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  "Agent1",
				Conclusion: "Yes, adopt microservices",
				Confidence: 0.85,
				Reasoning:  []string{"Scalability"},
				Timestamp:  time.Now(),
			},
			{
				Round:      0,
				AgentName:  "Agent2",
				Conclusion: "No, keep monolith",
				Confidence: 0.90,
				Reasoning:  []string{"Team too small"},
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
		Confidence:       0.80,
		OutlierAgents:    []string{"Agent2"},
	}

	contexts := BuildEnrichedContextPerAgent(agentNames, responses, topic, timeline, consensus)

	require.Equal(t, 3, len(contexts))

	// Each agent should have personalized context
	assert.Contains(t, contexts["Agent1"], "Yes, adopt microservices")
	assert.Contains(t, contexts["Agent1"], "Scalability")

	assert.Contains(t, contexts["Agent2"], "No, keep monolith")
	assert.Contains(t, contexts["Agent2"], "Your previous conclusion differed")

	assert.Contains(t, contexts["Agent3"], "Yes, adopt microservices")
	assert.Contains(t, contexts["Agent3"], "Future-proofing")

	// Verify all contexts contain topic
	for _, ctx := range contexts {
		assert.Contains(t, ctx, topic)
	}
}

// TestBuildEnrichedContextPerAgent_NilTimeline verifies fallback to uniform context
func TestBuildEnrichedContextPerAgent_NilTimeline(t *testing.T) {
	agentNames := []string{"Agent1", "Agent2"}
	topic := "Should we adopt microservices?"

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

	contexts := BuildEnrichedContextPerAgent(agentNames, responses, topic, nil, nil)

	require.Equal(t, 2, len(contexts))

	// Without timeline, all agents get uniform context (via BuildDiscussionContext)
	uniformContext := BuildDiscussionContext(responses, topic)
	assert.Equal(t, uniformContext, contexts["Agent1"])
	assert.Equal(t, uniformContext, contexts["Agent2"])
}

// TestTemplateRendering_SafeIndexFunc verifies safeIndex template function
func TestTemplateRendering_SafeIndexFunc(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Test topic"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "Test",
				Confidence: 0.80,
				Timestamp:  time.Now(),
			},
		},
	}

	// Consensus with only 1 suggested focus (less than 3)
	consensus := &core.ConsensusResult{
		Status:           core.Divergent,
		MajorityPosition: "Test",
		Confidence:       0.50,
		DivergenceAnalysis: &core.DivergenceAnalysis{
			AgreementRatio: 0.50,
			SuggestedFocus: []string{"Only one focus point"},
		},
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	// Should not panic, should use fallback text
	assert.Contains(t, context, "Only one focus point")
	assert.Contains(t, context, "Consider the key disagreements carefully")
}

// TestTemplateRendering_EmptyArrays verifies template handles empty arrays gracefully
func TestTemplateRendering_EmptyArrays(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Test topic"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round:      0,
				AgentName:  agentName,
				Conclusion: "Test",
				Confidence: 0.80,
				Reasoning:  []string{}, // empty
				Concerns:   []string{}, // empty
				Timestamp:  time.Now(),
			},
		},
	}

	consensus := &core.ConsensusResult{
		Status:           core.PartialConsensus,
		MajorityPosition: "Test",
		Confidence:       0.75,
		AgreementPoints:  []string{}, // empty
		DivergentPoints:  []string{}, // empty
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	// Should render without crashing
	assert.Contains(t, context, topic)
	assert.Contains(t, context, "Test")
	assert.Contains(t, context, "80%")
}

// TestContextData_AgreementRatioDisplay verifies percentage conversion
func TestContextData_AgreementRatioDisplay(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Test topic"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{},
	}

	consensus := &core.ConsensusResult{
		Status:           core.PartialConsensus,
		MajorityPosition: "Test",
		Confidence:       0.753, // Should display as percentage
		DivergenceAnalysis: &core.DivergenceAnalysis{
			AgreementRatio: 0.753,
		},
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	// Should show as percentage (75%)
	assert.Contains(t, context, "75%")
}

// TestBuildContextData_MinorityPositionFormatting verifies comma-separated agents
func TestBuildContextData_MinorityPositionFormatting(t *testing.T) {
	builder := NewEnrichedContextBuilder()

	topic := "Test topic"
	agentName := "Agent1"

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{},
	}

	consensus := &core.ConsensusResult{
		Status:           core.Divergent,
		MajorityPosition: "Yes",
		Confidence:       0.55,
		DivergenceAnalysis: &core.DivergenceAnalysis{
			AgreementRatio: 0.55,
			MinorityPositions: []core.MinorityPosition{
				{
					Position:   "No",
					AgentNames: []string{"Agent2", "Agent3", "Agent4"},
					Concerns:   []string{"Concern A", "Concern B"},
				},
			},
			SuggestedFocus: []string{"Focus 1", "Focus 2", "Focus 3"},
		},
	}

	context := builder.BuildEnrichedContext(agentName, topic, timeline, consensus)

	// Should have comma-separated agent names
	assert.Contains(t, context, "Agent2, Agent3, Agent4")
	// Should list concerns
	lines := strings.Split(context, "\n")
	concernLineFound := false
	for _, line := range lines {
		if strings.Contains(line, "Concern A") && strings.Contains(line, "Concern B") {
			concernLineFound = true
			break
		}
	}
	assert.True(t, concernLineFound, "Should display all concerns")
}

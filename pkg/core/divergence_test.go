package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test cases for DivergenceAnalyzer

func TestAnalyzeDivergence_PartialConsensus(t *testing.T) {
	// Arrange: 3 agents: 2 agree "Approve", 1 says "Reject"
	responses := []AgentResponse{
		{
			AgentName: "Agent1",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Approve",
				Confidence: 0.9,
				Concerns:   []string{},
			},
		},
		{
			AgentName: "Agent2",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Approve",
				Confidence: 0.85,
				Concerns:   []string{},
			},
		},
		{
			AgentName: "Agent3",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Reject",
				Confidence: 0.7,
				Concerns:   []string{"Security risk", "Performance issue"},
			},
		},
	}

	consensus := &ConsensusResult{
		Status:           PartialConsensus,
		MajorityPosition: "Approve",
		OutlierAgents:    []string{"Agent3"},
		DivergentPoints:  []string{"Security concerns"},
	}

	analyzer := NewDivergenceAnalyzer()

	// Act
	analysis := analyzer.AnalyzeDivergence(responses, consensus)

	// Assert
	require.NotNil(t, analysis)
	assert.Len(t, analysis.MinorityPositions, 1)
	assert.Equal(t, "Reject", analysis.MinorityPositions[0].Position)
	assert.Equal(t, []string{"Agent3"}, analysis.MinorityPositions[0].AgentNames)
	assert.Contains(t, analysis.MinorityPositions[0].Concerns, "Security risk")
	assert.Contains(t, analysis.MinorityPositions[0].Concerns, "Performance issue")
	assert.InDelta(t, 0.67, analysis.AgreementRatio, 0.01)
}

func TestAnalyzeDivergence_Divergent(t *testing.T) {
	// Arrange: 3 agents: all different conclusions
	responses := []AgentResponse{
		{
			AgentName: "Agent1",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Approve",
				Confidence: 0.6,
			},
		},
		{
			AgentName: "Agent2",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Reject",
				Confidence: 0.7,
			},
		},
		{
			AgentName: "Agent3",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Defer",
				Confidence: 0.5,
			},
		},
	}

	consensus := &ConsensusResult{
		Status:           Divergent,
		MajorityPosition: "Approve",
		OutlierAgents:    []string{"Agent2", "Agent3"},
	}

	analyzer := NewDivergenceAnalyzer()

	// Act
	analysis := analyzer.AnalyzeDivergence(responses, consensus)

	// Assert
	require.NotNil(t, analysis)
	assert.Len(t, analysis.MinorityPositions, 2)
	assert.InDelta(t, 0.33, analysis.AgreementRatio, 0.01)
}

func TestAnalyzeDivergence_NilConsensus(t *testing.T) {
	responses := []AgentResponse{
		{AgentName: "Agent1", ResponseText: "Test"},
	}

	analyzer := NewDivergenceAnalyzer()
	analysis := analyzer.AnalyzeDivergence(responses, nil)

	assert.Nil(t, analysis)
}

func TestAnalyzeDivergence_EmptyResponses(t *testing.T) {
	consensus := &ConsensusResult{Status: Divergent}

	analyzer := NewDivergenceAnalyzer()
	analysis := analyzer.AnalyzeDivergence([]AgentResponse{}, consensus)

	assert.Nil(t, analysis)
}

func TestAnalyzeDivergence_WithConcernsAndAlternatives(t *testing.T) {
	responses := []AgentResponse{
		{
			AgentName: "Agent1",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Approve",
				Confidence: 0.9,
			},
		},
		{
			AgentName: "Agent2",
			StructuredData: &AgentStructuredResponse{
				Conclusion:   "Reject",
				Confidence:   0.8,
				Concerns:     []string{"Data privacy", "Cost overrun"},
				Alternatives: []string{"Use alternative vendor", "Delay project"},
			},
		},
		{
			AgentName: "Agent3",
			StructuredData: &AgentStructuredResponse{
				Conclusion:   "Reject",
				Confidence:   0.75,
				Concerns:     []string{"Cost overrun", "Timeline risk"},
				Alternatives: []string{"Delay project"},
			},
		},
	}

	consensus := &ConsensusResult{
		Status:           PartialConsensus,
		MajorityPosition: "Reject",
		OutlierAgents:    []string{"Agent1"},
	}

	analyzer := NewDivergenceAnalyzer()
	analysis := analyzer.AnalyzeDivergence(responses, consensus)

	require.NotNil(t, analysis)
	// Agent2 and Agent3 both say "Reject" - should be grouped
	assert.Len(t, analysis.MinorityPositions, 1)

	mp := analysis.MinorityPositions[0]
	assert.Equal(t, "Approve", mp.Position)
	assert.Contains(t, mp.AgentNames, "Agent1")
}

func TestAnalyzeDivergence_SuggestedFocus(t *testing.T) {
	responses := []AgentResponse{
		{
			AgentName: "Agent1",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Approve",
				Confidence: 0.9,
			},
		},
		{
			AgentName: "Agent2",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Reject",
				Confidence: 0.8,
				Concerns:   []string{"Security risk"},
			},
		},
	}

	consensus := &ConsensusResult{
		Status:          PartialConsensus,
		OutlierAgents:   []string{"Agent2"},
		DivergentPoints: []string{"Implementation approach", "Security concerns", "Cost estimation"},
	}

	analyzer := NewDivergenceAnalyzer()
	analysis := analyzer.AnalyzeDivergence(responses, consensus)

	require.NotNil(t, analysis)
	assert.NotEmpty(t, analysis.SuggestedFocus)
	// Should include divergent points and/or concerns
	assert.LessOrEqual(t, len(analysis.SuggestedFocus), 3)
}

func TestCalculateConfidenceSpread(t *testing.T) {
	responses := []AgentResponse{
		{
			AgentName: "Agent1",
			StructuredData: &AgentStructuredResponse{
				Confidence: 0.5,
			},
		},
		{
			AgentName: "Agent2",
			StructuredData: &AgentStructuredResponse{
				Confidence: 0.7,
			},
		},
		{
			AgentName: "Agent3",
			StructuredData: &AgentStructuredResponse{
				Confidence: 0.9,
			},
		},
	}

	spread := calculateConfidenceSpread(responses)
	assert.InDelta(t, 0.4, spread, 0.01)
}

func TestCalculateConfidenceSpread_NoStructuredData(t *testing.T) {
	responses := []AgentResponse{
		{AgentName: "Agent1", ResponseText: "Test"},
		{AgentName: "Agent2", ResponseText: "Test"},
	}

	spread := calculateConfidenceSpread(responses)
	assert.Equal(t, 0.0, spread)
}

// Test cases for DivergenceContinuator

func TestShouldContinue_FirstRound(t *testing.T) {
	config := &ContinuationConfig{
		EnableDivergenceHandling: true,
		MaxExtraRounds:           3,
		MinConvergenceDelta:      0.05,
	}

	consensus := &ConsensusResult{
		Status:     PartialConsensus,
		Confidence: 0.6,
	}

	continuator := NewDivergenceContinuator(config)
	should := continuator.ShouldContinue(consensus, 0)

	assert.True(t, should)
}

func TestShouldContinue_ConsensusReached(t *testing.T) {
	config := &ContinuationConfig{
		EnableDivergenceHandling: true,
		MaxExtraRounds:           3,
	}

	consensus := &ConsensusResult{
		Status: ConsensusReached,
	}

	continuator := NewDivergenceContinuator(config)
	should := continuator.ShouldContinue(consensus, 0)

	assert.False(t, should)
}

func TestShouldContinue_MaxRoundsExceeded(t *testing.T) {
	config := &ContinuationConfig{
		EnableDivergenceHandling: true,
		MaxExtraRounds:           2,
	}

	consensus := &ConsensusResult{
		Status:     PartialConsensus,
		Confidence: 0.6,
	}

	continuator := NewDivergenceContinuator(config)

	// First round
	continuator.ShouldContinue(consensus, 0)
	// Second round
	continuator.ShouldContinue(consensus, 1)
	// Third round - should be false (exceeded max)
	should := continuator.ShouldContinue(consensus, 2)

	assert.False(t, should)
}

func TestShouldContinue_ConvergenceStalling(t *testing.T) {
	config := &ContinuationConfig{
		EnableDivergenceHandling: true,
		MaxExtraRounds:           5,
		MinConvergenceDelta:      0.05,
	}

	continuator := NewDivergenceContinuator(config)

	// First check - baseline
	consensus1 := &ConsensusResult{
		Status:     PartialConsensus,
		Confidence: 0.6,
	}
	continuator.ShouldContinue(consensus1, 0)

	// Second check - no improvement
	consensus2 := &ConsensusResult{
		Status:     PartialConsensus,
		Confidence: 0.61, // Only 0.01 improvement, below MinConvergenceDelta
	}
	should := continuator.ShouldContinue(consensus2, 1)

	assert.False(t, should, "Should stop when convergence is stalling")
}

func TestShouldContinue_ConvergenceImproving(t *testing.T) {
	config := &ContinuationConfig{
		EnableDivergenceHandling: true,
		MaxExtraRounds:           5,
		MinConvergenceDelta:      0.05,
	}

	continuator := NewDivergenceContinuator(config)

	// First check
	consensus1 := &ConsensusResult{
		Status:     PartialConsensus,
		Confidence: 0.6,
	}
	continuator.ShouldContinue(consensus1, 0)

	// Second check - good improvement
	consensus2 := &ConsensusResult{
		Status:     PartialConsensus,
		Confidence: 0.7, // 0.1 improvement
	}
	should := continuator.ShouldContinue(consensus2, 1)

	assert.True(t, should, "Should continue when convergence is improving")
}

func TestShouldContinue_Disabled(t *testing.T) {
	config := &ContinuationConfig{
		EnableDivergenceHandling: false,
		MaxExtraRounds:           3,
	}

	consensus := &ConsensusResult{
		Status: PartialConsensus,
	}

	continuator := NewDivergenceContinuator(config)
	should := continuator.ShouldContinue(consensus, 0)

	assert.False(t, should)
}

func TestShouldContinue_NilConfig(t *testing.T) {
	consensus := &ConsensusResult{
		Status: PartialConsensus,
	}

	continuator := NewDivergenceContinuator(nil)
	should := continuator.ShouldContinue(consensus, 0)

	assert.False(t, should)
}

func TestShouldContinue_NilConsensus(t *testing.T) {
	config := &ContinuationConfig{
		EnableDivergenceHandling: true,
	}

	continuator := NewDivergenceContinuator(config)
	should := continuator.ShouldContinue(nil, 0)

	assert.False(t, should)
}

// Test cases for BuildFocusedContext

func TestBuildFocusedContext_WithAnalysis(t *testing.T) {
	topic := "Should we adopt microservices architecture?"

	analysis := &DivergenceAnalysis{
		MinorityPositions: []MinorityPosition{
			{
				Position:   "Reject - stick with monolith",
				AgentNames: []string{"Agent2"},
				Concerns:   []string{"Migration complexity", "Team readiness"},
			},
		},
		SuggestedFocus: []string{
			"Migration strategy",
			"Team skills gap",
		},
		AgreementRatio: 0.67,
	}

	consensus := &ConsensusResult{
		Status:           PartialConsensus,
		MajorityPosition: "Approve microservices",
		Confidence:       0.7,
	}

	context := BuildFocusedContext(topic, analysis, consensus)

	assert.Contains(t, context, topic)
	assert.Contains(t, context, "partial_consensus")
	assert.Contains(t, context, "Approve microservices")
	assert.Contains(t, context, "Migration strategy")
	assert.Contains(t, context, "Team skills gap")
	assert.Contains(t, context, "Agent2")
	assert.Contains(t, context, "Migration complexity")
}

func TestBuildFocusedContext_NilAnalysis(t *testing.T) {
	topic := "Test topic"
	consensus := &ConsensusResult{
		Status:           Divergent,
		MajorityPosition: "Position A",
		Confidence:       0.5,
	}

	context := BuildFocusedContext(topic, nil, consensus)

	assert.Contains(t, context, topic)
	assert.Contains(t, context, "divergent")
	assert.Contains(t, context, "Position A")
}

func TestBuildFocusedContext_NilConsensus(t *testing.T) {
	topic := "Test topic"
	analysis := &DivergenceAnalysis{
		SuggestedFocus: []string{"Point 1", "Point 2"},
	}

	context := BuildFocusedContext(topic, analysis, nil)

	assert.Contains(t, context, topic)
	assert.Contains(t, context, "Point 1")
	assert.Contains(t, context, "Point 2")
}

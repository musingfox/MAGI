package core

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewObservationRecorder(t *testing.T) {
	recorder := NewObservationRecorder()

	require.NotNil(t, recorder)
	assert.NotNil(t, recorder.timeline.Observations)
	assert.NotNil(t, recorder.timeline.ConsensusHistory)
	assert.NotNil(t, recorder.timeline.PositionChanges)
	assert.Empty(t, recorder.timeline.Observations)
	assert.Empty(t, recorder.timeline.ConsensusHistory)
	assert.Empty(t, recorder.timeline.PositionChanges)
}

func TestRecordRound_InitialRound(t *testing.T) {
	recorder := NewObservationRecorder()

	now := time.Now()
	responses := []AgentResponse{
		{
			AgentName:     "agent1",
			ResponseText:  "Answer A",
			Timestamp:     now,
			ExecutionTime: 100 * time.Millisecond,
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.9,
				Reasoning:  []string{"reason 1", "reason 2"},
			},
		},
		{
			AgentName:     "agent2",
			ResponseText:  "Answer B",
			Timestamp:     now.Add(10 * time.Millisecond),
			ExecutionTime: 120 * time.Millisecond,
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer B",
				Confidence: 0.7,
				Reasoning:  []string{"reason 3"},
			},
		},
	}

	recorder.RecordRound(0, responses, nil)

	timeline := recorder.GetTimeline()
	require.Len(t, timeline.Observations, 2)

	// Check first observation
	obs1 := timeline.Observations[0]
	assert.Equal(t, 0, obs1.Round)
	assert.Equal(t, "agent1", obs1.AgentName)
	assert.Equal(t, "Answer A", obs1.Conclusion)
	assert.Equal(t, 0.9, obs1.Confidence)
	assert.Equal(t, []string{"reason 1", "reason 2"}, obs1.Reasoning)
	assert.Nil(t, obs1.PositionChange, "round 0 should have no position change")
	assert.Empty(t, obs1.Error)

	// Check second observation
	obs2 := timeline.Observations[1]
	assert.Equal(t, 0, obs2.Round)
	assert.Equal(t, "agent2", obs2.AgentName)
	assert.Nil(t, obs2.PositionChange, "round 0 should have no position change")
}

func TestRecordRound_WithStructuredData(t *testing.T) {
	recorder := NewObservationRecorder()

	responses := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "raw text",
			Timestamp:    time.Now(),
			StructuredData: &AgentStructuredResponse{
				Conclusion:   "Structured conclusion",
				Confidence:   0.85,
				Reasoning:    []string{"reason A"},
				Concerns:     []string{"concern 1", "concern 2"},
				Alternatives: []string{"alternative 1"},
			},
		},
	}

	recorder.RecordRound(0, responses, nil)

	timeline := recorder.GetTimeline()
	require.Len(t, timeline.Observations, 1)

	obs := timeline.Observations[0]
	assert.Equal(t, "Structured conclusion", obs.Conclusion)
	assert.Equal(t, []string{"concern 1", "concern 2"}, obs.Concerns)
	assert.Equal(t, []string{"alternative 1"}, obs.Alternatives)
}

func TestRecordRound_WithoutStructuredData(t *testing.T) {
	recorder := NewObservationRecorder()

	responses := []AgentResponse{
		{
			AgentName:      "agent1",
			ResponseText:   "Plain text response",
			Timestamp:      time.Now(),
			StructuredData: nil,
		},
	}

	recorder.RecordRound(0, responses, nil)

	timeline := recorder.GetTimeline()
	require.Len(t, timeline.Observations, 1)

	obs := timeline.Observations[0]
	assert.Equal(t, "Plain text response", obs.Conclusion)
	assert.Equal(t, 0.0, obs.Confidence, "should default to zero")
}

func TestRecordRound_DiscussionRound_PositionChanged(t *testing.T) {
	recorder := NewObservationRecorder()

	// Round 0
	round0 := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "Answer A",
			Timestamp:    time.Now(),
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.8,
			},
		},
	}
	recorder.RecordRound(0, round0, nil)

	// Round 1 - position changed
	round1 := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "Answer B",
			Timestamp:    time.Now(),
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer B",
				Confidence: 0.9,
			},
		},
	}
	recorder.RecordRound(1, round1, nil)

	timeline := recorder.GetTimeline()
	require.Len(t, timeline.Observations, 2)

	obs1 := timeline.Observations[1]
	require.NotNil(t, obs1.PositionChange)
	assert.True(t, obs1.PositionChange.Changed)
	assert.Equal(t, "Answer A", obs1.PositionChange.PreviousConclusion)
	assert.Equal(t, "Answer B", obs1.PositionChange.CurrentConclusion)
	assert.InDelta(t, 0.1, obs1.PositionChange.ConfidenceDelta, 0.001)

	// Check position changes map
	assert.Len(t, timeline.PositionChanges["agent1"], 1)
}

func TestRecordRound_DiscussionRound_PositionUnchanged(t *testing.T) {
	recorder := NewObservationRecorder()

	// Round 0
	round0 := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "Answer A",
			Timestamp:    time.Now(),
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.8,
			},
		},
	}
	recorder.RecordRound(0, round0, nil)

	// Round 1 - same conclusion
	round1 := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "Answer A",
			Timestamp:    time.Now(),
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.85,
			},
		},
	}
	recorder.RecordRound(1, round1, nil)

	timeline := recorder.GetTimeline()
	obs1 := timeline.Observations[1]
	require.NotNil(t, obs1.PositionChange)
	assert.False(t, obs1.PositionChange.Changed)
	assert.InDelta(t, 0.05, obs1.PositionChange.ConfidenceDelta, 0.001)
}

func TestRecordRound_WithConsensus(t *testing.T) {
	recorder := NewObservationRecorder()

	responses := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "Answer A",
			Timestamp:    time.Now(),
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.9,
			},
		},
		{
			AgentName:    "agent2",
			ResponseText: "Answer A",
			Timestamp:    time.Now(),
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.85,
			},
		},
	}

	consensus := &ConsensusResult{
		Status:           ConsensusReached,
		Confidence:       0.875,
		MajorityPosition: "Answer A",
		OutlierAgents:    []string{},
	}

	recorder.RecordRound(0, responses, consensus)

	timeline := recorder.GetTimeline()
	require.Len(t, timeline.ConsensusHistory, 1)

	evo := timeline.ConsensusHistory[0]
	assert.Equal(t, 0, evo.Round)
	assert.Equal(t, ConsensusReached, evo.Status)
	assert.Equal(t, 0.875, evo.Confidence)
	assert.Equal(t, "Answer A", evo.MajorityPosition)
	assert.Equal(t, 0, evo.OutlierCount)
	assert.Equal(t, 1.0, evo.AgreementRatio)
	assert.Equal(t, "initial", evo.ConvergenceTrend)
}

func TestDetectPositionChange(t *testing.T) {
	tests := []struct {
		name                string
		prev                AgentObservation
		current             AgentObservation
		expectedChanged     bool
		expectedConfDelta   float64
	}{
		{
			name: "position changed",
			prev: AgentObservation{
				Conclusion: "Answer A",
				Confidence: 0.8,
			},
			current: AgentObservation{
				Conclusion: "Answer B",
				Confidence: 0.9,
			},
			expectedChanged:   true,
			expectedConfDelta: 0.1,
		},
		{
			name: "position unchanged",
			prev: AgentObservation{
				Conclusion: "Answer A",
				Confidence: 0.8,
			},
			current: AgentObservation{
				Conclusion: "Answer A",
				Confidence: 0.85,
			},
			expectedChanged:   false,
			expectedConfDelta: 0.05,
		},
		{
			name: "case insensitive comparison",
			prev: AgentObservation{
				Conclusion: "answer a",
				Confidence: 0.8,
			},
			current: AgentObservation{
				Conclusion: "ANSWER A",
				Confidence: 0.9,
			},
			expectedChanged:   false,
			expectedConfDelta: 0.1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			change := detectPositionChange(tt.prev, tt.current)
			assert.Equal(t, tt.expectedChanged, change.Changed)
			assert.InDelta(t, tt.expectedConfDelta, change.ConfidenceDelta, 0.001)
		})
	}
}

func TestCalculateAgreementRatio(t *testing.T) {
	tests := []struct {
		name            string
		responses       []AgentResponse
		expectedRatio   float64
	}{
		{
			name:            "empty responses",
			responses:       []AgentResponse{},
			expectedRatio:   0.0,
		},
		{
			name: "full agreement",
			responses: []AgentResponse{
				{
					AgentName: "agent1",
					StructuredData: &AgentStructuredResponse{
						Conclusion: "Answer A",
					},
				},
				{
					AgentName: "agent2",
					StructuredData: &AgentStructuredResponse{
						Conclusion: "Answer A",
					},
				},
				{
					AgentName: "agent3",
					StructuredData: &AgentStructuredResponse{
						Conclusion: "Answer A",
					},
				},
			},
			expectedRatio: 1.0,
		},
		{
			name: "majority agreement",
			responses: []AgentResponse{
				{
					AgentName: "agent1",
					StructuredData: &AgentStructuredResponse{
						Conclusion: "Answer A",
					},
				},
				{
					AgentName: "agent2",
					StructuredData: &AgentStructuredResponse{
						Conclusion: "Answer A",
					},
				},
				{
					AgentName: "agent3",
					StructuredData: &AgentStructuredResponse{
						Conclusion: "Answer B",
					},
				},
			},
			expectedRatio: 2.0 / 3.0,
		},
		{
			name: "no structured data fallback to ResponseText",
			responses: []AgentResponse{
				{
					AgentName:    "agent1",
					ResponseText: "Answer A",
				},
				{
					AgentName:    "agent2",
					ResponseText: "Answer A",
				},
			},
			expectedRatio: 1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ratio := calculateAgreementRatio(tt.responses)
			assert.InDelta(t, tt.expectedRatio, ratio, 0.001)
		})
	}
}

func TestDetectConvergenceTrend(t *testing.T) {
	tests := []struct {
		name            string
		prevRatio       float64
		currentRatio    float64
		expectedTrend   string
	}{
		{
			name:          "improving",
			prevRatio:     0.6,
			currentRatio:  0.8,
			expectedTrend: "improving",
		},
		{
			name:          "diverging",
			prevRatio:     0.8,
			currentRatio:  0.5,
			expectedTrend: "diverging",
		},
		{
			name:          "stalling - small positive change",
			prevRatio:     0.7,
			currentRatio:  0.72,
			expectedTrend: "stalling",
		},
		{
			name:          "stalling - no change",
			prevRatio:     0.7,
			currentRatio:  0.7,
			expectedTrend: "stalling",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trend := detectConvergenceTrend(tt.prevRatio, tt.currentRatio)
			assert.Equal(t, tt.expectedTrend, trend)
		})
	}
}

func TestFinalize_ConvergenceMetrics(t *testing.T) {
	recorder := NewObservationRecorder()

	// Round 0 - initial divergence
	round0 := []AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.7,
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer B",
				Confidence: 0.6,
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer C",
				Confidence: 0.5,
			},
		},
	}
	consensus0 := &ConsensusResult{
		Status:           Divergent,
		Confidence:       0.0,
		MajorityPosition: "",
		OutlierAgents:    []string{"agent2", "agent3"},
	}
	recorder.RecordRound(0, round0, consensus0)

	// Round 1 - improving
	round1 := []AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.8,
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.75,
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer B",
				Confidence: 0.6,
			},
		},
	}
	consensus1 := &ConsensusResult{
		Status:           PartialConsensus,
		Confidence:       0.77,
		MajorityPosition: "Answer A",
		OutlierAgents:    []string{"agent3"},
	}
	recorder.RecordRound(1, round1, consensus1)

	// Round 2 - consensus reached
	round2 := []AgentResponse{
		{
			AgentName: "agent1",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.85,
			},
		},
		{
			AgentName: "agent2",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.9,
			},
		},
		{
			AgentName: "agent3",
			StructuredData: &AgentStructuredResponse{
				Conclusion: "Answer A",
				Confidence: 0.8,
			},
		},
	}
	consensus2 := &ConsensusResult{
		Status:           ConsensusReached,
		Confidence:       0.85,
		MajorityPosition: "Answer A",
		OutlierAgents:    []string{},
	}
	recorder.RecordRound(2, round2, consensus2)

	recorder.Finalize()

	timeline := recorder.GetTimeline()
	require.NotNil(t, timeline.ConvergenceMetrics)

	metrics := timeline.ConvergenceMetrics
	assert.InDelta(t, 1.0/3.0, metrics.InitialAgreementRatio, 0.001)
	assert.Equal(t, 1.0, metrics.FinalAgreementRatio)
	assert.InDelta(t, 2.0/3.0, metrics.AgreementDelta, 0.001)
	assert.Equal(t, 2, metrics.RoundsToConverge)
	assert.True(t, metrics.AgentsConverged > 0)
}

func TestFinalize_NoHistory(t *testing.T) {
	recorder := NewObservationRecorder()

	// Record observations but no consensus
	responses := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "Answer A",
			Timestamp:    time.Now(),
		},
	}
	recorder.RecordRound(0, responses, nil)

	recorder.Finalize()

	timeline := recorder.GetTimeline()
	assert.Nil(t, timeline.ConvergenceMetrics, "should be nil when no consensus history")
}

func TestGetTimeline(t *testing.T) {
	recorder := NewObservationRecorder()

	responses := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "Answer A",
			Timestamp:    time.Now(),
		},
	}
	recorder.RecordRound(0, responses, nil)

	timeline1 := recorder.GetTimeline()
	timeline2 := recorder.GetTimeline()

	// Should return reference to same timeline
	assert.Equal(t, timeline1, timeline2)
	assert.Len(t, timeline1.Observations, 1)
}

func TestRecordRound_WithError(t *testing.T) {
	recorder := NewObservationRecorder()

	responses := []AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "",
			Timestamp:    time.Now(),
			Error:        "execution timeout",
		},
	}

	recorder.RecordRound(0, responses, nil)

	timeline := recorder.GetTimeline()
	require.Len(t, timeline.Observations, 1)

	obs := timeline.Observations[0]
	assert.Equal(t, "execution timeout", obs.Error)
}

func TestRestoreTimeline(t *testing.T) {
	t.Run("restore valid timeline with all data", func(t *testing.T) {
		// Create recorder and record some data
		recorder1 := NewObservationRecorder()

		round0 := []AgentResponse{
			{
				AgentName:    "agent1",
				ResponseText: "Answer A",
				Timestamp:    time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer A",
					Confidence: 0.7,
					Reasoning:  []string{"reason 1"},
				},
			},
			{
				AgentName:    "agent2",
				ResponseText: "Answer B",
				Timestamp:    time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer B",
					Confidence: 0.6,
					Reasoning:  []string{"reason 2"},
				},
			},
		}
		consensus0 := &ConsensusResult{
			Status:           Divergent,
			Confidence:       0.0,
			MajorityPosition: "",
			OutlierAgents:    []string{"agent2"},
		}
		recorder1.RecordRound(0, round0, consensus0)

		round1 := []AgentResponse{
			{
				AgentName:    "agent1",
				ResponseText: "Answer A",
				Timestamp:    time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer A",
					Confidence: 0.8,
					Reasoning:  []string{"reason 1"},
				},
			},
			{
				AgentName:    "agent2",
				ResponseText: "Answer A",
				Timestamp:    time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer A",
					Confidence: 0.75,
					Reasoning:  []string{"reason 2"},
				},
			},
		}
		consensus1 := &ConsensusResult{
			Status:           ConsensusReached,
			Confidence:       0.77,
			MajorityPosition: "Answer A",
			OutlierAgents:    []string{},
		}
		recorder1.RecordRound(1, round1, consensus1)
		recorder1.Finalize()

		savedTimeline := recorder1.GetTimeline()

		// Create new recorder and restore
		recorder2 := NewObservationRecorder()
		recorder2.RestoreTimeline(savedTimeline)

		restoredTimeline := recorder2.GetTimeline()

		// Verify observations restored
		require.Len(t, restoredTimeline.Observations, 4)
		assert.Equal(t, savedTimeline.Observations, restoredTimeline.Observations)

		// Verify consensus history restored
		require.Len(t, restoredTimeline.ConsensusHistory, 2)
		assert.Equal(t, savedTimeline.ConsensusHistory, restoredTimeline.ConsensusHistory)

		// Verify position changes restored
		assert.Equal(t, savedTimeline.PositionChanges, restoredTimeline.PositionChanges)
		assert.Len(t, restoredTimeline.PositionChanges["agent1"], 1)
		assert.Len(t, restoredTimeline.PositionChanges["agent2"], 1)

		// Verify convergence metrics restored
		assert.Equal(t, savedTimeline.ConvergenceMetrics, restoredTimeline.ConvergenceMetrics)
	})

	t.Run("restore with nil timeline", func(t *testing.T) {
		recorder := NewObservationRecorder()

		// Record some initial data
		responses := []AgentResponse{
			{
				AgentName:    "agent1",
				ResponseText: "Answer A",
				Timestamp:    time.Now(),
			},
		}
		recorder.RecordRound(0, responses, nil)

		// Restore with nil - should not crash
		recorder.RestoreTimeline(nil)

		timeline := recorder.GetTimeline()
		// Original observations should be unchanged
		assert.Len(t, timeline.Observations, 1)
	})

	t.Run("rebuilds previousRound map correctly", func(t *testing.T) {
		// Create timeline with multiple rounds
		recorder1 := NewObservationRecorder()

		round0 := []AgentResponse{
			{
				AgentName: "agent1",
				Timestamp: time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer A",
					Confidence: 0.7,
				},
			},
			{
				AgentName: "agent2",
				Timestamp: time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer B",
					Confidence: 0.6,
				},
			},
		}
		recorder1.RecordRound(0, round0, nil)

		round1 := []AgentResponse{
			{
				AgentName: "agent1",
				Timestamp: time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer A",
					Confidence: 0.8,
				},
			},
			{
				AgentName: "agent2",
				Timestamp: time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer A",
					Confidence: 0.75,
				},
			},
		}
		recorder1.RecordRound(1, round1, nil)

		savedTimeline := recorder1.GetTimeline()

		// Create new recorder and restore
		recorder2 := NewObservationRecorder()
		recorder2.RestoreTimeline(savedTimeline)

		// Now record round 2 - should detect position changes from round 1
		round2 := []AgentResponse{
			{
				AgentName: "agent1",
				Timestamp: time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer B",
					Confidence: 0.85,
				},
			},
			{
				AgentName: "agent2",
				Timestamp: time.Now(),
				StructuredData: &AgentStructuredResponse{
					Conclusion: "Answer A",
					Confidence: 0.8,
				},
			},
		}
		recorder2.RecordRound(2, round2, nil)

		timeline := recorder2.GetTimeline()

		// Verify round 2 position changes are detected (based on round 1)
		require.Len(t, timeline.Observations, 6) // 2 agents × 3 rounds

		round2Obs := timeline.Observations[4:6]
		for _, obs := range round2Obs {
			require.NotNil(t, obs.PositionChange, "round 2 should detect changes from round 1")
			if obs.AgentName == "agent1" {
				assert.True(t, obs.PositionChange.Changed, "agent1 changed from A to B")
				assert.Equal(t, "Answer A", obs.PositionChange.PreviousConclusion)
				assert.Equal(t, "Answer B", obs.PositionChange.CurrentConclusion)
			} else {
				assert.False(t, obs.PositionChange.Changed, "agent2 stayed at A")
			}
		}
	})

	t.Run("restore empty timeline", func(t *testing.T) {
		recorder := NewObservationRecorder()

		emptyTimeline := &ObservationTimeline{
			Observations:     []AgentObservation{},
			ConsensusHistory: []ConsensusEvolution{},
			PositionChanges:  map[string][]PositionChange{},
		}

		recorder.RestoreTimeline(emptyTimeline)

		timeline := recorder.GetTimeline()
		assert.Empty(t, timeline.Observations)
		assert.Empty(t, timeline.ConsensusHistory)
		assert.Empty(t, timeline.PositionChanges)
	})
}

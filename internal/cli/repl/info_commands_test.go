package repl

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/pkg/config"
	"magi/pkg/core"
	"magi/pkg/providers"
)

func TestStatusCommand_NoEval(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	cmd := &StatusCommand{}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "No evaluation running")
	assert.Contains(t, output, "Hint:")
}

func TestStatusCommand_ConsensusReached(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	// Set up evaluation with consensus
	session.currentEval = &core.EvaluationResult{
		Topic:            "Test topic",
		Status:           core.StatusConsensus,
		DiscussionRounds: 2,
		TotalTime:        200 * time.Millisecond,
		ConsensusResult: &core.ConsensusResult{
			Status:          core.ConsensusReached,
			Confidence:      0.92,
			AgreementPoints: []string{"Point 1", "Point 2"},
		},
	}

	cmd := &StatusCommand{}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Test topic")
	assert.Contains(t, output, "consensus_reached")
	assert.Contains(t, output, "92%")
}

func TestStatusCommand_Divergent(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	// Set up divergent evaluation
	session.currentEval = &core.EvaluationResult{
		Topic:            "Test topic",
		Status:           core.StatusDivergent,
		DiscussionRounds: 3,
		TotalTime:        300 * time.Millisecond,
		ConsensusResult: &core.ConsensusResult{
			Status:          core.Divergent,
			Confidence:      0.55,
			DivergentPoints: []string{"Point A", "Point B"},
		},
	}

	cmd := &StatusCommand{}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "divergent")
	assert.Contains(t, output, "Point A")
	assert.Contains(t, output, "continue")
}

func TestTimelineCommand_NoEval(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	session.SetOutput(&bytes.Buffer{})

	cmd := &TimelineCommand{}
	err := cmd.Execute(context.Background(), session)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no evaluation found")
}

func TestTimelineCommand_NoTimeline(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	// Eval without timeline
	session.currentEval = &core.EvaluationResult{
		Topic:    "Test",
		Timeline: nil,
	}

	cmd := &TimelineCommand{}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	assert.Contains(t, buf.String(), "No timeline available")
}

func TestTimelineCommand_AllRounds(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	// Create timeline with observations
	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{
				Round: 0,
				AgentName:   "Agent1",
				Conclusion:  "Position A",
				Confidence:  0.8,
				Timestamp:   time.Now(),
			},
			{
				Round: 1,
				AgentName:   "Agent2",
				Conclusion:  "Position B",
				Confidence:  0.9,
				Timestamp:   time.Now(),
			},
		},
		ConvergenceMetrics: &core.ConvergenceMetrics{
			AgreementDelta: 0.75,
		},
	}

	session.currentEval = &core.EvaluationResult{
		Topic:    "Test",
		Timeline: timeline,
	}

	cmd := &TimelineCommand{roundNumber: 0}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Observation Timeline")
	assert.Contains(t, output, "Agent1")
}

func TestTimelineCommand_SpecificRound(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	timeline := &core.ObservationTimeline{
		Observations: []core.AgentObservation{
			{Round: 0, AgentName: "Agent1", Conclusion: "Pos A", Confidence: 0.8, Timestamp: time.Now()},
			{Round: 1, AgentName: "Agent2", Conclusion: "Pos B", Confidence: 0.9, Timestamp: time.Now()},
		},
		ConvergenceMetrics: &core.ConvergenceMetrics{AgreementDelta: 0.75},
	}

	session.currentEval = &core.EvaluationResult{Topic: "Test", Timeline: timeline}

	cmd := &TimelineCommand{roundNumber: 1}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Agent2")
	assert.NotContains(t, output, "Agent1")
}

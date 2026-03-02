package repl

import (
	"bytes"
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/pkg/config"
	"magi/pkg/core"
	"magi/pkg/providers"
)

// Mock orchestrator for testing
type mockOrchestrator struct {
	evaluateFunc func(ctx context.Context, req core.EvaluationRequest) (*core.EvaluationResult, error)
}

func (m *mockOrchestrator) Evaluate(ctx context.Context, req core.EvaluationRequest) (*core.EvaluationResult, error) {
	if m.evaluateFunc != nil {
		return m.evaluateFunc(ctx, req)
	}
	return &core.EvaluationResult{
		ID:              "test-id",
		Topic:           req.Topic,
		Status:          core.StatusConsensus,
		DiscussionRounds: 1,
		TotalTime:       100 * time.Millisecond,
		ConsensusResult: &core.ConsensusResult{
			Status:           core.ConsensusReached,
			Confidence:       0.9,
			MajorityPosition: "Test position",
			AgreementPoints:  []string{"Point 1"},
			DivergentPoints:  []string{},
		},
	}, nil
}

func (m *mockOrchestrator) GetStatus(evaluationID string) (*core.EvaluationStatus, error) {
	return nil, nil
}

func (m *mockOrchestrator) Cancel(evaluationID string) error {
	return nil
}

func TestEvalCommand_Execute_Success(t *testing.T) {
	cfg := &config.Config{
		Agents: []config.AgentConfig{
			{Name: "agent1", Provider: "test", Model: "test"},
		},
		Consensus: config.ConsensusConfig{Strategy: "structured"},
	}
	factory := providers.NewFactory()
	orchestrator := &mockOrchestrator{}

	session := NewREPLSession(cfg, factory, orchestrator)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	cmd := &EvalCommand{topic: "Test topic"}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	assert.Equal(t, "test-id", session.evaluationID)
	assert.NotNil(t, session.currentEval)
	assert.Equal(t, core.StatusConsensus, session.currentEval.Status)

	output := buf.String()
	assert.Contains(t, output, "Evaluating: Test topic")
	assert.Contains(t, output, "Status: consensus_reached")
}

func TestEvalCommand_Execute_Divergent(t *testing.T) {
	cfg := &config.Config{
		Agents: []config.AgentConfig{
			{Name: "agent1", Provider: "test", Model: "test"},
		},
		Consensus: config.ConsensusConfig{Strategy: "structured"},
	}
	factory := providers.NewFactory()
	orchestrator := &mockOrchestrator{
		evaluateFunc: func(ctx context.Context, req core.EvaluationRequest) (*core.EvaluationResult, error) {
			return &core.EvaluationResult{
				ID:              "test-id",
				Topic:           req.Topic,
				Status:          core.StatusDivergent,
				DiscussionRounds: 3,
				TotalTime:       300 * time.Millisecond,
				ConsensusResult: &core.ConsensusResult{
					Status:          core.Divergent,
					Confidence:      0.5,
					DivergentPoints: []string{"Point A", "Point B"},
				},
			}, nil
		},
	}

	session := NewREPLSession(cfg, factory, orchestrator)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	cmd := &EvalCommand{topic: "Test topic"}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	assert.Equal(t, core.StatusDivergent, session.currentEval.Status)

	output := buf.String()
	assert.Contains(t, output, "Status: divergent")
	assert.Contains(t, output, "Use 'continue' to resume")
}

func TestEvalCommand_Execute_InvalidTopic(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)

	cmd := &EvalCommand{topic: ""}
	err := cmd.Execute(context.Background(), session)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "topic cannot be empty")
}

func TestEvalCommand_Execute_NoAgents(t *testing.T) {
	cfg := &config.Config{
		Agents:    []config.AgentConfig{}, // No agents
		Consensus: config.ConsensusConfig{Strategy: "structured"},
	}
	session := NewREPLSession(cfg, providers.NewFactory(), nil)

	cmd := &EvalCommand{topic: "Test"}
	err := cmd.Execute(context.Background(), session)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no agents configured")
}

func TestEvalCommand_Execute_StateUpdate(t *testing.T) {
	cfg := &config.Config{
		Agents: []config.AgentConfig{
			{Name: "agent1", Provider: "test", Model: "test"},
		},
		Consensus: config.ConsensusConfig{Strategy: "structured"},
	}
	counter := 0
	orchestrator := &mockOrchestrator{
		evaluateFunc: func(ctx context.Context, req core.EvaluationRequest) (*core.EvaluationResult, error) {
			counter++
			return &core.EvaluationResult{
				ID:              fmt.Sprintf("test-id-%d", counter),
				Topic:           req.Topic,
				Status:          core.StatusConsensus,
				DiscussionRounds: 1,
				TotalTime:       100 * time.Millisecond,
				ConsensusResult: &core.ConsensusResult{
					Status:           core.ConsensusReached,
					Confidence:       0.9,
					MajorityPosition: "Test position",
				},
			}, nil
		},
	}
	session := NewREPLSession(cfg, providers.NewFactory(), orchestrator)
	session.SetOutput(&bytes.Buffer{})

	// First eval
	cmd1 := &EvalCommand{topic: "Topic 1"}
	err := cmd1.Execute(context.Background(), session)
	require.NoError(t, err)
	firstEvalID := session.evaluationID

	// Second eval (should clear first)
	cmd2 := &EvalCommand{topic: "Topic 2"}
	err = cmd2.Execute(context.Background(), session)
	require.NoError(t, err)

	// Verify state was cleared and updated
	assert.NotEqual(t, firstEvalID, session.evaluationID)
	assert.Equal(t, "Topic 2", session.currentEval.Topic)
}

func TestContinueCommand_Execute_Success(t *testing.T) {
	cfg := &config.Config{
		Agents: []config.AgentConfig{
			{Name: "agent1", Provider: "test", Model: "test"},
		},
		Consensus: config.ConsensusConfig{Strategy: "structured"},
	}
	orchestrator := &mockOrchestrator{}
	session := NewREPLSession(cfg, providers.NewFactory(), orchestrator)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	// Set up previous divergent evaluation
	session.currentEval = &core.EvaluationResult{
		ID:     "prev-id",
		Topic:  "Previous topic",
		Status: core.StatusDivergent,
		ConsensusResult: &core.ConsensusResult{
			Status: core.Divergent,
		},
	}

	cmd := &ContinueCommand{additionalContext: "more info"}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	assert.Equal(t, "test-id", session.evaluationID) // Updated to new eval
	assert.Equal(t, core.StatusConsensus, session.currentEval.Status)

	output := buf.String()
	assert.Contains(t, output, "Continuing with additional context: more info")
}

func TestContinueCommand_Execute_NoEval(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	session.SetOutput(&bytes.Buffer{})

	cmd := &ContinueCommand{}
	err := cmd.Execute(context.Background(), session)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no previous evaluation found")
}

func TestContinueCommand_Execute_ConsensusReached(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	session.SetOutput(&bytes.Buffer{})

	// Set up previous consensus evaluation
	session.currentEval = &core.EvaluationResult{
		Status: core.StatusConsensus,
	}

	cmd := &ContinueCommand{}
	err := cmd.Execute(context.Background(), session)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "already reached consensus")
}

func TestContinueCommand_Execute_WithContext(t *testing.T) {
	cfg := &config.Config{
		Agents: []config.AgentConfig{
			{Name: "agent1", Provider: "test", Model: "test"},
		},
		Consensus: config.ConsensusConfig{Strategy: "structured"},
	}
	orchestrator := &mockOrchestrator{}
	session := NewREPLSession(cfg, providers.NewFactory(), orchestrator)
	var buf bytes.Buffer
	session.SetOutput(&buf)

	// Set up previous divergent evaluation
	session.currentEval = &core.EvaluationResult{
		Topic:  "Test",
		Status: core.StatusDivergent,
		ConsensusResult: &core.ConsensusResult{
			Status: core.Divergent,
		},
	}

	cmd := &ContinueCommand{additionalContext: "additional context"}
	err := cmd.Execute(context.Background(), session)

	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "additional context")
}

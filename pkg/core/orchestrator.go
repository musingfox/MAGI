package core

import (
	"context"
	"fmt"
	"magi/pkg/logger"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// DefaultOrchestrator implements the Orchestrator interface
type DefaultOrchestrator struct {
	factory        ProviderFactory
	evaluations    sync.Map // map[string]*evaluationState
}

// evaluationState tracks the state of an ongoing evaluation
type evaluationState struct {
	id         string
	status     EvaluationStatusType
	startTime  time.Time
	cancelFunc context.CancelFunc
	result     *EvaluationResult
	mu         sync.RWMutex
}

// NewDefaultOrchestrator creates a new orchestrator
func NewDefaultOrchestrator(factory ProviderFactory) *DefaultOrchestrator {
	return &DefaultOrchestrator{
		factory: factory,
	}
}

// Evaluate runs multi-agent evaluation
func (o *DefaultOrchestrator) Evaluate(ctx context.Context, req EvaluationRequest) (*EvaluationResult, error) {
	// Phase 1: Initialization
	evaluationID := uuid.New().String()
	startTime := time.Now()

	logger.Info("Starting evaluation",
		zap.String("evaluation_id", evaluationID),
		zap.String("topic", req.Topic),
		zap.Int("agent_count", len(req.Agents)),
	)

	// Create cancellable context for this evaluation
	evalCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Track evaluation state
	state := &evaluationState{
		id:         evaluationID,
		status:     StatusRunning,
		startTime:  startTime,
		cancelFunc: cancel,
	}
	o.evaluations.Store(evaluationID, state)
	defer o.evaluations.Delete(evaluationID)

	// Phase 2: Validate configuration
	if len(req.Agents) < 2 {
		state.updateStatus(StatusFailed)
		return nil, NewValidationError("agents", "at least 2 agents required")
	}

	for i, agent := range req.Agents {
		if err := validateAgentConfig(agent); err != nil {
			state.updateStatus(StatusFailed)
			return nil, fmt.Errorf("invalid agent config [%d]: %w", i, err)
		}
	}

	// Phase 3: Create agent pool with goroutines
	timeout := req.Timeout
	if timeout == 0 {
		timeout = 60 * time.Second
	}

	agentPool := NewAgentPool(req.Agents, o.factory, timeout)

	// Phase 4: Execute initial evaluation (parallel)
	logger.Info("Executing agents in parallel",
		zap.String("evaluation_id", evaluationID),
		zap.Int("agent_count", len(req.Agents)),
	)

	responses, err := agentPool.ExecuteParallel(evalCtx, req.Topic)
	if err != nil {
		logger.Error("Agent execution failed",
			zap.String("evaluation_id", evaluationID),
			zap.Error(err),
		)
		state.updateStatus(StatusFailed)
		return nil, fmt.Errorf("agent execution failed: %w", err)
	}

	// Filter out failed responses (responses with errors)
	validResponses := filterValidResponses(responses)

	logger.Info("Agent execution completed",
		zap.String("evaluation_id", evaluationID),
		zap.Int("total_responses", len(responses)),
		zap.Int("valid_responses", len(validResponses)),
	)

	if len(validResponses) < 2 {
		state.updateStatus(StatusFailed)
		return nil, ErrInsufficientAgents
	}

	// Phase 5-7: Consensus detection and discussion
	// NOTE: Consensus and discussion are Milestone 2 features
	// For now, we just return the responses without consensus analysis

	totalTime := time.Since(startTime)

	result := &EvaluationResult{
		ID:                     evaluationID,
		Topic:                  req.Topic,
		AgentResponses:         validResponses,
		ConsensusResult:        nil, // Milestone 2
		DiscussionRounds:       0,
		TotalTime:              totalTime,
		ClarificationNeeded:    false,
		ClarificationQuestions: nil,
		FinalConclusion:        "",
		Status:                 StatusConsensus, // Assume consensus for now
	}

	state.updateResult(result)
	state.updateStatus(StatusConsensus)

	logger.Info("Evaluation completed",
		zap.String("evaluation_id", evaluationID),
		zap.Duration("total_time", totalTime),
		zap.String("status", string(result.Status)),
	)

	return result, nil
}

// GetStatus retrieves the status of an ongoing evaluation
func (o *DefaultOrchestrator) GetStatus(evaluationID string) (*EvaluationStatus, error) {
	state, ok := o.evaluations.Load(evaluationID)
	if !ok {
		return nil, fmt.Errorf("evaluation not found: %s", evaluationID)
	}

	evalState := state.(*evaluationState)
	evalState.mu.RLock()
	defer evalState.mu.RUnlock()

	status := &EvaluationStatus{
		ID:              evalState.id,
		Status:          evalState.status,
		StartTime:       evalState.startTime,
		CurrentRound:    0,
		CompletedAgents: 0,
		TotalAgents:     0,
		Error:           "",
	}

	return status, nil
}

// Cancel cancels an ongoing evaluation
func (o *DefaultOrchestrator) Cancel(evaluationID string) error {
	state, ok := o.evaluations.Load(evaluationID)
	if !ok {
		return fmt.Errorf("evaluation not found: %s", evaluationID)
	}

	evalState := state.(*evaluationState)
	evalState.mu.Lock()
	defer evalState.mu.Unlock()

	if evalState.cancelFunc != nil {
		evalState.cancelFunc()
		evalState.status = StatusCancelled
		logger.Info("Evaluation cancelled",
			zap.String("evaluation_id", evaluationID),
		)
	}

	return nil
}

// updateStatus updates the evaluation status
func (s *evaluationState) updateStatus(status EvaluationStatusType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
}

// updateResult updates the evaluation result
func (s *evaluationState) updateResult(result *EvaluationResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.result = result
}

// validateAgentConfig validates a single agent configuration
func validateAgentConfig(agent AgentConfig) error {
	if agent.Name == "" {
		return NewValidationError("name", "name is required")
	}

	if agent.Provider == "" {
		return NewValidationError("provider", "provider is required")
	}

	if agent.Model == "" {
		return NewValidationError("model", "model is required")
	}

	return nil
}

// filterValidResponses filters out responses with errors
func filterValidResponses(responses []AgentResponse) []AgentResponse {
	valid := make([]AgentResponse, 0, len(responses))
	for _, resp := range responses {
		if resp.Error == "" {
			valid = append(valid, resp)
		}
	}
	return valid
}

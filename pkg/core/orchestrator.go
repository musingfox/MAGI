package core

import (
	"context"
	"fmt"
	"magi/pkg/logger"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

// contextKey is used for context.Context keys to avoid collisions
type contextKey string

// TimelineContextKey is the key for injecting ObservationTimeline into context
const TimelineContextKey contextKey = "magi.timeline"

// ConsensusDetector defines the interface for consensus detection
// This is defined in core to avoid import cycles (consensus package imports core)
type ConsensusDetector interface {
	// DetectConsensus analyzes agent responses and determines consensus
	DetectConsensus(ctx context.Context, responses []AgentResponse) (*ConsensusResult, error)
	// Strategy returns the consensus strategy name
	Strategy() string
}

// DiscussionFacilitatorRequest is the request to run a facilitated discussion
type DiscussionFacilitatorRequest struct {
	Topic            string
	Agents           []AgentConfig
	InitialResponses []AgentResponse
	MaxRounds        int
	ConsensusEngine  ConsensusDetector
}

// DiscussionFacilitatorResult is the result from a facilitated discussion
type DiscussionFacilitatorResult struct {
	FinalConsensus *ConsensusResult
	TotalRounds    int
	LastResponses  []AgentResponse
	RoundSnapshots []DiscussionRoundSnapshot // NEW: preserved round history
}

// DiscussionFacilitator defines the interface for managing discussion rounds
type DiscussionFacilitator interface {
	FacilitateDiscussion(ctx context.Context, req DiscussionFacilitatorRequest) (*DiscussionFacilitatorResult, error)
}

// ConsensusEngineBuilder is a function type for creating consensus engines
// Injected into the orchestrator to avoid import cycles
type ConsensusEngineBuilder func(strategy string, threshold float64) ConsensusDetector

// DefaultOrchestrator implements the Orchestrator interface
type DefaultOrchestrator struct {
	factory              ProviderFactory
	evaluations          sync.Map // map[string]*evaluationState
	buildConsensusEngine ConsensusEngineBuilder
	discussionFactory    func(factory ProviderFactory) DiscussionFacilitator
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

// NewDefaultOrchestrator creates a new orchestrator with the default consensus + discussion builders
func NewDefaultOrchestrator(factory ProviderFactory) *DefaultOrchestrator {
	return &DefaultOrchestrator{
		factory:              factory,
		buildConsensusEngine: nil, // Will be set by WithConsensusBuilder
		discussionFactory:    nil, // Will be set by WithDiscussionFactory
	}
}

// WithConsensusBuilder sets the consensus engine builder
func (o *DefaultOrchestrator) WithConsensusBuilder(builder ConsensusEngineBuilder) *DefaultOrchestrator {
	o.buildConsensusEngine = builder
	return o
}

// WithDiscussionFactory sets the discussion facilitator factory
func (o *DefaultOrchestrator) WithDiscussionFactory(factory func(pf ProviderFactory) DiscussionFacilitator) *DefaultOrchestrator {
	o.discussionFactory = factory
	return o
}

// Evaluate runs multi-agent evaluation with consensus detection and discussion
// Following L2 pseudocode from arch.md (lines 569-655)
func (o *DefaultOrchestrator) Evaluate(ctx context.Context, req EvaluationRequest) (*EvaluationResult, error) {
	// Phase 1: Initialization
	evaluationID := uuid.New().String()
	startTime := time.Now()

	// Initialize observation recorder
	recorder := NewObservationRecorder()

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


	// Phase 0.5: Resume Detection (NEW)
	if req.ResumeContext != nil {
		logger.Info("Resume mode detected",
			zap.String("topic", req.Topic),
			zap.Int("previous_rounds", len(req.ResumeContext.PreviousRounds)))

		// Validate resume context
		if err := validateResumeContext(req.ResumeContext); err != nil {
			state.updateStatus(StatusFailed)
			return nil, fmt.Errorf("invalid resume context: %w", err)
		}

		// Restore previous timeline
		if req.ResumeContext.PreviousTimeline != nil {
			recorder.RestoreTimeline(req.ResumeContext.PreviousTimeline)
		}

		// Build focused context for agents
		focusedTopic := buildResumedTopic(req.Topic, req.ResumeContext)
		req.Topic = focusedTopic

		logger.Info("Resume context applied",
			zap.Int("previous_rounds", len(req.ResumeContext.PreviousRounds)),
			zap.String("additional_context", req.ResumeContext.AdditionalContext))
	}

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

	// Phase 3: Create agent pool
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

	// Filter out failed responses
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

	// Phase 5: If no consensus engine builder, return basic result (backwards compat)
	if o.buildConsensusEngine == nil {
		totalTime := time.Since(startTime)
		result := &EvaluationResult{
			ID:               evaluationID,
			Topic:            req.Topic,
			AgentResponses:   validResponses,
			ConsensusResult:  nil,
			DiscussionRounds: 0,
			TotalTime:        totalTime,
			Status:           StatusConsensus,
		}
		state.updateResult(result)
		state.updateStatus(StatusConsensus)
		return result, nil
	}

	// Phase 6: Create and run consensus engine
	consensusEngine := o.buildConsensusEngine(req.ConsensusStrategy, req.ConsensusThreshold)

	consensusResult, consensusErr := consensusEngine.DetectConsensus(evalCtx, validResponses)

	// Record initial round observations
	recorder.RecordRound(0, validResponses, consensusResult)

	if consensusErr != nil {
		logger.Warn("Consensus detection failed, assuming consensus",
			zap.String("evaluation_id", evaluationID),
			zap.Error(consensusErr),
		)
		// Graceful degradation: return success without consensus analysis
		recorder.Finalize()
		totalTime := time.Since(startTime)
		result := &EvaluationResult{
			ID:               evaluationID,
			Topic:            req.Topic,
			AgentResponses:   validResponses,
			ConsensusResult:  nil,
			DiscussionRounds: 0,
			TotalTime:        totalTime,
			Status:           StatusConsensus,
			Timeline:         recorder.GetTimeline(),
		}
		state.updateResult(result)
		state.updateStatus(StatusConsensus)
		return result, nil
	}

	// Phase 7: Handle consensus reached on first round
	if consensusResult.Status == ConsensusReached {
		logger.Info("Consensus reached on initial round",
			zap.String("evaluation_id", evaluationID),
		)

		recorder.Finalize()
		totalTime := time.Since(startTime)
		result := &EvaluationResult{
			ID:               evaluationID,
			Topic:            req.Topic,
			AgentResponses:   validResponses,
			ConsensusResult:  consensusResult,
			DiscussionRounds: 0,
			TotalTime:        totalTime,
			Status:           StatusConsensus,
			Timeline:         recorder.GetTimeline(),
		}

		state.updateResult(result)
		state.updateStatus(StatusConsensus)

		logger.Info("Evaluation completed with consensus",
			zap.String("evaluation_id", evaluationID),
			zap.Duration("total_time", totalTime),
		)

		return result, nil
	}

	// Phase 8: Initiate discussion if no consensus and rounds allowed
	var discussionRounds int
	var finalConsensus = consensusResult
	var finalResponses = validResponses

	if req.MaxDiscussionRounds > 0 && o.discussionFactory != nil {
		facilitator := o.discussionFactory(o.factory)
		discReq := DiscussionFacilitatorRequest{
			Topic:            req.Topic,
			Agents:           req.Agents,
			InitialResponses: validResponses,
			MaxRounds:        req.MaxDiscussionRounds,
			ConsensusEngine:  consensusEngine,
		}

		// Inject timeline into context for enriched discussion
		discCtx := evalCtx
		if recorder != nil {
			discCtx = context.WithValue(evalCtx, TimelineContextKey, recorder.GetTimeline())
		}

		discResult, discErr := facilitator.FacilitateDiscussion(discCtx, discReq)
		if discErr != nil {
			logger.Error("Discussion failed",
				zap.String("evaluation_id", evaluationID),
				zap.Error(discErr),
			)
		} else if discResult != nil && discResult.FinalConsensus != nil {
			discussionRounds = discResult.TotalRounds
			finalConsensus = discResult.FinalConsensus

			if len(discResult.LastResponses) > 0 {
				finalResponses = discResult.LastResponses
			}

			// Check if consensus was reached after discussion
			if discResult.FinalConsensus.Status == ConsensusReached {
				logger.Info("Consensus reached after discussion",
					zap.String("evaluation_id", evaluationID),
					zap.Int("rounds", discussionRounds),
				)

				recorder.Finalize()
				totalTime := time.Since(startTime)
				result := &EvaluationResult{
					ID:               evaluationID,
					Topic:            req.Topic,
					AgentResponses:   finalResponses,
					ConsensusResult:  finalConsensus,
					DiscussionRounds: discussionRounds,
					TotalTime:        totalTime,
					Status:           StatusConsensus,
					Timeline:         recorder.GetTimeline(),
					RoundHistory:     discResult.RoundSnapshots,
				}

				state.updateResult(result)
				state.updateStatus(StatusConsensus)
				return result, nil
			}
		}
	}

	// Phase 8.5: Divergence continuation - additional rounds when enabled
	if req.ContinuationConfig != nil && req.ContinuationConfig.EnableDivergenceHandling {
		if finalConsensus.Status != ConsensusReached {
			analyzer := NewDivergenceAnalyzer()
			continuator := NewDivergenceContinuator(req.ContinuationConfig)

			timeout := req.Timeout
			if timeout == 0 {
				timeout = 60 * time.Second
			}

			extraRound := 0
			for continuator.ShouldContinue(finalConsensus, extraRound) {
				// Analyze divergence
				divergenceAnalysis := analyzer.AnalyzeDivergence(finalResponses, finalConsensus)
				finalConsensus.DivergenceAnalysis = divergenceAnalysis

				// Build focused context
				focusedContext := BuildFocusedContext(req.Topic, divergenceAnalysis, finalConsensus)

				// Execute another round
				agentPool := NewAgentPool(req.Agents, o.factory, timeout)
				newResponses, execErr := agentPool.ExecuteParallel(evalCtx, focusedContext)
				if execErr != nil {
					logger.Error("Divergence continuation round failed",
						zap.String("evaluation_id", evaluationID),
						zap.Int("extra_round", extraRound+1),
						zap.Error(execErr),
					)
					break
				}

				validNew := filterValidResponses(newResponses)
				if len(validNew) < 2 {
					break
				}

				// Detect consensus on new responses
				newConsensus, consErr := consensusEngine.DetectConsensus(evalCtx, validNew)
				if consErr != nil {
					logger.Warn("Consensus detection failed in continuation round",
						zap.Int("extra_round", extraRound+1),
						zap.Error(consErr),
					)
					break
				}

				// Record observation
				discussionRounds++
				recorder.RecordRound(discussionRounds, validNew, newConsensus)

				// Update state
				finalConsensus = newConsensus
				finalResponses = validNew
				extraRound++

				logger.Info("Divergence continuation round completed",
					zap.String("evaluation_id", evaluationID),
					zap.Int("extra_round", extraRound),
					zap.String("consensus_status", string(newConsensus.Status)),
				)

				// Check if consensus reached
				if newConsensus.Status == ConsensusReached {
					logger.Info("Consensus reached after divergence continuation",
						zap.String("evaluation_id", evaluationID),
						zap.Int("total_rounds", discussionRounds),
					)

					recorder.Finalize()
					totalTime := time.Since(startTime)
					result := &EvaluationResult{
						ID:               evaluationID,
						Topic:            req.Topic,
						AgentResponses:   finalResponses,
						ConsensusResult:  finalConsensus,
						DiscussionRounds: discussionRounds,
						TotalTime:        totalTime,
						Status:           StatusConsensus,
						Timeline:         recorder.GetTimeline(),
					}

					state.updateResult(result)
					state.updateStatus(StatusConsensus)
					return result, nil
				}
			}
		}
	}

	// Phase 9: Generate clarification questions if no consensus
	clarificationQuestions := generateClarificationQuestions(finalConsensus.DivergentPoints)

	recorder.Finalize()
	totalTime := time.Since(startTime)
	result := &EvaluationResult{
		ID:                     evaluationID,
		Topic:                  req.Topic,
		AgentResponses:         finalResponses,
		ConsensusResult:        finalConsensus,
		DiscussionRounds:       discussionRounds,
		TotalTime:              totalTime,
		ClarificationNeeded:    true,
		ClarificationQuestions: clarificationQuestions,
		Status:                 StatusDivergent,
		Timeline:               recorder.GetTimeline(),
	}

	state.updateResult(result)
	state.updateStatus(StatusDivergent)

	logger.Info("Evaluation completed - divergent",
		zap.String("evaluation_id", evaluationID),
		zap.Duration("total_time", totalTime),
		zap.Int("discussion_rounds", discussionRounds),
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

// buildDefaultConsensusEngine creates a consensus engine from strategy string
// This function is defined here but implementations are in pkg/consensus
// The actual implementation is wired externally to avoid import cycles
func buildDefaultConsensusEngine(strategy string, threshold float64) ConsensusDetector {
	if threshold == 0 {
		threshold = 0.8
	}
	_ = strings.ToLower(strategy) // strategy used by external wiring
	return nil                    // Implemented externally via WithConsensusBuilder
}

// generateClarificationQuestions generates questions based on divergent points
func generateClarificationQuestions(divergentPoints []string) []string {
	if len(divergentPoints) == 0 {
		return []string{
			"What are the main points of disagreement?",
			"What additional information would help reach consensus?",
			"Are there specific constraints or requirements that need clarification?",
		}
	}

	questions := make([]string, 0, len(divergentPoints))
	for _, point := range divergentPoints {
		questions = append(questions, fmt.Sprintf("Can you clarify your position on: %s?", point))
	}

	return questions
}

// validateResumeContext validates resume context for continuation
func validateResumeContext(ctx *ResumeContext) error {
	if ctx == nil {
		return fmt.Errorf("resume context is nil")
	}

	if ctx.PreviousResult == nil {
		return fmt.Errorf("previous result is required")
	}

	// Can only resume divergent or partial consensus evaluations
	if ctx.PreviousResult.Status == StatusConsensus {
		return fmt.Errorf("cannot resume - evaluation already reached consensus")
	}

	if ctx.PreviousTimeline == nil {
		return fmt.Errorf("previous timeline is required")
	}

	return nil
}

// buildResumedTopic creates a focused topic prompt for resumed evaluations
func buildResumedTopic(originalTopic string, resumeCtx *ResumeContext) string {
	var sb strings.Builder

	sb.WriteString("=== RESUMED EVALUATION ===\n\n")
	sb.WriteString(fmt.Sprintf("Original topic: %s\n\n", originalTopic))

	// Include consensus status from previous run
	if resumeCtx.PreviousResult != nil && resumeCtx.PreviousResult.ConsensusResult != nil {
		consensus := resumeCtx.PreviousResult.ConsensusResult
		sb.WriteString(fmt.Sprintf("Previous status: %s (confidence: %.0f%%)\n",
			consensus.Status, consensus.Confidence*100))

		if consensus.MajorityPosition != "" {
			sb.WriteString(fmt.Sprintf("Majority position: %s\n", consensus.MajorityPosition))
		}

		if len(consensus.DivergentPoints) > 0 {
			sb.WriteString("\nDivergent points:\n")
			for _, point := range consensus.DivergentPoints {
				sb.WriteString(fmt.Sprintf("- %s\n", point))
			}
		}
	}

	// Include user's additional context
	if resumeCtx.AdditionalContext != "" {
		sb.WriteString(fmt.Sprintf("\n=== ADDITIONAL CONTEXT ===\n\n%s\n\n",
			resumeCtx.AdditionalContext))
	}

	sb.WriteString("\nPlease reconsider the topic with the above context.\n")

	return sb.String()
}

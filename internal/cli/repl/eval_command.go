package repl

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"magi/internal/cli/state"
	"magi/pkg/core"
	"magi/pkg/logger"
	"magi/pkg/providers"
)

// EvalCommand executes a new evaluation
type EvalCommand struct {
	topic string
}

// Execute runs a new evaluation
func (c *EvalCommand) Execute(ctx context.Context, session *REPLSession) error {
	// Validate topic
	if c.topic == "" {
		return fmt.Errorf("topic cannot be empty")
	}
	if len(c.topic) > 1000 {
		return fmt.Errorf("topic too long (max 1000 characters)")
	}

	// Clear previous evaluation when starting new one
	session.mu.Lock()
	session.currentEval = nil
	session.evaluationID = ""
	session.mu.Unlock()

	logger.Info("Starting evaluation", zap.String("topic", c.topic))
	fmt.Fprintf(session.output, "Evaluating: %s\n", c.topic)

	// Build evaluation request
	req, err := session.buildEvaluationRequest(c.topic, nil)
	if err != nil {
		return fmt.Errorf("failed to build request: %w", err)
	}

	// Execute evaluation
	result, err := session.orchestrator.Evaluate(ctx, req)
	if err != nil {
		return fmt.Errorf("evaluation failed: %w", err)
	}

	// Update session state
	session.mu.Lock()
	session.currentEval = result
	session.evaluationID = result.ID
	session.mu.Unlock()

	// Display result
	session.displayResult(result)

	// Save state if divergent
	if result.Status == core.StatusDivergent {
		if err := session.saveState(result); err != nil {
			logger.Warn("Failed to save state", zap.Error(err))
		} else {
			fmt.Fprintf(session.output, "\nState saved. Use 'continue' to resume.\n")
		}
	}

	return nil
}

// Name returns the command name
func (c *EvalCommand) Name() string {
	return "eval"
}

// Help returns usage information
func (c *EvalCommand) Help() string {
	return "eval <topic> - Evaluate a topic using multi-agent consensus"
}

// ContinueCommand continues previous evaluation
type ContinueCommand struct {
	additionalContext string
}

// Execute continues/resumes previous evaluation
func (c *ContinueCommand) Execute(ctx context.Context, session *REPLSession) error {
	// Check if there's a previous evaluation
	session.mu.Lock()
	prevEval := session.currentEval
	session.mu.Unlock()

	if prevEval == nil {
		return fmt.Errorf("no previous evaluation found\nHint: Run 'eval <topic>' first")
	}

	// Check if previous evaluation reached consensus
	if prevEval.Status == core.StatusConsensus {
		return fmt.Errorf("previous evaluation already reached consensus\nHint: Start a new evaluation with 'eval <topic>'")
	}

	// Validate additional context length
	if len(c.additionalContext) > 2000 {
		return fmt.Errorf("additional context too long (max 2000 characters)")
	}

	logger.Info("Continuing evaluation",
		zap.String("topic", prevEval.Topic),
		zap.String("additional_context", c.additionalContext))

	if c.additionalContext != "" {
		fmt.Fprintf(session.output, "Continuing with additional context: %s\n", c.additionalContext)
	} else {
		fmt.Fprintf(session.output, "Continuing previous evaluation...\n")
	}

	// Build resume context
	resumeCtx := &core.ResumeContext{
		PreviousResult:    prevEval,
		PreviousTimeline:  prevEval.Timeline,
		PreviousRounds:    prevEval.RoundHistory,
		AdditionalContext: c.additionalContext,
	}

	// Build evaluation request with resume context
	req, err := session.buildEvaluationRequest(prevEval.Topic, resumeCtx)
	if err != nil {
		return fmt.Errorf("failed to build request: %w", err)
	}

	// Execute evaluation
	result, err := session.orchestrator.Evaluate(ctx, req)
	if err != nil {
		return fmt.Errorf("evaluation failed: %w", err)
	}

	// Update session state
	session.mu.Lock()
	session.currentEval = result
	session.evaluationID = result.ID
	session.mu.Unlock()

	// Display result
	session.displayResult(result)

	// Update saved state
	if result.Status == core.StatusDivergent {
		if err := session.saveState(result); err != nil {
			logger.Warn("Failed to save state", zap.Error(err))
		} else {
			fmt.Fprintf(session.output, "\nState updated. Use 'continue' to resume again.\n")
		}
	} else if result.Status == core.StatusConsensus {
		// Clear state on consensus
		if err := session.clearState(); err != nil {
			logger.Warn("Failed to clear state", zap.Error(err))
		}
	}

	return nil
}

// Name returns the command name
func (c *ContinueCommand) Name() string {
	return "continue"
}

// Help returns usage information
func (c *ContinueCommand) Help() string {
	return "continue [context] - Continue/resume previous divergent evaluation"
}

// Helper methods for REPLSession

// buildEvaluationRequest constructs an evaluation request
func (s *REPLSession) buildEvaluationRequest(topic string, resumeCtx *core.ResumeContext) (core.EvaluationRequest, error) {
	// Convert config agents to core.AgentConfig
	agents := make([]core.AgentConfig, 0, len(s.cfg.Agents))
	for _, agent := range s.cfg.Agents {
		agents = append(agents, core.AgentConfig{
			Name:           agent.Name,
			Provider:       agent.Provider,
			Model:          agent.Model,
			SystemPrompt:   agent.SystemPrompt,
			Temperature:    agent.Temperature,
			ResponseSchema: providers.StructuredConsensusSchema,
			Extra:          make(map[string]interface{}),
		})
	}

	if len(agents) == 0 {
		return core.EvaluationRequest{}, fmt.Errorf("no agents configured")
	}

	// Build continuation config (always enabled in REPL mode)
	continuationConfig := &core.ContinuationConfig{
		EnableDivergenceHandling: true,
		MaxExtraRounds:           3,
		MinConvergenceDelta:      0.05,
		FocusOnOutliers:          false,
	}

	return core.EvaluationRequest{
		Topic:               topic,
		Agents:              agents,
		ConsensusStrategy:   s.cfg.Consensus.Strategy,
		ConsensusThreshold:  0.85,
		MaxDiscussionRounds: 3,
		Timeout:             60 * time.Second,
		ContinuationConfig:  continuationConfig,
		ResumeContext:       resumeCtx,
	}, nil
}

// displayResult formats and displays evaluation result
func (s *REPLSession) displayResult(result *core.EvaluationResult) {
	fmt.Fprintf(s.output, "\n=== Evaluation Result ===\n")
	fmt.Fprintf(s.output, "Status: %s\n", result.Status)
	fmt.Fprintf(s.output, "Rounds: %d\n", result.DiscussionRounds)
	fmt.Fprintf(s.output, "Duration: %v\n", result.TotalTime)

	if result.ConsensusResult != nil {
		fmt.Fprintf(s.output, "\nConsensus: %s (%.0f%% confidence)\n",
			result.ConsensusResult.Status,
			result.ConsensusResult.Confidence*100)

		if result.ConsensusResult.MajorityPosition != "" {
			fmt.Fprintf(s.output, "Position: %s\n", result.ConsensusResult.MajorityPosition)
		}

		if len(result.ConsensusResult.AgreementPoints) > 0 {
			fmt.Fprintf(s.output, "\nAgreement Points:\n")
			for _, point := range result.ConsensusResult.AgreementPoints {
				fmt.Fprintf(s.output, "  - %s\n", point)
			}
		}

		if len(result.ConsensusResult.DivergentPoints) > 0 {
			fmt.Fprintf(s.output, "\nDivergent Points:\n")
			for _, point := range result.ConsensusResult.DivergentPoints {
				fmt.Fprintf(s.output, "  - %s\n", point)
			}
		}
	}

	fmt.Fprintf(s.output, "\n")
}

// saveState persists evaluation state to disk
func (s *REPLSession) saveState(result *core.EvaluationResult) error {
	if s.stateManager == nil {
		return nil // No state manager configured
	}

	agents := make([]core.AgentConfig, 0, len(s.cfg.Agents))
	for _, agent := range s.cfg.Agents {
		agents = append(agents, core.AgentConfig{
			Name:         agent.Name,
			Provider:     agent.Provider,
			Model:        agent.Model,
			SystemPrompt: agent.SystemPrompt,
			Temperature:  agent.Temperature,
		})
	}

	evalState := &state.EvaluationState{
		Version:             state.StateVersion,
		SavedAt:             time.Now(),
		Topic:               result.Topic,
		Agents:              agents,
		ConsensusStrategy:   s.cfg.Consensus.Strategy,
		ConsensusThreshold:  0.85,
		MaxDiscussionRounds: 3,
		Timeout:             60 * time.Second,
		LastResult:          result,
		Timeline:            result.Timeline,
		RoundHistory:        result.RoundHistory,
	}

	return s.stateManager.SaveState(evalState)
}

// clearState removes persisted state
func (s *REPLSession) clearState() error {
	if s.stateManager == nil {
		return nil
	}
	return s.stateManager.ClearState()
}

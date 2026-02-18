package consensus

import (
	"context"
	"fmt"
	"magi/pkg/core"
)

// HybridConsensusEngine combines structured and LLM judge strategies
// Uses structured engine first; falls back to LLM judge if confidence is below threshold
type HybridConsensusEngine struct {
	structuredEngine *StructuredConsensusEngine
	judgeEngine      *LLMJudgeEngine
	fallbackThreshold float64 // If structured confidence < this, use judge
}

// NewHybridConsensusEngine creates a new hybrid consensus engine
func NewHybridConsensusEngine(structured *StructuredConsensusEngine, judge *LLMJudgeEngine, fallbackThreshold float64) *HybridConsensusEngine {
	return &HybridConsensusEngine{
		structuredEngine:  structured,
		judgeEngine:       judge,
		fallbackThreshold: fallbackThreshold,
	}
}

// Strategy returns the consensus strategy name
func (e *HybridConsensusEngine) Strategy() string {
	return "hybrid"
}

// DetectConsensus tries the structured engine first; falls back to LLM judge if confidence is low
func (e *HybridConsensusEngine) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context error: %w", err)
	}

	// Phase 1: Try structured engine first
	structuredResult, err := e.structuredEngine.DetectConsensus(ctx, responses)
	if err != nil {
		return nil, fmt.Errorf("structured engine failed: %w", err)
	}

	// Phase 2: If confidence is high enough, return structured result
	if structuredResult.Confidence >= e.fallbackThreshold {
		structuredResult.Reasoning = fmt.Sprintf("[structured] %s", structuredResult.Reasoning)
		return structuredResult, nil
	}

	// Phase 3: Fall back to LLM judge
	judgeResult, err := e.judgeEngine.DetectConsensus(ctx, responses)
	if err != nil {
		// If judge also fails, return structured result with a note
		structuredResult.Reasoning = fmt.Sprintf("[structured, judge failed: %s] %s", err.Error(), structuredResult.Reasoning)
		return structuredResult, nil
	}

	// Phase 4: Return judge result with reasoning that explains fallback
	judgeResult.Reasoning = fmt.Sprintf("[judge fallback, structured confidence %.2f < %.2f] %s",
		structuredResult.Confidence, e.fallbackThreshold, judgeResult.Reasoning)

	return judgeResult, nil
}

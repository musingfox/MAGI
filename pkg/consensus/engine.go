package consensus

import (
	"context"
	"magi/pkg/core"
)

// Engine defines the interface for consensus detection
type Engine interface {
	// DetectConsensus analyzes agent responses and determines consensus
	DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error)

	// Strategy returns the consensus strategy name
	Strategy() string
}

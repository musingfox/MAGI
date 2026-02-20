package discussion

import (
	"context"
	"fmt"
	"magi/pkg/consensus"
	"magi/pkg/core"
	"magi/pkg/logger"
	"time"

	"go.uber.org/zap"
)

// DiscussionRequest represents a request for facilitated discussion
type DiscussionRequest struct {
	Topic            string               `json:"topic"`
	Agents           []core.AgentConfig   `json:"agents"`
	InitialResponses []core.AgentResponse `json:"initial_responses"`
	MaxRounds        int                  `json:"max_rounds"`
	ConsensusEngine  consensus.Engine     `json:"-"` // Not serialized
}

// DiscussionResult represents the result of a discussion session
type DiscussionResult struct {
	Rounds          []DiscussionRound     `json:"rounds"`
	FinalConsensus  *core.ConsensusResult `json:"final_consensus"`
	PositionChanges map[string][]string   `json:"position_changes"` // agent -> [initial, final]
	TotalRounds     int                   `json:"total_rounds"`
}

// DiscussionRound represents one round of discussion
type DiscussionRound struct {
	RoundNumber int                   `json:"round_number"`
	Responses   []core.AgentResponse  `json:"responses"`
	Consensus   *core.ConsensusResult `json:"consensus"`
}

// DiscussionManager orchestrates multi-round agent discussions
type DiscussionManager struct {
	factory core.ProviderFactory
}

// NewDiscussionManager creates a new DiscussionManager
func NewDiscussionManager(factory core.ProviderFactory) *DiscussionManager {
	return &DiscussionManager{
		factory: factory,
	}
}

// FacilitateDiscussion runs discussion rounds until consensus or max rounds
// Following L2 pseudocode from arch.md (lines 918-974)
func (m *DiscussionManager) FacilitateDiscussion(ctx context.Context, req DiscussionRequest) (*DiscussionResult, error) {
	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context error: %w", err)
	}

	// Handle zero max rounds
	if req.MaxRounds <= 0 {
		return &DiscussionResult{
			Rounds:          []DiscussionRound{},
			FinalConsensus:  nil,
			PositionChanges: map[string][]string{},
			TotalRounds:     0,
		}, nil
	}

	rounds := make([]DiscussionRound, 0, req.MaxRounds)
	currentResponses := req.InitialResponses

	defaultTimeout := 60 * time.Second

	// Phase 1: Iterative discussion loop
	for roundNum := 1; roundNum <= req.MaxRounds; roundNum++ {
		// Check context cancellation
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("context cancelled during round %d: %w", roundNum, err)
		}

		logger.Info("Starting discussion round",
			zap.Int("round", roundNum),
			zap.String("topic", req.Topic),
		)

		// Phase 2: Build discussion context
		var discussionContext string
		var contextMap map[string]string
		usePerAgent := false

		// Check for timeline in context (injected by orchestrator)
		if tl, ok := ctx.Value(core.TimelineContextKey).(*core.ObservationTimeline); ok && tl != nil {
			// Get previous round consensus for context building
			var prevConsensus *core.ConsensusResult
			if len(rounds) > 0 {
				prevConsensus = rounds[len(rounds)-1].Consensus
			}

			agentNames := make([]string, len(req.Agents))
			for i, a := range req.Agents {
				agentNames[i] = a.Name
			}

			contextMap = BuildEnrichedContextPerAgent(agentNames, currentResponses, req.Topic, tl, prevConsensus)
			usePerAgent = true
		} else {
			discussionContext = BuildDiscussionContext(currentResponses, req.Topic)
		}

		// Phase 3: Re-evaluate
		agentPool := core.NewAgentPool(req.Agents, m.factory, defaultTimeout)
		var newResponses []core.AgentResponse
		var err error

		if usePerAgent {
			newResponses, err = agentPool.ExecuteParallelWithContextMap(ctx, contextMap)
		} else {
			newResponses, err = agentPool.ExecuteParallel(ctx, discussionContext)
		}
		if err != nil {
			logger.Error("Discussion round failed",
				zap.Int("round", roundNum),
				zap.Error(err),
			)
			break
		}

		// Phase 4: Detect consensus on new responses
		consensusResult, err := req.ConsensusEngine.DetectConsensus(ctx, newResponses)
		if err != nil {
			logger.Error("Consensus detection failed",
				zap.Int("round", roundNum),
				zap.Error(err),
			)
			break
		}

		// Phase 5: Record round
		round := DiscussionRound{
			RoundNumber: roundNum,
			Responses:   newResponses,
			Consensus:   consensusResult,
		}
		rounds = append(rounds, round)

		// Phase 6: Check if consensus reached
		if consensusResult.Status == core.ConsensusReached {
			logger.Info("Consensus reached in discussion round",
				zap.Int("round", roundNum),
			)
			return &DiscussionResult{
				Rounds:          rounds,
				FinalConsensus:  consensusResult,
				PositionChanges: trackPositionChanges(req.InitialResponses, newResponses),
				TotalRounds:     roundNum,
			}, nil
		}

		// Phase 7: Update current responses for next round
		currentResponses = newResponses
	}

	// Phase 8: Max rounds reached without consensus
	if len(rounds) == 0 {
		return &DiscussionResult{
			Rounds:          rounds,
			FinalConsensus:  nil,
			PositionChanges: map[string][]string{},
			TotalRounds:     0,
		}, nil
	}

	finalConsensus := rounds[len(rounds)-1].Consensus

	return &DiscussionResult{
		Rounds:          rounds,
		FinalConsensus:  finalConsensus,
		PositionChanges: trackPositionChanges(req.InitialResponses, currentResponses),
		TotalRounds:     len(rounds),
	}, nil
}

// trackPositionChanges tracks which agents changed their conclusions
// Following L2 pseudocode from arch.md (lines 988-999)
func trackPositionChanges(initial []core.AgentResponse, final []core.AgentResponse) map[string][]string {
	changes := make(map[string][]string)

	// Build a map from agent name to final response
	finalByAgent := make(map[string]core.AgentResponse, len(final))
	for _, resp := range final {
		finalByAgent[resp.AgentName] = resp
	}

	for _, initResp := range initial {
		finalResp, ok := finalByAgent[initResp.AgentName]
		if !ok {
			continue
		}

		// Compare structured data conclusions if available
		if initResp.StructuredData != nil && finalResp.StructuredData != nil {
			initialConclusion := initResp.StructuredData.Conclusion
			finalConclusion := finalResp.StructuredData.Conclusion

			if normalizeForComparison(initialConclusion) != normalizeForComparison(finalConclusion) {
				changes[initResp.AgentName] = []string{initialConclusion, finalConclusion}
			}
		} else if initResp.ResponseText != finalResp.ResponseText {
			// Fall back to text comparison
			changes[initResp.AgentName] = []string{initResp.ResponseText, finalResp.ResponseText}
		}
	}

	return changes
}

// normalizeForComparison normalizes text for comparison (lowercase, trimmed)
func normalizeForComparison(text string) string {
	// Simple normalization: lowercase and trim
	result := ""
	for _, ch := range text {
		if ch >= 'A' && ch <= 'Z' {
			result += string(ch + 32)
		} else {
			result += string(ch)
		}
	}
	// Trim leading/trailing spaces
	start := 0
	end := len(result)
	for start < end && result[start] == ' ' {
		start++
	}
	for end > start && result[end-1] == ' ' {
		end--
	}
	return result[start:end]
}

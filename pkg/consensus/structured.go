package consensus

import (
	"context"
	"fmt"
	"magi/pkg/core"
	"regexp"
	"strings"
)

// StructuredConsensusEngine implements consensus detection using structured output comparison
type StructuredConsensusEngine struct {
	threshold float64
}

// NewStructuredConsensusEngine creates a new structured consensus engine
func NewStructuredConsensusEngine(threshold float64) *StructuredConsensusEngine {
	return &StructuredConsensusEngine{
		threshold: threshold,
	}
}

// Strategy returns the consensus strategy name
func (e *StructuredConsensusEngine) Strategy() string {
	return "structured"
}

// DetectConsensus analyzes agent responses and determines consensus
// Following L2 pseudocode from arch.md (lines 753-843)
func (e *StructuredConsensusEngine) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	// Check context cancellation
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context error: %w", err)
	}

	// Phase 1: Validate input
	if len(responses) == 0 {
		return nil, fmt.Errorf("no responses provided")
	}

	// Phase 2: Extract structured data
	conclusions := make([]string, 0, len(responses))
	confidences := make([]float64, 0, len(responses))
	reasoningLists := make([][]string, 0, len(responses))

	for _, resp := range responses {
		if resp.StructuredData == nil {
			return nil, fmt.Errorf("missing structured data for agent: %s", resp.AgentName)
		}

		conclusions = append(conclusions, resp.StructuredData.Conclusion)
		confidences = append(confidences, resp.StructuredData.Confidence)
		reasoningLists = append(reasoningLists, resp.StructuredData.Reasoning)
	}

	// Phase 3: Compare conclusions (exact match after normalization)
	conclusionCounts := make(map[string]int)
	conclusionToOriginal := make(map[string]string)

	for _, conclusion := range conclusions {
		normalized := normalize(conclusion)
		conclusionCounts[normalized]++
		if _, exists := conclusionToOriginal[normalized]; !exists {
			conclusionToOriginal[normalized] = conclusion
		}
	}

	// Find majority conclusion
	maxCount := 0
	majorityConclusion := ""
	for conclusion, count := range conclusionCounts {
		if count > maxCount {
			maxCount = count
			majorityConclusion = conclusion
		}
	}

	// Phase 4: Calculate consensus metrics
	agreementRatio := float64(maxCount) / float64(len(responses))
	avgConfidence := average(confidences)

	// Phase 5: Determine consensus status
	var status core.ConsensusStatus
	if agreementRatio >= e.threshold {
		status = core.ConsensusReached
	} else if agreementRatio >= e.threshold*0.6 {
		status = core.PartialConsensus
	} else {
		status = core.Divergent
	}

	// Phase 6: Identify agreement and divergent points
	agreementPoints := findCommonReasoningPoints(reasoningLists)
	divergentPoints := findUniqueReasoningPoints(reasoningLists)

	// Phase 7: Identify outliers
	outliers := make([]string, 0)
	for i, conclusion := range conclusions {
		if normalize(conclusion) != majorityConclusion {
			outliers = append(outliers, responses[i].AgentName)
		}
	}

	// Phase 7.5: Build divergence analysis for non-consensus results
	var divergenceAnalysis *core.DivergenceAnalysis
	if status != core.ConsensusReached {
		// Build minority positions
		minorityPositions := make([]core.MinorityPosition, 0)
		positionGroups := make(map[string]*core.MinorityPosition)

		for i, conclusion := range conclusions {
			if normalize(conclusion) != majorityConclusion {
				normalized := normalize(conclusion)
				if mp, exists := positionGroups[normalized]; exists {
					mp.AgentNames = append(mp.AgentNames, responses[i].AgentName)
					if responses[i].StructuredData != nil {
						mp.Concerns = appendUniqueStrings(mp.Concerns, responses[i].StructuredData.Concerns)
						mp.Alternatives = appendUniqueStrings(mp.Alternatives, responses[i].StructuredData.Alternatives)
					}
				} else {
					mp := &core.MinorityPosition{
						Position:   conclusion,
						AgentNames: []string{responses[i].AgentName},
					}
					if responses[i].StructuredData != nil {
						mp.Concerns = responses[i].StructuredData.Concerns
						mp.Alternatives = responses[i].StructuredData.Alternatives
					}
					positionGroups[normalized] = mp
				}
			}
		}
		for _, mp := range positionGroups {
			minorityPositions = append(minorityPositions, *mp)
		}

		// Calculate confidence spread
		maxConf, minConf := 0.0, 1.0
		for _, c := range confidences {
			if c > maxConf {
				maxConf = c
			}
			if c < minConf {
				minConf = c
			}
		}

		// Extract top 3 suggested focus points from divergent points
		suggestedFocus := divergentPoints
		if len(suggestedFocus) > 3 {
			suggestedFocus = suggestedFocus[:3]
		}

		divergenceAnalysis = &core.DivergenceAnalysis{
			MinorityPositions: minorityPositions,
			AgreementRatio:    agreementRatio,
			ConfidenceSpread:  maxConf - minConf,
			SuggestedFocus:    suggestedFocus,
		}
	}

	// Phase 8: Generate reasoning explanation
	reasoning := formatConsensusReasoning(status, agreementRatio, avgConfidence, conclusionToOriginal[majorityConclusion])

	// Phase 9: Return consensus result
	return &core.ConsensusResult{
		Status:             status,
		Confidence:         agreementRatio * avgConfidence,
		MajorityPosition:   conclusionToOriginal[majorityConclusion],
		AgreementPoints:    agreementPoints,
		DivergentPoints:    divergentPoints,
		OutlierAgents:      outliers,
		Reasoning:          reasoning,
		DivergenceAnalysis: divergenceAnalysis,
	}, nil
}

// normalize converts text to lowercase, removes punctuation, and trims whitespace
// Following L2 pseudocode from arch.md (lines 817-825)
func normalize(text string) string {
	// Convert to lowercase
	text = strings.ToLower(text)

	// Remove punctuation
	reg := regexp.MustCompile(`[^\w\s]`)
	text = reg.ReplaceAllString(text, "")

	// Trim whitespace
	text = strings.TrimSpace(text)

	return text
}

// findCommonReasoningPoints finds reasoning points mentioned by majority
// Following L2 pseudocode from arch.md (lines 827-843)
func findCommonReasoningPoints(reasoningLists [][]string) []string {
	// Count occurrences of each reasoning point
	reasoningCounts := make(map[string]int)
	originalReasoning := make(map[string]string)

	for _, reasoningList := range reasoningLists {
		seen := make(map[string]bool) // Prevent double-counting same reasoning in one agent
		for _, reasoning := range reasoningList {
			normalizedReasoning := normalize(reasoning)
			if !seen[normalizedReasoning] {
				reasoningCounts[normalizedReasoning]++
				seen[normalizedReasoning] = true
				if _, exists := originalReasoning[normalizedReasoning]; !exists {
					originalReasoning[normalizedReasoning] = reasoning
				}
			}
		}
	}

	// Filter points mentioned by majority (> 50%)
	threshold := len(reasoningLists) / 2
	commonPoints := make([]string, 0)

	for normalizedReasoning, count := range reasoningCounts {
		if count > threshold {
			commonPoints = append(commonPoints, originalReasoning[normalizedReasoning])
		}
	}

	return commonPoints
}

// findUniqueReasoningPoints finds reasoning points mentioned by minority
func findUniqueReasoningPoints(reasoningLists [][]string) []string {
	// Count occurrences of each reasoning point
	reasoningCounts := make(map[string]int)
	originalReasoning := make(map[string]string)

	for _, reasoningList := range reasoningLists {
		seen := make(map[string]bool)
		for _, reasoning := range reasoningList {
			normalizedReasoning := normalize(reasoning)
			if !seen[normalizedReasoning] {
				reasoningCounts[normalizedReasoning]++
				seen[normalizedReasoning] = true
				if _, exists := originalReasoning[normalizedReasoning]; !exists {
					originalReasoning[normalizedReasoning] = reasoning
				}
			}
		}
	}

	// Filter points mentioned by minority (<= 50%)
	threshold := len(reasoningLists) / 2
	uniquePoints := make([]string, 0)

	for normalizedReasoning, count := range reasoningCounts {
		if count <= threshold && count > 0 {
			uniquePoints = append(uniquePoints, originalReasoning[normalizedReasoning])
		}
	}

	return uniquePoints
}

// average calculates the average of a slice of float64
func average(values []float64) float64 {
	if len(values) == 0 {
		return 0.0
	}

	sum := 0.0
	for _, v := range values {
		sum += v
	}

	return sum / float64(len(values))
}

// appendUniqueStrings appends items to dst, skipping duplicates
func appendUniqueStrings(dst, src []string) []string {
	existing := make(map[string]bool, len(dst))
	for _, s := range dst {
		existing[s] = true
	}
	for _, s := range src {
		if !existing[s] {
			dst = append(dst, s)
			existing[s] = true
		}
	}
	return dst
}

// formatConsensusReasoning generates a human-readable explanation
func formatConsensusReasoning(status core.ConsensusStatus, agreementRatio, avgConfidence float64, majorityPosition string) string {
	switch status {
	case core.ConsensusReached:
		return fmt.Sprintf("Consensus reached with %.0f%% agreement (avg confidence: %.0f%%). Majority position: %s",
			agreementRatio*100, avgConfidence*100, majorityPosition)
	case core.PartialConsensus:
		return fmt.Sprintf("Partial consensus with %.0f%% agreement (avg confidence: %.0f%%). Majority position: %s",
			agreementRatio*100, avgConfidence*100, majorityPosition)
	case core.Divergent:
		return fmt.Sprintf("Divergent views with only %.0f%% agreement (avg confidence: %.0f%%). Strongest position: %s",
			agreementRatio*100, avgConfidence*100, majorityPosition)
	default:
		return fmt.Sprintf("Unknown consensus status (%.0f%% agreement)", agreementRatio*100)
	}
}

package core

import (
	"fmt"
	"strings"
)

// ContinuationConfig controls divergence continuation behavior
type ContinuationConfig struct {
	EnableDivergenceHandling bool    `json:"enable_divergence_handling"` // default false (backward compat)
	MaxExtraRounds           int     `json:"max_extra_rounds"`           // beyond MaxDiscussionRounds
	MinConvergenceDelta      float64 `json:"min_convergence_delta"`      // minimum improvement to continue
	FocusOnOutliers          bool    `json:"focus_on_outliers"`          // prioritize outlier concerns
}

// DivergenceAnalysis provides structured insight for continuation decisions
type DivergenceAnalysis struct {
	MinorityPositions []MinorityPosition `json:"minority_positions"`
	AgreementRatio    float64            `json:"agreement_ratio"`
	ConfidenceSpread  float64            `json:"confidence_spread"` // max - min confidence
	SuggestedFocus    []string           `json:"suggested_focus"`   // key points to address
}

// MinorityPosition represents a dissenting view
type MinorityPosition struct {
	Position     string   `json:"position"`
	AgentNames   []string `json:"agent_names"`
	Concerns     []string `json:"concerns"`
	Alternatives []string `json:"alternatives"`
}

// DivergenceAnalyzer analyzes divergence in agent responses
type DivergenceAnalyzer struct{}

// NewDivergenceAnalyzer creates a new divergence analyzer
func NewDivergenceAnalyzer() *DivergenceAnalyzer {
	return &DivergenceAnalyzer{}
}

// AnalyzeDivergence examines responses and consensus to produce structured analysis
func (a *DivergenceAnalyzer) AnalyzeDivergence(responses []AgentResponse, consensus *ConsensusResult) *DivergenceAnalysis {
	if consensus == nil || len(responses) == 0 {
		return nil
	}

	// Build minority positions from outlier agents
	minorityPositions := buildMinorityPositions(responses, consensus)

	// Calculate confidence spread
	confidenceSpread := calculateConfidenceSpread(responses)

	// Extract top divergent points for focus
	suggestedFocus := extractSuggestedFocus(consensus, responses)

	// Calculate agreement ratio
	agreementRatio := calculateAgreementRatio(responses)

	return &DivergenceAnalysis{
		MinorityPositions: minorityPositions,
		AgreementRatio:    agreementRatio,
		ConfidenceSpread:  confidenceSpread,
		SuggestedFocus:    suggestedFocus,
	}
}

// buildMinorityPositions groups outlier agents by their position
func buildMinorityPositions(responses []AgentResponse, consensus *ConsensusResult) []MinorityPosition {
	outlierSet := make(map[string]bool)
	for _, name := range consensus.OutlierAgents {
		outlierSet[name] = true
	}

	// Group outlier agents by their normalized conclusion
	positionGroups := make(map[string]*MinorityPosition)
	for _, resp := range responses {
		if !outlierSet[resp.AgentName] {
			continue
		}

		conclusion := ""
		var concerns, alternatives []string
		if resp.StructuredData != nil {
			conclusion = resp.StructuredData.Conclusion
			concerns = resp.StructuredData.Concerns
			alternatives = resp.StructuredData.Alternatives
		} else {
			conclusion = resp.ResponseText
		}

		normalized := strings.ToLower(strings.TrimSpace(conclusion))
		if mp, exists := positionGroups[normalized]; exists {
			mp.AgentNames = append(mp.AgentNames, resp.AgentName)
			mp.Concerns = appendUnique(mp.Concerns, concerns)
			mp.Alternatives = appendUnique(mp.Alternatives, alternatives)
		} else {
			positionGroups[normalized] = &MinorityPosition{
				Position:     conclusion,
				AgentNames:   []string{resp.AgentName},
				Concerns:     concerns,
				Alternatives: alternatives,
			}
		}
	}

	result := make([]MinorityPosition, 0, len(positionGroups))
	for _, mp := range positionGroups {
		result = append(result, *mp)
	}
	return result
}

// calculateConfidenceSpread returns max - min confidence across all agents
func calculateConfidenceSpread(responses []AgentResponse) float64 {
	if len(responses) == 0 {
		return 0
	}

	minConf, maxConf := 1.0, 0.0
	hasStructured := false
	for _, resp := range responses {
		if resp.StructuredData != nil {
			hasStructured = true
			if resp.StructuredData.Confidence < minConf {
				minConf = resp.StructuredData.Confidence
			}
			if resp.StructuredData.Confidence > maxConf {
				maxConf = resp.StructuredData.Confidence
			}
		}
	}

	if !hasStructured {
		return 0
	}
	return maxConf - minConf
}

// extractSuggestedFocus builds focus points from consensus divergent data and outlier concerns
func extractSuggestedFocus(consensus *ConsensusResult, responses []AgentResponse) []string {
	focus := make([]string, 0)

	// Start with divergent points from consensus
	for _, dp := range consensus.DivergentPoints {
		focus = append(focus, dp)
		if len(focus) >= 3 {
			break
		}
	}

	// Add outlier concerns if we have room
	if len(focus) < 3 {
		outlierSet := make(map[string]bool)
		for _, name := range consensus.OutlierAgents {
			outlierSet[name] = true
		}
		for _, resp := range responses {
			if outlierSet[resp.AgentName] && resp.StructuredData != nil {
				for _, concern := range resp.StructuredData.Concerns {
					focus = append(focus, concern)
					if len(focus) >= 3 {
						break
					}
				}
			}
			if len(focus) >= 3 {
				break
			}
		}
	}

	return focus
}

// appendUnique appends items to dst, skipping duplicates
func appendUnique(dst, src []string) []string {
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

// DivergenceContinuator decides whether to continue discussion rounds
type DivergenceContinuator struct {
	config             *ContinuationConfig
	extraRoundsUsed    int
	previousAgreement  float64
	hasInitialBaseline bool
}

// NewDivergenceContinuator creates a new continuator
func NewDivergenceContinuator(config *ContinuationConfig) *DivergenceContinuator {
	return &DivergenceContinuator{
		config: config,
	}
}

// ShouldContinue returns true if another divergence-continuation round should run.
// consensus: the latest consensus result
// currentExtraRound: how many extra rounds have been done so far (0 = first check)
func (c *DivergenceContinuator) ShouldContinue(consensus *ConsensusResult, currentExtraRound int) bool {
	if consensus == nil || c.config == nil || !c.config.EnableDivergenceHandling {
		return false
	}

	// Already reached consensus — no need to continue
	if consensus.Status == ConsensusReached {
		return false
	}

	// Max rounds exceeded
	maxExtra := c.config.MaxExtraRounds
	if maxExtra <= 0 {
		maxExtra = 3 // default max
	}
	if currentExtraRound >= maxExtra {
		return false
	}

	// Check convergence delta — if we're stalling, stop
	currentAgreement := calculateAgreementRatioFromConsensus(consensus)
	if c.hasInitialBaseline {
		delta := currentAgreement - c.previousAgreement
		if delta < c.config.MinConvergenceDelta && currentExtraRound > 0 {
			return false // stalling or diverging
		}
	}

	// Update baseline
	c.previousAgreement = currentAgreement
	c.hasInitialBaseline = true
	c.extraRoundsUsed = currentExtraRound

	return true
}

// calculateAgreementRatioFromConsensus extracts agreement ratio from consensus
// Uses Confidence as a proxy when DivergenceAnalysis is not available
func calculateAgreementRatioFromConsensus(consensus *ConsensusResult) float64 {
	if consensus.DivergenceAnalysis != nil {
		return consensus.DivergenceAnalysis.AgreementRatio
	}
	// Fallback: use confidence as proxy
	return consensus.Confidence
}

// BuildFocusedContext creates a focused prompt that highlights divergence points
// for agents to address in continuation rounds
func BuildFocusedContext(topic string, analysis *DivergenceAnalysis, consensus *ConsensusResult) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Original topic: %s\n\n", topic))

	sb.WriteString("=== DIVERGENCE ANALYSIS ===\n\n")

	if consensus != nil {
		sb.WriteString(fmt.Sprintf("Current consensus status: %s\n", consensus.Status))
		sb.WriteString(fmt.Sprintf("Majority position: %s\n", consensus.MajorityPosition))
		sb.WriteString(fmt.Sprintf("Agreement: %.0f%%\n\n", consensus.Confidence*100))
	}

	if analysis != nil {
		if len(analysis.SuggestedFocus) > 0 {
			sb.WriteString("Key points requiring resolution:\n")
			for i, focus := range analysis.SuggestedFocus {
				sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, focus))
			}
			sb.WriteString("\n")
		}

		if len(analysis.MinorityPositions) > 0 {
			sb.WriteString("Minority positions to consider:\n")
			for _, mp := range analysis.MinorityPositions {
				sb.WriteString(fmt.Sprintf("- Position: %s (held by: %s)\n",
					mp.Position, strings.Join(mp.AgentNames, ", ")))
				if len(mp.Concerns) > 0 {
					sb.WriteString(fmt.Sprintf("  Concerns: %s\n", strings.Join(mp.Concerns, "; ")))
				}
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString("Please reconsider the topic with focus on the divergent points above.\n")
	sb.WriteString("If you maintain your position, explain specifically what evidence or reasoning supports it.\n")
	sb.WriteString("If the majority reasoning is compelling, update your position accordingly.\n")

	return sb.String()
}

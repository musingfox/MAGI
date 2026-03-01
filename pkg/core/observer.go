package core

import (
	"strings"
	"time"
)

// ObservationRecorder records observations during evaluation
type ObservationRecorder struct {
	timeline        ObservationTimeline
	previousRound   map[string]AgentObservation // agentName -> last observation
	roundStartTimes map[int]time.Time
}

// NewObservationRecorder creates a new observation recorder
func NewObservationRecorder() *ObservationRecorder {
	return &ObservationRecorder{
		timeline: ObservationTimeline{
			Observations:     make([]AgentObservation, 0),
			ConsensusHistory: make([]ConsensusEvolution, 0),
			PositionChanges:  make(map[string][]PositionChange),
		},
		previousRound:   make(map[string]AgentObservation),
		roundStartTimes: make(map[int]time.Time),
	}
}

// RecordRound records observations for a single round
// roundNum: 0 for initial, 1+ for discussion rounds
// responses: agent responses for this round
// consensus: consensus result for this round (nil for round 0 before consensus detection)
func (r *ObservationRecorder) RecordRound(roundNum int, responses []AgentResponse, consensus *ConsensusResult) {
	now := time.Now()

	for _, resp := range responses {
		obs := AgentObservation{
			Round:         roundNum,
			AgentName:     resp.AgentName,
			Timestamp:     resp.Timestamp,
			ExecutionTime: resp.ExecutionTime,
		}

		// Extract structured data if available
		if resp.StructuredData != nil {
			obs.Conclusion = resp.StructuredData.Conclusion
			obs.Confidence = resp.StructuredData.Confidence
			obs.Reasoning = resp.StructuredData.Reasoning
			obs.Concerns = resp.StructuredData.Concerns
			obs.Alternatives = resp.StructuredData.Alternatives
		} else {
			obs.Conclusion = resp.ResponseText
		}

		if resp.Error != "" {
			obs.Error = resp.Error
		}

		// Detect position changes (only for roundNum > 0)
		if roundNum > 0 {
			if prev, exists := r.previousRound[resp.AgentName]; exists {
				change := detectPositionChange(prev, obs)
				obs.PositionChange = &change
				r.timeline.PositionChanges[resp.AgentName] = append(
					r.timeline.PositionChanges[resp.AgentName], change)
			}
		}

		r.timeline.Observations = append(r.timeline.Observations, obs)
		r.previousRound[resp.AgentName] = obs
	}

	// Record consensus evolution if available
	if consensus != nil {
		evolution := ConsensusEvolution{
			Round:            roundNum,
			Status:           consensus.Status,
			Confidence:       consensus.Confidence,
			MajorityPosition: consensus.MajorityPosition,
			OutlierCount:     len(consensus.OutlierAgents),
		}

		// Calculate agreement ratio from consensus data
		if len(responses) > 0 {
			evolution.AgreementRatio = calculateAgreementRatio(responses)
		}

		// Determine convergence trend
		if len(r.timeline.ConsensusHistory) > 0 {
			prev := r.timeline.ConsensusHistory[len(r.timeline.ConsensusHistory)-1]
			evolution.ConvergenceTrend = detectConvergenceTrend(prev.AgreementRatio, evolution.AgreementRatio)
		} else {
			evolution.ConvergenceTrend = "initial"
		}

		r.timeline.ConsensusHistory = append(r.timeline.ConsensusHistory, evolution)
	}

	r.roundStartTimes[roundNum] = now
}

// Finalize calculates final convergence metrics
func (r *ObservationRecorder) Finalize() {
	r.timeline.ConvergenceMetrics = r.calculateConvergenceMetrics()
}

// GetTimeline returns the complete observation timeline
func (r *ObservationRecorder) GetTimeline() *ObservationTimeline {
	return &r.timeline
}

// detectPositionChange compares two observations and returns position change
func detectPositionChange(prev, current AgentObservation) PositionChange {
	prevNorm := strings.ToLower(strings.TrimSpace(prev.Conclusion))
	currNorm := strings.ToLower(strings.TrimSpace(current.Conclusion))

	return PositionChange{
		PreviousConclusion: prev.Conclusion,
		CurrentConclusion:  current.Conclusion,
		Changed:            prevNorm != currNorm,
		ConfidenceDelta:    current.Confidence - prev.Confidence,
	}
}

// calculateAgreementRatio calculates what % of agents agree with majority
func calculateAgreementRatio(responses []AgentResponse) float64 {
	if len(responses) == 0 {
		return 0
	}

	counts := make(map[string]int)
	for _, resp := range responses {
		conclusion := ""
		if resp.StructuredData != nil {
			conclusion = strings.ToLower(strings.TrimSpace(resp.StructuredData.Conclusion))
		} else {
			conclusion = strings.ToLower(strings.TrimSpace(resp.ResponseText))
		}
		counts[conclusion]++
	}

	maxCount := 0
	for _, count := range counts {
		if count > maxCount {
			maxCount = count
		}
	}

	return float64(maxCount) / float64(len(responses))
}

// detectConvergenceTrend compares agreement ratios to determine trend
func detectConvergenceTrend(prevRatio, currentRatio float64) string {
	delta := currentRatio - prevRatio
	if delta > 0.05 {
		return "improving"
	} else if delta < -0.05 {
		return "diverging"
	}
	return "stalling"
}

// calculateConvergenceMetrics computes final convergence summary
func (r *ObservationRecorder) calculateConvergenceMetrics() *ConvergenceMetrics {
	history := r.timeline.ConsensusHistory
	if len(history) == 0 {
		return nil
	}

	metrics := &ConvergenceMetrics{
		InitialAgreementRatio: history[0].AgreementRatio,
		FinalAgreementRatio:   history[len(history)-1].AgreementRatio,
		RoundsToConverge:      -1,
	}
	metrics.AgreementDelta = metrics.FinalAgreementRatio - metrics.InitialAgreementRatio

	// Count agents who converged/diverged
	for _, changes := range r.timeline.PositionChanges {
		if len(changes) > 0 {
			lastChange := changes[len(changes)-1]
			// A simplistic heuristic: if final confidence is higher, they converged
			if lastChange.ConfidenceDelta > 0 {
				metrics.AgentsConverged++
			} else if lastChange.ConfidenceDelta < 0 {
				metrics.AgentsDiverged++
			}
		}
	}

	// Find round where consensus was first reached
	for _, evo := range history {
		if evo.Status == ConsensusReached {
			metrics.RoundsToConverge = evo.Round
			break
		}
	}

	return metrics
}

// RestoreTimeline loads a previously saved timeline for resuming evaluations
func (r *ObservationRecorder) RestoreTimeline(timeline *ObservationTimeline) {
	if timeline == nil {
		return
	}

	// Restore timeline data
	r.timeline.Observations = timeline.Observations
	r.timeline.ConsensusHistory = timeline.ConsensusHistory
	r.timeline.PositionChanges = timeline.PositionChanges
	r.timeline.ConvergenceMetrics = timeline.ConvergenceMetrics

	// Rebuild previousRound map from last round's observations
	if len(timeline.Observations) > 0 {
		// Find max round number
		maxRound := 0
		for _, obs := range timeline.Observations {
			if obs.Round > maxRound {
				maxRound = obs.Round
			}
		}

		// Extract last observation per agent
		for _, obs := range timeline.Observations {
			if obs.Round == maxRound {
				r.previousRound[obs.AgentName] = obs
			}
		}
	}
}

package core

import "time"

// AgentObservation tracks a single agent's response in a specific round
type AgentObservation struct {
	Round          int             `json:"round"` // 0 = initial, 1+ = discussion rounds
	AgentName      string          `json:"agent_name"`
	Timestamp      time.Time       `json:"timestamp"`
	ExecutionTime  time.Duration   `json:"execution_time"`
	Conclusion     string          `json:"conclusion"`
	Confidence     float64         `json:"confidence"`
	Reasoning      []string        `json:"reasoning"`
	Concerns       []string        `json:"concerns,omitempty"`
	Alternatives   []string        `json:"alternatives,omitempty"`
	PositionChange *PositionChange `json:"position_change,omitempty"` // nil for round 0
	Error          string          `json:"error,omitempty"`
}

// PositionChange tracks how an agent's position evolved from previous round
type PositionChange struct {
	PreviousConclusion string  `json:"previous_conclusion"`
	CurrentConclusion  string  `json:"current_conclusion"`
	Changed            bool    `json:"changed"`
	ConfidenceDelta    float64 `json:"confidence_delta"` // current - previous
}

// ConsensusEvolution tracks how consensus status changed across rounds
type ConsensusEvolution struct {
	Round            int             `json:"round"`
	Status           ConsensusStatus `json:"status"`
	Confidence       float64         `json:"confidence"`
	AgreementRatio   float64         `json:"agreement_ratio"`
	OutlierCount     int             `json:"outlier_count"`
	MajorityPosition string          `json:"majority_position"`
	ConvergenceTrend string          `json:"convergence_trend"` // "improving", "stalling", "diverging"
}

// ObservationTimeline contains the complete observable history of an evaluation
type ObservationTimeline struct {
	Observations       []AgentObservation          `json:"observations"`
	ConsensusHistory   []ConsensusEvolution        `json:"consensus_history"`
	PositionChanges    map[string][]PositionChange `json:"position_changes"` // agentName -> changes
	ConvergenceMetrics *ConvergenceMetrics         `json:"convergence_metrics"`
}

// ConvergenceMetrics quantifies how discussion evolved toward consensus
type ConvergenceMetrics struct {
	InitialAgreementRatio float64 `json:"initial_agreement_ratio"`
	FinalAgreementRatio   float64 `json:"final_agreement_ratio"`
	AgreementDelta        float64 `json:"agreement_delta"`
	AgentsConverged       int     `json:"agents_converged"`
	AgentsDiverged        int     `json:"agents_diverged"`
	RoundsToConverge      int     `json:"rounds_to_converge"` // -1 if never reached
}

// DiscussionRoundSnapshot captures state of one discussion round
type DiscussionRoundSnapshot struct {
	RoundNumber     int              `json:"round_number"`
	Responses       []AgentResponse  `json:"responses"`
	ConsensusResult *ConsensusResult `json:"consensus_result"`
	StartTime       time.Time        `json:"start_time"`
	EndTime         time.Time        `json:"end_time"`
}

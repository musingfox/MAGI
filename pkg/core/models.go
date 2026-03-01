package core

import (
	"context"
	"magi/pkg/providers"
	"time"
)

// Orchestrator manages the multi-agent evaluation lifecycle
type Orchestrator interface {
	// Evaluate runs multi-agent evaluation
	Evaluate(ctx context.Context, req EvaluationRequest) (*EvaluationResult, error)

	// GetStatus retrieves the status of an ongoing evaluation
	GetStatus(evaluationID string) (*EvaluationStatus, error)

	// Cancel cancels an ongoing evaluation
	Cancel(evaluationID string) error
}

// EvaluationRequest represents a request for multi-agent evaluation
type EvaluationRequest struct {
	Topic               string              `json:"topic"`
	Agents              []AgentConfig       `json:"agents"`
	ConsensusStrategy   string              `json:"consensus_strategy"` // "structured" or "judge"
	ConsensusThreshold  float64             `json:"consensus_threshold"`
	MaxDiscussionRounds int                 `json:"max_discussion_rounds"`
	Timeout             time.Duration       `json:"timeout"`
	ContinuationConfig  *ContinuationConfig `json:"continuation_config,omitempty"`
	ResumeContext       *ResumeContext      `json:"resume_context,omitempty"` // NEW: for resuming evaluations
}

// ResumeContext provides state for resuming an evaluation
type ResumeContext struct {
	// PreviousResult: the last evaluation result (must be divergent)
	PreviousResult *EvaluationResult `json:"previous_result"`

	// PreviousTimeline: observation history from previous run
	PreviousTimeline *ObservationTimeline `json:"previous_timeline"`

	// PreviousRounds: discussion round snapshots
	PreviousRounds []DiscussionRoundSnapshot `json:"previous_rounds"`

	// AdditionalContext: user-provided clarification for agents
	AdditionalContext string `json:"additional_context,omitempty"`
}

// AgentConfig defines configuration for a single agent
type AgentConfig struct {
	Name           string                    `json:"name"`
	Provider       string                    `json:"provider"` // "openai", "anthropic", etc.
	Model          string                    `json:"model"`
	SystemPrompt   string                    `json:"system_prompt"`
	Temperature    float64                   `json:"temperature"`
	ResponseSchema *providers.ResponseSchema `json:"response_schema,omitempty"`
	Extra          map[string]interface{}    `json:"extra,omitempty"`
}

// EvaluationResult represents the final result of an evaluation
type EvaluationResult struct {
	ID                     string               `json:"id"`
	Topic                  string               `json:"topic"`
	AgentResponses         []AgentResponse      `json:"agent_responses"`
	ConsensusResult        *ConsensusResult     `json:"consensus_result"`
	DiscussionRounds       int                  `json:"discussion_rounds"`
	TotalTime              time.Duration        `json:"total_time"`
	ClarificationNeeded    bool                 `json:"clarification_needed"`
	ClarificationQuestions []string             `json:"clarification_questions,omitempty"`
	FinalConclusion        string               `json:"final_conclusion,omitempty"`
	Status                 EvaluationStatusType `json:"status"`
	// Observability: complete discussion history (nil when no discussion occurred)
	Timeline     *ObservationTimeline      `json:"timeline,omitempty"`
	RoundHistory []DiscussionRoundSnapshot `json:"round_history,omitempty"`
}

// AgentResponse represents a single agent's response
type AgentResponse struct {
	AgentName      string                   `json:"agent_name"`
	Provider       string                   `json:"provider"`
	Model          string                   `json:"model"`
	ResponseText   string                   `json:"response_text"`
	Timestamp      time.Time                `json:"timestamp"`
	ExecutionTime  time.Duration            `json:"execution_time"`
	TokensUsed     int                      `json:"tokens_used"`
	Error          string                   `json:"error,omitempty"`
	StructuredData *AgentStructuredResponse `json:"structured_data,omitempty"`
}

// AgentStructuredResponse defines the schema for structured agent responses
type AgentStructuredResponse struct {
	Conclusion   string                 `json:"conclusion"`
	Confidence   float64                `json:"confidence"` // 0.0 - 1.0
	Reasoning    []string               `json:"reasoning"`
	Concerns     []string               `json:"concerns,omitempty"`
	Alternatives []string               `json:"alternatives,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// EvaluationStatusType represents the current state of an evaluation
type EvaluationStatusType string

const (
	StatusPending   EvaluationStatusType = "pending"
	StatusRunning   EvaluationStatusType = "running"
	StatusConsensus EvaluationStatusType = "consensus_reached"
	StatusDivergent EvaluationStatusType = "divergent"
	StatusFailed    EvaluationStatusType = "failed"
	StatusCancelled EvaluationStatusType = "cancelled"
)

// EvaluationStatus represents the current status of an ongoing evaluation
type EvaluationStatus struct {
	ID              string               `json:"id"`
	Status          EvaluationStatusType `json:"status"`
	StartTime       time.Time            `json:"start_time"`
	CurrentRound    int                  `json:"current_round"`
	CompletedAgents int                  `json:"completed_agents"`
	TotalAgents     int                  `json:"total_agents"`
	Error           string               `json:"error,omitempty"`
}

// ConsensusResult represents the result of consensus detection
type ConsensusResult struct {
	Status             ConsensusStatus     `json:"status"`
	Confidence         float64             `json:"confidence"` // 0.0 - 1.0
	MajorityPosition   string              `json:"majority_position,omitempty"`
	AgreementPoints    []string            `json:"agreement_points"`
	DivergentPoints    []string            `json:"divergent_points"`
	OutlierAgents      []string            `json:"outlier_agents,omitempty"`
	Reasoning          string              `json:"reasoning"` // Explanation of consensus decision
	DivergenceAnalysis *DivergenceAnalysis `json:"divergence_analysis,omitempty"`
}

// ConsensusStatus represents the consensus state
type ConsensusStatus string

const (
	ConsensusReached ConsensusStatus = "consensus_reached"
	Divergent        ConsensusStatus = "divergent"
	PartialConsensus ConsensusStatus = "partial_consensus"
)

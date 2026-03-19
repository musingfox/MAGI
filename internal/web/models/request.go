package models

// EvaluationRequest is the HTTP request body for POST /api/v1/evaluations.
type EvaluationRequest struct {
	Topic               string        `json:"topic"`
	Agents              []AgentConfig `json:"agents"`
	ConsensusStrategy   string        `json:"consensus_strategy,omitempty"`
	ConsensusThreshold  float64       `json:"consensus_threshold,omitempty"`
	MaxDiscussionRounds int           `json:"max_discussion_rounds,omitempty"`
	TimeoutSeconds      int           `json:"timeout_seconds,omitempty"`
}

// AgentConfig is the per-agent configuration accepted in the HTTP request.
type AgentConfig struct {
	Name         string  `json:"name"`
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	SystemPrompt string  `json:"system_prompt,omitempty"`
	Temperature  float64 `json:"temperature,omitempty"`
}

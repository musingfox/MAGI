package consensus

import (
	"context"
	"encoding/json"
	"fmt"
	"magi/pkg/core"
	"magi/pkg/providers"
	"strings"
)

// judgeVerdict is the structured response from the LLM judge
type judgeVerdict struct {
	Status           string   `json:"status"`
	MajorityPosition string   `json:"majority_position"`
	AgreementPoints  []string `json:"agreement_points"`
	DivergentPoints  []string `json:"divergent_points"`
	OutlierAgents    []string `json:"outlier_agents"`
	Confidence       float64  `json:"confidence"`
	Reasoning        string   `json:"reasoning"`
}

// LLMJudgeEngine implements consensus detection using an LLM as judge
// Following L2 pseudocode from arch.md (lines 854-907)
type LLMJudgeEngine struct {
	provider     providers.Provider
	model        string
	systemPrompt string // custom system prompt (empty = use default)
}

// defaultJudgeSystemPrompt is the built-in system prompt for the LLM judge
const defaultJudgeSystemPrompt = "You are an impartial judge evaluating whether AI agents have reached consensus. Analyze their responses objectively. Respond ONLY with valid JSON matching the specified structure."

// NewLLMJudgeEngine creates a new LLM judge engine
func NewLLMJudgeEngine(provider providers.Provider, model string, systemPrompt string) *LLMJudgeEngine {
	return &LLMJudgeEngine{
		provider:     provider,
		model:        model,
		systemPrompt: systemPrompt,
	}
}

// Strategy returns the consensus strategy name
func (e *LLMJudgeEngine) Strategy() string {
	return "judge"
}

// DetectConsensus uses an LLM to judge whether agents have reached consensus
// Following L2 pseudocode from arch.md (lines 854-907)
func (e *LLMJudgeEngine) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	// Check context cancellation first
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context error: %w", err)
	}

	// Validate input
	if len(responses) == 0 {
		return nil, fmt.Errorf("no responses provided")
	}

	// Phase 1: Construct judge prompt
	prompt := buildJudgePrompt(responses)

	// Phase 2: Create judge request
	sysPrompt := defaultJudgeSystemPrompt
	if e.systemPrompt != "" {
		sysPrompt = e.systemPrompt
	}
	judgeReq := providers.CompletionRequest{
		Prompt:       prompt,
		SystemPrompt: sysPrompt,
		Model:        e.model,
		Temperature:  0.1,
	}

	// Phase 3: Call judge provider
	judgeResp, err := e.provider.Complete(ctx, judgeReq)
	if err != nil {
		return nil, fmt.Errorf("judge LLM failed: %w", err)
	}

	// Phase 4: Parse judge verdict
	verdict, err := parseJudgeResponse(judgeResp)
	if err != nil {
		return nil, fmt.Errorf("failed to parse judge response: %w", err)
	}

	// Phase 5: Map verdict to ConsensusResult
	status := mapVerdictToStatus(verdict.Status)

	// Normalize empty slices
	if verdict.AgreementPoints == nil {
		verdict.AgreementPoints = []string{}
	}
	if verdict.DivergentPoints == nil {
		verdict.DivergentPoints = []string{}
	}
	if verdict.OutlierAgents == nil {
		verdict.OutlierAgents = []string{}
	}

	return &core.ConsensusResult{
		Status:           status,
		Confidence:       verdict.Confidence,
		MajorityPosition: verdict.MajorityPosition,
		AgreementPoints:  verdict.AgreementPoints,
		DivergentPoints:  verdict.DivergentPoints,
		OutlierAgents:    verdict.OutlierAgents,
		Reasoning:        verdict.Reasoning,
	}, nil
}

// buildJudgePrompt constructs the prompt for the LLM judge
// Following L2 pseudocode from arch.md (lines 889-907)
func buildJudgePrompt(responses []core.AgentResponse) string {
	var sb strings.Builder

	sb.WriteString("Evaluate whether the following AI agents have reached consensus:\n\n")

	for i, resp := range responses {
		sb.WriteString(fmt.Sprintf("Agent %d (%s):\n", i+1, resp.AgentName))
		if resp.StructuredData != nil {
			sb.WriteString(fmt.Sprintf("Conclusion: %s\n", resp.StructuredData.Conclusion))
			sb.WriteString(fmt.Sprintf("Confidence: %.2f\n", resp.StructuredData.Confidence))
			sb.WriteString(fmt.Sprintf("Reasoning: %s\n", strings.Join(resp.StructuredData.Reasoning, "; ")))
		} else {
			sb.WriteString(fmt.Sprintf("Response: %s\n", resp.ResponseText))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("Determine:\n")
	sb.WriteString("1. Have they reached consensus? (consensus_reached | partial_consensus | divergent)\n")
	sb.WriteString("2. What is the majority position?\n")
	sb.WriteString("3. What points do they agree on?\n")
	sb.WriteString("4. What points do they disagree on?\n")
	sb.WriteString("5. Which agents are outliers (if any)?\n")
	sb.WriteString("6. Provide reasoning for your judgment.\n\n")
	sb.WriteString("Respond with JSON in this exact format:\n")
	sb.WriteString(`{
  "status": "consensus_reached|partial_consensus|divergent",
  "majority_position": "string",
  "agreement_points": ["string"],
  "divergent_points": ["string"],
  "outlier_agents": ["string"],
  "confidence": 0.0,
  "reasoning": "string"
}`)

	return sb.String()
}

// parseJudgeResponse parses the LLM judge's response into a judgeVerdict
func parseJudgeResponse(resp *providers.CompletionResponse) (*judgeVerdict, error) {
	// First try to use StructuredData if already parsed
	if resp.StructuredData != nil {
		if verdict, ok := resp.StructuredData.(judgeVerdict); ok {
			return &verdict, nil
		}
		// Try pointer type
		if verdict, ok := resp.StructuredData.(*judgeVerdict); ok {
			return verdict, nil
		}
		// Try to re-marshal and unmarshal via JSON
		data, err := json.Marshal(resp.StructuredData)
		if err == nil {
			var verdict judgeVerdict
			if err := json.Unmarshal(data, &verdict); err == nil {
				return &verdict, nil
			}
		}
	}

	// Fall back to parsing the text response
	text := strings.TrimSpace(resp.Text)

	// Try to extract JSON from text (in case there's surrounding text)
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end > start {
		text = text[start : end+1]
	}

	var verdict judgeVerdict
	if err := json.Unmarshal([]byte(text), &verdict); err != nil {
		return nil, fmt.Errorf("invalid JSON in judge response: %w", err)
	}

	return &verdict, nil
}

// mapVerdictToStatus converts a verdict string to ConsensusStatus
func mapVerdictToStatus(status string) core.ConsensusStatus {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "consensus_reached":
		return core.ConsensusReached
	case "partial_consensus":
		return core.PartialConsensus
	default:
		return core.Divergent
	}
}

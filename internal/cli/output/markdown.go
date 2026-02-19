package output

import (
	"fmt"
	"strings"

	"magi/pkg/core"
)

// MarkdownFormatter formats evaluation results as Markdown
type MarkdownFormatter struct{}

// NewMarkdownFormatter creates a new Markdown formatter
func NewMarkdownFormatter() *MarkdownFormatter {
	return &MarkdownFormatter{}
}

// Format formats the evaluation result as Markdown
func (f *MarkdownFormatter) Format(result *core.EvaluationResult) (string, error) {
	var output strings.Builder

	// Title
	output.WriteString(fmt.Sprintf("# Evaluation Result\n\n"))

	// Metadata table
	output.WriteString("## Overview\n\n")
	output.WriteString("| Field | Value |\n")
	output.WriteString("|-------|-------|\n")
	output.WriteString(fmt.Sprintf("| **ID** | `%s` |\n", result.ID))
	output.WriteString(fmt.Sprintf("| **Topic** | %s |\n", result.Topic))
	output.WriteString(fmt.Sprintf("| **Status** | %s |\n", result.Status))
	output.WriteString(fmt.Sprintf("| **Duration** | %s |\n", result.TotalTime))
	output.WriteString(fmt.Sprintf("| **Discussion Rounds** | %d |\n", result.DiscussionRounds))
	output.WriteString("\n")

	// Consensus result
	if result.ConsensusResult != nil {
		output.WriteString("## Consensus\n\n")
		output.WriteString(fmt.Sprintf("**Status**: %s\n\n", result.ConsensusResult.Status))
		output.WriteString(fmt.Sprintf("**Confidence**: %.2f\n\n", result.ConsensusResult.Confidence))
		output.WriteString(fmt.Sprintf("**Position**: %s\n\n", result.ConsensusResult.MajorityPosition))

		if len(result.ConsensusResult.AgreementPoints) > 0 {
			output.WriteString("### Agreement Points\n\n")
			for _, point := range result.ConsensusResult.AgreementPoints {
				output.WriteString(fmt.Sprintf("- %s\n", point))
			}
			output.WriteString("\n")
		}

		if len(result.ConsensusResult.DivergentPoints) > 0 {
			output.WriteString("### Divergent Points\n\n")
			for _, point := range result.ConsensusResult.DivergentPoints {
				output.WriteString(fmt.Sprintf("- %s\n", point))
			}
			output.WriteString("\n")
		}

		if result.ConsensusResult.Reasoning != "" {
			output.WriteString("### Reasoning\n\n")
			output.WriteString(result.ConsensusResult.Reasoning + "\n\n")
		}
	}

	// Agent responses
	if len(result.AgentResponses) > 0 {
		output.WriteString("## Agent Responses\n\n")
		for i, resp := range result.AgentResponses {
			output.WriteString(fmt.Sprintf("### %d. %s\n\n", i+1, resp.AgentName))
			output.WriteString(fmt.Sprintf("- **Provider**: %s\n", resp.Provider))
			output.WriteString(fmt.Sprintf("- **Model**: %s\n", resp.Model))
			output.WriteString(fmt.Sprintf("- **Execution Time**: %s\n", resp.ExecutionTime))
			output.WriteString(fmt.Sprintf("- **Tokens Used**: %d\n\n", resp.TokensUsed))

			if resp.Error != "" {
				output.WriteString(fmt.Sprintf("**Error**: %s\n\n", resp.Error))
			} else {
				output.WriteString("**Response**:\n\n")
				output.WriteString(fmt.Sprintf("> %s\n\n", resp.ResponseText))
			}
		}
	}

	// Clarification needed
	if result.ClarificationNeeded && len(result.ClarificationQuestions) > 0 {
		output.WriteString("## Clarification Needed\n\n")
		for i, question := range result.ClarificationQuestions {
			output.WriteString(fmt.Sprintf("%d. %s\n", i+1, question))
		}
		output.WriteString("\n")
	}

	// Final conclusion
	if result.FinalConclusion != "" {
		output.WriteString("## Final Conclusion\n\n")
		output.WriteString(result.FinalConclusion + "\n")
	}

	return output.String(), nil
}

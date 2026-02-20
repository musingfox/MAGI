package output

import (
	"fmt"
	"strings"

	"magi/pkg/core"
)

// MarkdownFormatter formats evaluation results as Markdown
type MarkdownFormatter struct {
	detail bool
}

// NewMarkdownFormatter creates a new Markdown formatter
func NewMarkdownFormatter(detail bool) *MarkdownFormatter {
	return &MarkdownFormatter{detail: detail}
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

		// Prominent consensus summary
		statusEmoji := f.getStatusEmoji(result.ConsensusResult.Status)
		output.WriteString(fmt.Sprintf("%s **%s**\n\n", statusEmoji, result.ConsensusResult.MajorityPosition))

		output.WriteString(fmt.Sprintf("- **Status**: %s\n", result.ConsensusResult.Status))
		output.WriteString(fmt.Sprintf("- **Confidence**: %.0f%%\n\n", result.ConsensusResult.Confidence*100))

		if result.ConsensusResult.Reasoning != "" {
			output.WriteString("### Reasoning\n\n")
			output.WriteString(result.ConsensusResult.Reasoning + "\n\n")
		}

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
	}

	// Agent Conclusions (if structured data available)
	if f.hasStructuredData(result.AgentResponses) {
		output.WriteString("## Agent Conclusions\n\n")
		for _, resp := range result.AgentResponses {
			if resp.StructuredData != nil {
				f.writeAgentConclusion(&output, &resp)
			}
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
				responseText := resp.ResponseText
				if !f.detail && len(responseText) > 500 {
					responseText = responseText[:500] + "...\n\n_(Response truncated. Use `--detail` to see full content)_"
				}
				output.WriteString(fmt.Sprintf("> %s\n\n", responseText))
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

func (f *MarkdownFormatter) writeAgentConclusion(out *strings.Builder, resp *core.AgentResponse) {
	data := resp.StructuredData
	out.WriteString(fmt.Sprintf("**%s**: %s _(confidence: %.0f%%)_\n\n",
		resp.AgentName, data.Conclusion, data.Confidence*100))

	if f.detail {
		if len(data.Reasoning) > 0 {
			out.WriteString("- **Reasoning**:\n")
			for _, r := range data.Reasoning {
				out.WriteString(fmt.Sprintf("  - %s\n", r))
			}
		}
		if len(data.Concerns) > 0 {
			out.WriteString("- **Concerns**:\n")
			for _, c := range data.Concerns {
				out.WriteString(fmt.Sprintf("  - %s\n", c))
			}
		}
		if len(data.Alternatives) > 0 {
			out.WriteString("- **Alternatives**:\n")
			for _, a := range data.Alternatives {
				out.WriteString(fmt.Sprintf("  - %s\n", a))
			}
		}
		out.WriteString("\n")
	}
}

func (f *MarkdownFormatter) hasStructuredData(responses []core.AgentResponse) bool {
	for _, resp := range responses {
		if resp.StructuredData != nil {
			return true
		}
	}
	return false
}

func (f *MarkdownFormatter) getStatusEmoji(status core.ConsensusStatus) string {
	switch status {
	case core.ConsensusReached:
		return "✅"
	case core.Divergent:
		return "❌"
	case core.PartialConsensus:
		return "⚠️"
	default:
		return "ℹ️"
	}
}

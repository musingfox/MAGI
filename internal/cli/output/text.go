package output

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"magi/pkg/core"
)

// TextFormatter formats evaluation results as human-readable text
type TextFormatter struct {
	colorize bool
	detail   bool
}

// NewTextFormatter creates a new text formatter
func NewTextFormatter(colorize bool, detail bool) *TextFormatter {
	return &TextFormatter{
		colorize: colorize,
		detail:   detail,
	}
}

// Format formats the evaluation result as text
func (f *TextFormatter) Format(result *core.EvaluationResult) (string, error) {
	var output strings.Builder

	// Header
	f.writeHeader(&output, "Evaluation Result")
	output.WriteString("\n")

	// Basic info
	f.writeField(&output, "ID", result.ID)
	f.writeField(&output, "Topic", result.Topic)
	f.writeField(&output, "Status", string(result.Status))
	f.writeField(&output, "Duration", result.TotalTime.String())
	f.writeField(&output, "Discussion Rounds", fmt.Sprintf("%d", result.DiscussionRounds))
	output.WriteString("\n")

	// Consensus Summary - prominently displayed
	if result.ConsensusResult != nil {
		f.writeHeader(&output, "Consensus Summary")
		output.WriteString("\n")

		// Show status with visual indicator
		statusIcon := f.getStatusIcon(result.ConsensusResult.Status)
		f.writeHighlight(&output, fmt.Sprintf("%s %s", statusIcon, result.ConsensusResult.MajorityPosition))
		output.WriteString("\n")

		f.writeField(&output, "Confidence", fmt.Sprintf("%.0f%%", result.ConsensusResult.Confidence*100))

		if result.ConsensusResult.Reasoning != "" {
			output.WriteString("\n")
			f.writeSection(&output, "Reasoning")
			output.WriteString(f.wrapText(result.ConsensusResult.Reasoning, 2))
			output.WriteString("\n")
		}

		if len(result.ConsensusResult.AgreementPoints) > 0 {
			output.WriteString("\n")
			f.writeSection(&output, "Agreement Points")
			for _, point := range result.ConsensusResult.AgreementPoints {
				output.WriteString(fmt.Sprintf("  - %s\n", point))
			}
		}

		if len(result.ConsensusResult.DivergentPoints) > 0 {
			output.WriteString("\n")
			f.writeSection(&output, "Divergent Points")
			for _, point := range result.ConsensusResult.DivergentPoints {
				output.WriteString(fmt.Sprintf("  - %s\n", point))
			}
		}
		output.WriteString("\n")
	}

	// Agent Conclusions - show structured conclusions if available
	if f.hasStructuredData(result.AgentResponses) {
		f.writeHeader(&output, "Agent Conclusions")
		output.WriteString("\n")
		for _, resp := range result.AgentResponses {
			if resp.StructuredData != nil {
				f.writeAgentConclusion(&output, &resp)
			}
		}
		output.WriteString("\n")
	}

	// Agent responses
	if len(result.AgentResponses) > 0 {
		f.writeHeader(&output, "Agent Responses")
		for i, resp := range result.AgentResponses {
			output.WriteString(fmt.Sprintf("\n%d. %s (%s/%s)\n", i+1, resp.AgentName, resp.Provider, resp.Model))
			output.WriteString(fmt.Sprintf("   Time: %s | Tokens: %d\n", resp.ExecutionTime, resp.TokensUsed))
			if resp.Error != "" {
				f.writeError(&output, "   Error: "+resp.Error)
			} else {
				f.writeAgentResponse(&output, &resp)
			}
		}
		output.WriteString("\n")
	}

	// Clarification needed
	if result.ClarificationNeeded && len(result.ClarificationQuestions) > 0 {
		f.writeHeader(&output, "Clarification Needed")
		for i, question := range result.ClarificationQuestions {
			output.WriteString(fmt.Sprintf("%d. %s\n", i+1, question))
		}
		output.WriteString("\n")
	}

	return output.String(), nil
}

func (f *TextFormatter) writeAgentConclusion(out *strings.Builder, resp *core.AgentResponse) {
	data := resp.StructuredData
	out.WriteString(fmt.Sprintf("  %s:\n", resp.AgentName))
	out.WriteString(fmt.Sprintf("    Conclusion: %s (confidence: %.0f%%)\n",
		data.Conclusion, data.Confidence*100))

	if f.detail {
		if len(data.Reasoning) > 0 {
			out.WriteString("    Reasoning:\n")
			for _, r := range data.Reasoning {
				out.WriteString(fmt.Sprintf("      - %s\n", r))
			}
		}
		if len(data.Concerns) > 0 {
			out.WriteString("    Concerns:\n")
			for _, c := range data.Concerns {
				out.WriteString(fmt.Sprintf("      - %s\n", c))
			}
		}
		if len(data.Alternatives) > 0 {
			out.WriteString("    Alternatives:\n")
			for _, a := range data.Alternatives {
				out.WriteString(fmt.Sprintf("      - %s\n", a))
			}
		}
	}
	out.WriteString("\n")
}

func (f *TextFormatter) writeAgentResponse(out *strings.Builder, resp *core.AgentResponse) {
	text := resp.ResponseText
	if !f.detail && len(text) > 200 {
		text = f.truncate(text, 200)
	}

	// Indent the response text
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		out.WriteString(fmt.Sprintf("   %s\n", line))
	}
}

func (f *TextFormatter) hasStructuredData(responses []core.AgentResponse) bool {
	for _, resp := range responses {
		if resp.StructuredData != nil {
			return true
		}
	}
	return false
}

func (f *TextFormatter) getStatusIcon(status core.ConsensusStatus) string {
	switch status {
	case core.ConsensusReached:
		if f.colorize {
			return color.GreenString("✓")
		}
		return "✓"
	case core.Divergent:
		if f.colorize {
			return color.RedString("✗")
		}
		return "✗"
	case core.PartialConsensus:
		if f.colorize {
			return color.YellowString("~")
		}
		return "~"
	default:
		return "·"
	}
}

func (f *TextFormatter) writeHeader(out *strings.Builder, text string) {
	if f.colorize {
		out.WriteString(color.New(color.Bold, color.FgCyan).Sprint("=== " + text + " ===\n"))
	} else {
		out.WriteString(fmt.Sprintf("=== %s ===\n", text))
	}
}

func (f *TextFormatter) writeSection(out *strings.Builder, text string) {
	if f.colorize {
		out.WriteString(color.New(color.Bold).Sprint(text + ":\n"))
	} else {
		out.WriteString(fmt.Sprintf("%s:\n", text))
	}
}

func (f *TextFormatter) writeField(out *strings.Builder, label, value string) {
	if f.colorize {
		out.WriteString(fmt.Sprintf("%s: %s\n",
			color.New(color.FgYellow).Sprint(label),
			value))
	} else {
		out.WriteString(fmt.Sprintf("%s: %s\n", label, value))
	}
}

func (f *TextFormatter) writeHighlight(out *strings.Builder, text string) {
	if f.colorize {
		out.WriteString(color.New(color.Bold, color.FgGreen).Sprintln(text))
	} else {
		out.WriteString(fmt.Sprintf(">>> %s\n", text))
	}
}

func (f *TextFormatter) writeError(out *strings.Builder, text string) {
	if f.colorize {
		out.WriteString(color.New(color.FgRed).Sprintln(text))
	} else {
		out.WriteString(text + "\n")
	}
}

func (f *TextFormatter) truncate(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}

func (f *TextFormatter) wrapText(text string, indent int) string {
	prefix := strings.Repeat(" ", indent)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n") + "\n"
}

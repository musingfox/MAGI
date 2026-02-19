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
}

// NewTextFormatter creates a new text formatter
func NewTextFormatter(colorize bool) *TextFormatter {
	return &TextFormatter{colorize: colorize}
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

	// Consensus result
	if result.ConsensusResult != nil {
		f.writeHeader(&output, "Consensus")
		f.writeField(&output, "Status", string(result.ConsensusResult.Status))
		f.writeField(&output, "Confidence", fmt.Sprintf("%.2f", result.ConsensusResult.Confidence))
		f.writeField(&output, "Position", result.ConsensusResult.MajorityPosition)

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

	// Agent responses
	if len(result.AgentResponses) > 0 {
		f.writeHeader(&output, "Agent Responses")
		for i, resp := range result.AgentResponses {
			output.WriteString(fmt.Sprintf("\n%d. %s (%s/%s)\n", i+1, resp.AgentName, resp.Provider, resp.Model))
			output.WriteString(fmt.Sprintf("   Time: %s | Tokens: %d\n", resp.ExecutionTime, resp.TokensUsed))
			if resp.Error != "" {
				f.writeError(&output, "   Error: "+resp.Error)
			} else {
				output.WriteString(fmt.Sprintf("   %s\n", f.truncate(resp.ResponseText, 200)))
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

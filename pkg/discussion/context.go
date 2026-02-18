package discussion

import (
	"fmt"
	"magi/pkg/core"
	"strings"
)

// BuildDiscussionContext builds a context string for the next discussion round
// Following L2 pseudocode from arch.md (lines 975-986)
func BuildDiscussionContext(responses []core.AgentResponse, originalTopic string) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Original topic: %s\n\n", originalTopic))
	sb.WriteString("Previous round responses:\n\n")

	for i, resp := range responses {
		sb.WriteString(fmt.Sprintf("Agent %d (%s) said:\n", i+1, resp.AgentName))

		if resp.StructuredData != nil {
			sb.WriteString(fmt.Sprintf("Conclusion: %s\n", resp.StructuredData.Conclusion))
			if len(resp.StructuredData.Reasoning) > 0 {
				sb.WriteString(fmt.Sprintf("Reasoning: %s\n", strings.Join(resp.StructuredData.Reasoning, "; ")))
			}
		} else {
			sb.WriteString(resp.ResponseText)
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	sb.WriteString("Based on the above perspectives, provide your updated analysis and conclusion.\n")
	sb.WriteString("Consider the other agents' viewpoints and refine your position if warranted.\n")

	return sb.String()
}

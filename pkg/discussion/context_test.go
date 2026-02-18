package discussion

import (
	"magi/pkg/core"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBuildDiscussionContext_BasicFormat(t *testing.T) {
	responses := []core.AgentResponse{
		{
			AgentName:    "conservative_agent",
			ResponseText: "We should proceed carefully with risk mitigation.",
			Timestamp:    time.Now(),
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed with caution",
				Confidence: 0.8,
				Reasoning:  []string{"Market risk exists", "Budget is sufficient"},
			},
		},
		{
			AgentName:    "creative_agent",
			ResponseText: "We should move boldly and fast.",
			Timestamp:    time.Now(),
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Proceed aggressively",
				Confidence: 0.9,
				Reasoning:  []string{"First mover advantage", "Market window is now"},
			},
		},
	}

	context := BuildDiscussionContext(responses, "Should we launch the product?")

	// Must include original topic
	assert.Contains(t, context, "Should we launch the product?")

	// Must include agent names
	assert.Contains(t, context, "conservative_agent")
	assert.Contains(t, context, "creative_agent")

	// Must include response content (either text or structured)
	assert.Contains(t, context, "Proceed with caution")
	assert.Contains(t, context, "Proceed aggressively")

	// Must include instruction to consider others' views
	assert.True(t,
		strings.Contains(context, "updated") || strings.Contains(context, "refine"),
		"context should ask agents to update/refine their views",
	)
}

func TestBuildDiscussionContext_IncludesReasoningPoints(t *testing.T) {
	responses := []core.AgentResponse{
		{
			AgentName:    "agent1",
			ResponseText: "Reasoning here",
			StructuredData: &core.AgentStructuredResponse{
				Conclusion: "Go",
				Confidence: 0.9,
				Reasoning:  []string{"Strong market demand", "Technical feasibility"},
			},
		},
	}

	context := BuildDiscussionContext(responses, "Topic")

	assert.Contains(t, context, "Strong market demand")
	assert.Contains(t, context, "Technical feasibility")
}

func TestBuildDiscussionContext_FallsBackToResponseText(t *testing.T) {
	// When StructuredData is nil, use ResponseText
	responses := []core.AgentResponse{
		{
			AgentName:      "agent1",
			ResponseText:   "I think we should proceed based on these reasons...",
			StructuredData: nil,
		},
	}

	context := BuildDiscussionContext(responses, "Topic")

	assert.Contains(t, context, "I think we should proceed based on these reasons...")
}

func TestBuildDiscussionContext_NumbersAgents(t *testing.T) {
	responses := []core.AgentResponse{
		{AgentName: "agent1", ResponseText: "Response 1", StructuredData: nil},
		{AgentName: "agent2", ResponseText: "Response 2", StructuredData: nil},
		{AgentName: "agent3", ResponseText: "Response 3", StructuredData: nil},
	}

	context := BuildDiscussionContext(responses, "Topic")

	// Should number agents for readability
	assert.Contains(t, context, "1")
	assert.Contains(t, context, "2")
	assert.Contains(t, context, "3")
}

func TestBuildDiscussionContext_EmptyResponses(t *testing.T) {
	context := BuildDiscussionContext([]core.AgentResponse{}, "Topic")

	// Should still include topic
	assert.Contains(t, context, "Topic")
	// Should still be non-empty (at minimum contains topic and instructions)
	assert.NotEmpty(t, context)
}

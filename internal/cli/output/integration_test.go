package output

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/pkg/core"
)

// TestOutputFormatsIntegration demonstrates the improved output formatting
func TestOutputFormatsIntegration(t *testing.T) {
	t.Run("text format shows clear consensus with summary", func(t *testing.T) {
		result := &core.EvaluationResult{
			ID:    "eval-001",
			Topic: "Should we migrate to microservices architecture?",
			AgentResponses: []core.AgentResponse{
				{
					AgentName:     "Architect-GPT4",
					Provider:      "openai",
					Model:         "gpt-4",
					ResponseText:  strings.Repeat("Detailed analysis of microservices benefits and drawbacks. ", 20),
					ExecutionTime: 3 * time.Second,
					TokensUsed:    450,
					StructuredData: &core.AgentStructuredResponse{
						Conclusion: "Migrate incrementally with service boundaries",
						Confidence: 0.85,
						Reasoning: []string{
							"Team has experience with distributed systems",
							"Current monolith is becoming difficult to maintain",
							"Clear service boundaries already identified",
						},
						Concerns: []string{
							"Operational complexity increases",
							"Need to invest in observability tools",
						},
					},
				},
				{
					AgentName:     "DevOps-Claude",
					Provider:      "anthropic",
					Model:         "claude-3-opus",
					ResponseText:  strings.Repeat("Operations perspective on microservices adoption. ", 15),
					ExecutionTime: 2 * time.Second,
					TokensUsed:    380,
					StructuredData: &core.AgentStructuredResponse{
						Conclusion: "Adopt with strong DevOps foundation",
						Confidence: 0.78,
						Reasoning: []string{
							"Infrastructure automation is mature",
							"Team understands container orchestration",
						},
						Concerns: []string{
							"Monitoring complexity",
							"Debugging distributed issues",
						},
					},
				},
			},
			ConsensusResult: &core.ConsensusResult{
				Status:           core.ConsensusReached,
				Confidence:       0.82,
				MajorityPosition: "Adopt microservices with incremental migration strategy",
				AgreementPoints: []string{
					"Start with clear service boundaries",
					"Invest in DevOps tooling upfront",
					"Migrate incrementally, not big bang",
				},
				DivergentPoints: []string{
					"Timeline for full migration",
				},
				Reasoning: "Both agents agree on incremental adoption with strong operational foundation. The main difference is in timeline expectations.",
			},
			DiscussionRounds: 1,
			TotalTime:        5 * time.Second,
			Status:           core.StatusConsensus,
		}

		t.Run("default mode truncates responses", func(t *testing.T) {
			formatter := NewTextFormatter(false, false)
			output, err := formatter.Format(result)
			require.NoError(t, err)

			// Should show consensus summary prominently
			assert.Contains(t, output, "Consensus Summary")
			assert.Contains(t, output, "Adopt microservices with incremental migration strategy")
			assert.Contains(t, output, "82%") // Confidence percentage

			// Should show agent conclusions
			assert.Contains(t, output, "Agent Conclusions")
			assert.Contains(t, output, "Architect-GPT4")
			assert.Contains(t, output, "Migrate incrementally with service boundaries")

			// Should truncate long responses
			assert.Contains(t, output, "...")

			// Should NOT show detailed reasoning/concerns in default mode
			assert.NotContains(t, output, "Team has experience with distributed systems")
		})

		t.Run("detail mode shows full content", func(t *testing.T) {
			formatter := NewTextFormatter(false, true)
			output, err := formatter.Format(result)
			require.NoError(t, err)

			// Should show consensus summary
			assert.Contains(t, output, "Consensus Summary")
			assert.Contains(t, output, "Adopt microservices with incremental migration strategy")

			// Should show agent conclusions with details
			assert.Contains(t, output, "Agent Conclusions")
			assert.Contains(t, output, "Reasoning:")
			assert.Contains(t, output, "Team has experience with distributed systems")
			assert.Contains(t, output, "Concerns:")
			assert.Contains(t, output, "Operational complexity increases")

			// Should show full response text
			fullResponseText := strings.Repeat("Detailed analysis of microservices benefits and drawbacks. ", 20)
			assert.Contains(t, output, fullResponseText)
		})
	})

	t.Run("markdown format with detail flag", func(t *testing.T) {
		result := createTestResultWithStructuredData()

		formatter := NewMarkdownFormatter(true)
		output, err := formatter.Format(result)
		require.NoError(t, err)

		// Should have prominent consensus
		assert.Contains(t, output, "✅")
		assert.Contains(t, output, result.ConsensusResult.MajorityPosition)

		// Should show detailed structured data
		assert.Contains(t, output, "Reasoning")
		assert.Contains(t, output, "Enables horizontal scaling")
		assert.Contains(t, output, "Concerns")
	})

	t.Run("comparison of output modes", func(t *testing.T) {
		result := createTestResultWithStructuredData()
		longText := strings.Repeat("This is a detailed analysis paragraph. ", 30)
		result.AgentResponses[0].ResponseText = longText

		// Default mode
		defaultFormatter := NewTextFormatter(false, false)
		defaultOutput, err := defaultFormatter.Format(result)
		require.NoError(t, err)

		// Detail mode
		detailFormatter := NewTextFormatter(false, true)
		detailOutput, err := detailFormatter.Format(result)
		require.NoError(t, err)

		// Detail mode should be longer
		assert.Greater(t, len(detailOutput), len(defaultOutput))

		// Default mode should have truncation
		assert.Contains(t, defaultOutput, "...")

		// Detail mode should have full text
		assert.Contains(t, detailOutput, longText)
	})
}

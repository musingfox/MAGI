package output

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/pkg/core"
)

func createTestResult() *core.EvaluationResult {
	return &core.EvaluationResult{
		ID:    "test-123",
		Topic: "Should we adopt microservices?",
		AgentResponses: []core.AgentResponse{
			{
				AgentName:     "agent1",
				Provider:      "openai",
				Model:         "gpt-4",
				ResponseText:  "Microservices provide scalability benefits.",
				Timestamp:     time.Now(),
				ExecutionTime: 2 * time.Second,
				TokensUsed:    100,
			},
			{
				AgentName:     "agent2",
				Provider:      "anthropic",
				Model:         "claude-3",
				ResponseText:  "Microservices add operational complexity.",
				Timestamp:     time.Now(),
				ExecutionTime: 3 * time.Second,
				TokensUsed:    150,
			},
		},
		ConsensusResult: &core.ConsensusResult{
			Status:           core.ConsensusReached,
			Confidence:       0.85,
			MajorityPosition: "Adopt microservices with careful planning",
			AgreementPoints:  []string{"Scalability is important", "Team readiness matters"},
			DivergentPoints:  []string{"Timing of adoption"},
			Reasoning:        "Agents reached consensus on adoption with planning",
		},
		DiscussionRounds: 0,
		TotalTime:        5 * time.Second,
		Status:           core.StatusConsensus,
	}
}

func TestTextFormatter(t *testing.T) {
	t.Run("formats basic result", func(t *testing.T) {
		formatter := NewTextFormatter(false)
		result := createTestResult()

		output, err := formatter.Format(result)
		require.NoError(t, err)

		assert.Contains(t, output, "Evaluation Result")
		assert.Contains(t, output, result.Topic)
		assert.Contains(t, output, string(result.Status))
		assert.Contains(t, output, result.ConsensusResult.MajorityPosition)
	})

	t.Run("handles nil consensus result", func(t *testing.T) {
		formatter := NewTextFormatter(false)
		result := createTestResult()
		result.ConsensusResult = nil

		output, err := formatter.Format(result)
		require.NoError(t, err)
		assert.Contains(t, output, result.Topic)
	})

	t.Run("colored output when enabled", func(t *testing.T) {
		formatter := NewTextFormatter(true)
		result := createTestResult()

		output, err := formatter.Format(result)
		require.NoError(t, err)
		// Colored output should have ANSI escape codes
		assert.NotEmpty(t, output)
	})
}

func TestJSONFormatter(t *testing.T) {
	t.Run("produces valid JSON", func(t *testing.T) {
		formatter := NewJSONFormatter(false)
		result := createTestResult()

		output, err := formatter.Format(result)
		require.NoError(t, err)

		// Verify it's valid JSON
		var parsed map[string]interface{}
		err = json.Unmarshal([]byte(output), &parsed)
		require.NoError(t, err)

		assert.Equal(t, result.ID, parsed["id"])
		assert.Equal(t, result.Topic, parsed["topic"])
	})

	t.Run("pretty prints when enabled", func(t *testing.T) {
		formatter := NewJSONFormatter(true)
		result := createTestResult()

		output, err := formatter.Format(result)
		require.NoError(t, err)

		// Pretty-printed JSON should have newlines
		assert.Contains(t, output, "\n")
	})

	t.Run("handles nil consensus result", func(t *testing.T) {
		formatter := NewJSONFormatter(false)
		result := createTestResult()
		result.ConsensusResult = nil

		output, err := formatter.Format(result)
		require.NoError(t, err)

		var parsed map[string]interface{}
		err = json.Unmarshal([]byte(output), &parsed)
		require.NoError(t, err)
	})
}

func TestMarkdownFormatter(t *testing.T) {
	t.Run("produces valid markdown", func(t *testing.T) {
		formatter := NewMarkdownFormatter()
		result := createTestResult()

		output, err := formatter.Format(result)
		require.NoError(t, err)

		// Check for markdown elements
		assert.Contains(t, output, "#") // Headers
		assert.Contains(t, output, result.Topic)
		assert.Contains(t, output, "**") // Bold text
	})

	t.Run("includes agent responses", func(t *testing.T) {
		formatter := NewMarkdownFormatter()
		result := createTestResult()

		output, err := formatter.Format(result)
		require.NoError(t, err)

		for _, agent := range result.AgentResponses {
			assert.Contains(t, output, agent.AgentName)
		}
	})

	t.Run("handles nil consensus result", func(t *testing.T) {
		formatter := NewMarkdownFormatter()
		result := createTestResult()
		result.ConsensusResult = nil

		output, err := formatter.Format(result)
		require.NoError(t, err)
		assert.Contains(t, output, result.Topic)
	})
}

func TestFormatterFactory(t *testing.T) {
	t.Run("creates text formatter", func(t *testing.T) {
		formatter, err := NewFormatter("text", false)
		require.NoError(t, err)
		assert.NotNil(t, formatter)

		result := createTestResult()
		output, err := formatter.Format(result)
		require.NoError(t, err)
		assert.NotEmpty(t, output)
	})

	t.Run("creates json formatter", func(t *testing.T) {
		formatter, err := NewFormatter("json", false)
		require.NoError(t, err)
		assert.NotNil(t, formatter)

		result := createTestResult()
		output, err := formatter.Format(result)
		require.NoError(t, err)

		// Verify JSON
		var parsed map[string]interface{}
		err = json.Unmarshal([]byte(output), &parsed)
		require.NoError(t, err)
	})

	t.Run("creates markdown formatter", func(t *testing.T) {
		formatter, err := NewFormatter("markdown", false)
		require.NoError(t, err)
		assert.NotNil(t, formatter)

		result := createTestResult()
		output, err := formatter.Format(result)
		require.NoError(t, err)
		assert.Contains(t, output, "#")
	})

	t.Run("errors on invalid format", func(t *testing.T) {
		_, err := NewFormatter("invalid", false)
		assert.Error(t, err)
	})
}

func TestFormatterEdgeCases(t *testing.T) {
	t.Run("handles empty agent responses", func(t *testing.T) {
		result := &core.EvaluationResult{
			ID:              "test",
			Topic:           "Test topic",
			AgentResponses:  []core.AgentResponse{},
			ConsensusResult: nil,
			Status:          core.StatusFailed,
		}

		formatters := []Formatter{
			NewTextFormatter(false),
			NewJSONFormatter(false),
			NewMarkdownFormatter(),
		}

		for _, formatter := range formatters {
			output, err := formatter.Format(result)
			require.NoError(t, err)
			assert.NotEmpty(t, output)
		}
	})

	t.Run("handles discussion rounds", func(t *testing.T) {
		result := createTestResult()
		result.DiscussionRounds = 3

		formatter := NewTextFormatter(false)
		output, err := formatter.Format(result)
		require.NoError(t, err)
		assert.Contains(t, output, "3")
	})

	t.Run("handles clarification needed", func(t *testing.T) {
		result := createTestResult()
		result.ClarificationNeeded = true
		result.ClarificationQuestions = []string{"Question 1?", "Question 2?"}

		formatter := NewTextFormatter(false)
		output, err := formatter.Format(result)
		require.NoError(t, err)
		assert.Contains(t, strings.ToLower(output), "clarification")
	})
}

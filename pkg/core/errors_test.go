package core

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrorTypes(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "provider not found error",
			err:      ErrProviderNotFound,
			expected: "provider not found",
		},
		{
			name:     "consensus timeout error",
			err:      ErrConsensusTimeout,
			expected: "consensus detection timeout",
		},
		{
			name:     "all agents failed error",
			err:      ErrAllAgentsFailed,
			expected: "all agents failed",
		},
		{
			name:     "insufficient agents error",
			err:      ErrInsufficientAgents,
			expected: "insufficient valid agent responses",
		},
		{
			name:     "invalid config error",
			err:      ErrInvalidConfig,
			expected: "invalid configuration",
		},
		{
			name:     "agent timeout error",
			err:      ErrAgentTimeout,
			expected: "agent execution timeout",
		},
		{
			name:     "invalid agent config error",
			err:      ErrInvalidAgentConfig,
			expected: "invalid agent configuration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.EqualError(t, tt.err, tt.expected)
		})
	}
}

func TestErrorComparison(t *testing.T) {
	t.Run("errors.Is works with custom errors", func(t *testing.T) {
		err := ErrProviderNotFound
		assert.True(t, errors.Is(err, ErrProviderNotFound))
		assert.False(t, errors.Is(err, ErrConsensusTimeout))
	})

	t.Run("wrapped errors", func(t *testing.T) {
		wrappedErr := NewProviderError("openai", errors.New("connection failed"))
		assert.Error(t, wrappedErr)
		assert.Contains(t, wrappedErr.Error(), "openai")
		assert.Contains(t, wrappedErr.Error(), "connection failed")
	})
}

func TestProviderError(t *testing.T) {
	t.Run("create provider error", func(t *testing.T) {
		err := NewProviderError("anthropic", errors.New("rate limit exceeded"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "anthropic")
		assert.Contains(t, err.Error(), "rate limit exceeded")
	})

	t.Run("provider error with nil cause", func(t *testing.T) {
		err := NewProviderError("openai", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "openai")
	})
}

func TestAgentError(t *testing.T) {
	t.Run("create agent error", func(t *testing.T) {
		err := NewAgentError("test_agent", errors.New("timeout"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "test_agent")
		assert.Contains(t, err.Error(), "timeout")
	})

	t.Run("agent error with nil cause", func(t *testing.T) {
		err := NewAgentError("agent1", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "agent1")
	})
}

func TestValidationError(t *testing.T) {
	t.Run("create validation error", func(t *testing.T) {
		err := NewValidationError("agents", "at least 2 agents required")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "agents")
		assert.Contains(t, err.Error(), "at least 2 agents required")
	})

	t.Run("empty field name", func(t *testing.T) {
		err := NewValidationError("", "invalid value")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid value")
	})
}

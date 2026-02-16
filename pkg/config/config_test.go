package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConfig(t *testing.T) {
	t.Run("valid config structure", func(t *testing.T) {
		cfg := &Config{
			General: GeneralConfig{
				Version:     "1.0",
				Environment: "development",
			},
			Agents: []AgentConfig{
				{
					Name:         "test_agent",
					Provider:     "openai",
					Model:        "gpt-4",
					SystemPrompt: "You are helpful",
					Temperature:  0.7,
				},
			},
			Consensus: ConsensusConfig{
				Strategy:           "structured",
				Threshold:          0.85,
				MaxDiscussionRounds: 3,
				EnableLLMJudge:     true,
			},
			Execution: ExecutionConfig{
				TimeoutPerAgent: 60,
				Parallel:        true,
				RetryOnFailure:  true,
				MaxRetries:      2,
				AgentPoolSize:   10,
			},
			Providers: ProvidersConfig{
				OpenAIAPIKey:     "test-openai-key",
				AnthropicAPIKey:  "test-anthropic-key",
				GoogleAPIKey:     "test-google-key",
				OllamaBaseURL:    "http://localhost:11434",
			},
			Logging: LoggingConfig{
				Level:  "info",
				Format: "json",
				Output: "stdout",
			},
		}

		assert.Equal(t, "1.0", cfg.General.Version)
		assert.Equal(t, "development", cfg.General.Environment)
		assert.Len(t, cfg.Agents, 1)
		assert.Equal(t, "structured", cfg.Consensus.Strategy)
		assert.Equal(t, 60, cfg.Execution.TimeoutPerAgent)
		assert.True(t, cfg.Execution.Parallel)
		assert.Equal(t, "info", cfg.Logging.Level)
	})
}

func TestAgentConfig(t *testing.T) {
	t.Run("complete agent config", func(t *testing.T) {
		agent := AgentConfig{
			Name:         "test_agent",
			Provider:     "anthropic",
			Model:        "claude-3-opus",
			SystemPrompt: "You are a test agent",
			Temperature:  0.5,
			MaxTokens:    1000,
		}

		assert.Equal(t, "test_agent", agent.Name)
		assert.Equal(t, "anthropic", agent.Provider)
		assert.Equal(t, 0.5, agent.Temperature)
		assert.Equal(t, 1000, agent.MaxTokens)
	})
}

func TestConsensusConfig(t *testing.T) {
	t.Run("valid consensus config", func(t *testing.T) {
		consensus := ConsensusConfig{
			Strategy:           "structured",
			Threshold:          0.9,
			MaxDiscussionRounds: 5,
			EnableLLMJudge:     false,
		}

		assert.Equal(t, "structured", consensus.Strategy)
		assert.Equal(t, 0.9, consensus.Threshold)
		assert.Equal(t, 5, consensus.MaxDiscussionRounds)
		assert.False(t, consensus.EnableLLMJudge)
	})
}

func TestExecutionConfig(t *testing.T) {
	t.Run("valid execution config", func(t *testing.T) {
		exec := ExecutionConfig{
			TimeoutPerAgent: 120,
			Parallel:        false,
			RetryOnFailure:  true,
			MaxRetries:      3,
			AgentPoolSize:   5,
		}

		assert.Equal(t, 120, exec.TimeoutPerAgent)
		assert.False(t, exec.Parallel)
		assert.True(t, exec.RetryOnFailure)
		assert.Equal(t, 3, exec.MaxRetries)
		assert.Equal(t, 5, exec.AgentPoolSize)
	})

	t.Run("get timeout as duration", func(t *testing.T) {
		exec := ExecutionConfig{
			TimeoutPerAgent: 30,
		}

		timeout := time.Duration(exec.TimeoutPerAgent) * time.Second
		assert.Equal(t, 30*time.Second, timeout)
	})
}

func TestProvidersConfig(t *testing.T) {
	t.Run("all providers configured", func(t *testing.T) {
		providers := ProvidersConfig{
			OpenAIAPIKey:    "sk-openai-123",
			AnthropicAPIKey: "sk-ant-456",
			GoogleAPIKey:    "google-789",
			OllamaBaseURL:   "http://localhost:11434",
		}

		assert.NotEmpty(t, providers.OpenAIAPIKey)
		assert.NotEmpty(t, providers.AnthropicAPIKey)
		assert.NotEmpty(t, providers.GoogleAPIKey)
		assert.NotEmpty(t, providers.OllamaBaseURL)
	})
}

func TestLoggingConfig(t *testing.T) {
	t.Run("valid logging config", func(t *testing.T) {
		logging := LoggingConfig{
			Level:    "debug",
			Format:   "text",
			Output:   "file",
			FilePath: "/var/log/magi.log",
		}

		assert.Equal(t, "debug", logging.Level)
		assert.Equal(t, "text", logging.Format)
		assert.Equal(t, "file", logging.Output)
		assert.Equal(t, "/var/log/magi.log", logging.FilePath)
	})
}

func TestCLIConfig(t *testing.T) {
	t.Run("default CLI config", func(t *testing.T) {
		cli := CLIConfig{
			DefaultOutputFormat: "text",
			Colorize:            true,
			ShowProgress:        true,
		}

		assert.Equal(t, "text", cli.DefaultOutputFormat)
		assert.True(t, cli.Colorize)
		assert.True(t, cli.ShowProgress)
	})
}

func TestWebConfig(t *testing.T) {
	t.Run("valid web config", func(t *testing.T) {
		web := WebConfig{
			Host:                    "0.0.0.0",
			Port:                    8080,
			EnableCORS:              true,
			EnableWebSocket:         true,
			MaxConcurrentEvaluations: 50,
		}

		assert.Equal(t, "0.0.0.0", web.Host)
		assert.Equal(t, 8080, web.Port)
		assert.True(t, web.EnableCORS)
		assert.True(t, web.EnableWebSocket)
		assert.Equal(t, 50, web.MaxConcurrentEvaluations)
	})
}

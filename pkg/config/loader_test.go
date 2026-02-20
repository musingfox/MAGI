package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	t.Run("load valid TOML config", func(t *testing.T) {
		// Create temporary config file
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"
environment = "development"

[[agents]]
name = "test_agent"
provider = "openai"
model = "gpt-4"
system_prompt = "You are helpful"
temperature = 0.7

[consensus]
strategy = "structured"
threshold = 0.85
max_discussion_rounds = 3
enable_llm_judge = true

[execution]
timeout_per_agent = 60
parallel = true
retry_on_failure = true
max_retries = 2
agent_pool_size = 10

[providers]
openai_api_key = "test-key"

[logging]
level = "info"
format = "json"
output = "stdout"
`

		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		cfg, err := LoadConfig(configPath)
		require.NoError(t, err)
		assert.NotNil(t, cfg)
		assert.Equal(t, "1.0", cfg.General.Version)
		assert.Equal(t, "development", cfg.General.Environment)
		assert.Len(t, cfg.Agents, 1)
		assert.Equal(t, "test_agent", cfg.Agents[0].Name)
		assert.Equal(t, "structured", cfg.Consensus.Strategy)
	})

	t.Run("load non-existent file", func(t *testing.T) {
		cfg, err := LoadConfig("/non/existent/path.toml")
		assert.Error(t, err)
		assert.Nil(t, cfg)
	})

	t.Run("load invalid TOML", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "invalid.toml")

		invalidContent := `
this is not valid TOML
[unclosed section
`
		err := os.WriteFile(configPath, []byte(invalidContent), 0644)
		require.NoError(t, err)

		cfg, err := LoadConfig(configPath)
		assert.Error(t, err)
		assert.Nil(t, cfg)
	})
}

func TestLoadConfigFromViper(t *testing.T) {
	t.Run("viper unmarshal preserves all fields", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"
environment = "production"

[[agents]]
name = "agent_one"
provider = "openai"
model = "gpt-4"
system_prompt = "Be helpful"
temperature = 0.5
max_tokens = 1024

[[agents]]
name = "agent_two"
provider = "anthropic"
model = "claude-3"
system_prompt = "Be creative"
temperature = 0.9

[consensus]
strategy = "hybrid"
threshold = 0.75
max_discussion_rounds = 5
enable_llm_judge = true

[execution]
timeout_per_agent = 120
parallel = true
retry_on_failure = true
max_retries = 3
agent_pool_size = 20

[providers]
openai_api_key = "sk-test-openai"
anthropic_api_key = "sk-test-anthropic"
google_api_key = "test-google"
ollama_base_url = "http://localhost:11434"

[storage]
enable_cache = true
cache_backend = "sqlite"
cache_ttl = 7200
sqlite_path = "./test.db"

[logging]
level = "debug"
format = "text"
output = "file"
file_path = "/tmp/magi.log"

[cli]
default_output_format = "json"
colorize = false
show_progress = true

[web]
host = "127.0.0.1"
port = 9090
enable_cors = true
enable_websocket = true
max_concurrent_evaluations = 50
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		v := viper.New()
		v.SetConfigFile(configPath)
		require.NoError(t, v.ReadInConfig())

		cfg, err := LoadConfigFromViper(v)
		require.NoError(t, err)

		// General
		assert.Equal(t, "1.0", cfg.General.Version)
		assert.Equal(t, "production", cfg.General.Environment)

		// Agents
		require.Len(t, cfg.Agents, 2)
		assert.Equal(t, "agent_one", cfg.Agents[0].Name)
		assert.Equal(t, "Be helpful", cfg.Agents[0].SystemPrompt)
		assert.Equal(t, 1024, cfg.Agents[0].MaxTokens)
		assert.Equal(t, "agent_two", cfg.Agents[1].Name)
		assert.InDelta(t, 0.9, cfg.Agents[1].Temperature, 0.001)

		// Consensus — fields with underscores
		assert.Equal(t, "hybrid", cfg.Consensus.Strategy)
		assert.InDelta(t, 0.75, cfg.Consensus.Threshold, 0.001)
		assert.Equal(t, 5, cfg.Consensus.MaxDiscussionRounds)
		assert.True(t, cfg.Consensus.EnableLLMJudge)

		// Execution — fields with underscores
		assert.Equal(t, 120, cfg.Execution.TimeoutPerAgent)
		assert.True(t, cfg.Execution.Parallel)
		assert.True(t, cfg.Execution.RetryOnFailure)
		assert.Equal(t, 3, cfg.Execution.MaxRetries)
		assert.Equal(t, 20, cfg.Execution.AgentPoolSize)

		// Providers — fields with underscores
		assert.Equal(t, "sk-test-openai", cfg.Providers.OpenAIAPIKey)
		assert.Equal(t, "sk-test-anthropic", cfg.Providers.AnthropicAPIKey)
		assert.Equal(t, "test-google", cfg.Providers.GoogleAPIKey)
		assert.Equal(t, "http://localhost:11434", cfg.Providers.OllamaBaseURL)

		// Storage
		assert.True(t, cfg.Storage.EnableCache)
		assert.Equal(t, "sqlite", cfg.Storage.CacheBackend)
		assert.Equal(t, 7200, cfg.Storage.CacheTTL)
		assert.Equal(t, "./test.db", cfg.Storage.SQLitePath)

		// Logging
		assert.Equal(t, "debug", cfg.Logging.Level)
		assert.Equal(t, "text", cfg.Logging.Format)
		assert.Equal(t, "file", cfg.Logging.Output)
		assert.Equal(t, "/tmp/magi.log", cfg.Logging.FilePath)

		// CLI
		assert.Equal(t, "json", cfg.CLI.DefaultOutputFormat)
		assert.False(t, cfg.CLI.Colorize)
		assert.True(t, cfg.CLI.ShowProgress)

		// Web
		assert.Equal(t, "127.0.0.1", cfg.Web.Host)
		assert.Equal(t, 9090, cfg.Web.Port)
		assert.True(t, cfg.Web.EnableCORS)
		assert.True(t, cfg.Web.EnableWebSocket)
		assert.Equal(t, 50, cfg.Web.MaxConcurrentEvaluations)
	})
}

func TestDefaultConfig(t *testing.T) {
	t.Run("get default config", func(t *testing.T) {
		cfg := DefaultConfig()
		assert.NotNil(t, cfg)
		assert.Equal(t, "1.0", cfg.General.Version)
		assert.Equal(t, "development", cfg.General.Environment)
		assert.NotEmpty(t, cfg.Agents)
		assert.Equal(t, "structured", cfg.Consensus.Strategy)
		assert.True(t, cfg.Execution.Parallel)
	})
}

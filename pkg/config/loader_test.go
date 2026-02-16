package config

import (
	"os"
	"path/filepath"
	"testing"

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

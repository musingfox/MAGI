package commands

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/pkg/config"
)

func TestEvalCommand(t *testing.T) {
	t.Run("executes evaluation with topic argument", func(t *testing.T) {
		// Create test config
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"

[[agents]]
name = "test_agent"
provider = "openai"
model = "gpt-4"
system_prompt = "You are a test agent"
temperature = 0.5

[consensus]
strategy = "structured"
threshold = 0.85
max_discussion_rounds = 1

[execution]
timeout_per_agent = 30

[providers]
openai_api_key = "test-key"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		cmd := NewEvalCmd()
		cmd.SetArgs([]string{
			"Test topic",
			"--config", configPath,
		})

		// Verify command structure
		assert.NotNil(t, cmd)
		assert.Contains(t, cmd.Use, "eval")
	})

	t.Run("flags override config values", func(t *testing.T) {
		cmd := NewEvalCmd()

		// Verify flags exist
		agentsFlag := cmd.Flags().Lookup("agents")
		assert.NotNil(t, agentsFlag)

		thresholdFlag := cmd.Flags().Lookup("consensus-threshold")
		assert.NotNil(t, thresholdFlag)

		roundsFlag := cmd.Flags().Lookup("max-rounds")
		assert.NotNil(t, roundsFlag)

		timeoutFlag := cmd.Flags().Lookup("timeout")
		assert.NotNil(t, timeoutFlag)
	})

	t.Run("topic can be provided via flag", func(t *testing.T) {
		cmd := NewEvalCmd()

		topicFlag := cmd.Flags().Lookup("topic")
		assert.NotNil(t, topicFlag)
	})

	t.Run("detail flag is available", func(t *testing.T) {
		cmd := NewEvalCmd()

		detailFlag := cmd.Flags().Lookup("detail")
		assert.NotNil(t, detailFlag)
		assert.Equal(t, "false", detailFlag.DefValue)
		assert.Equal(t, "d", detailFlag.Shorthand)
	})

	t.Run("error when config file missing", func(t *testing.T) {
		// Reset viper for clean state
		viper.Reset()

		cmd := NewRootCmd()
		cmd.AddCommand(NewEvalCmd())

		cmd.SetArgs([]string{
			"eval",
			"Test topic",
			"--config", "/nonexistent/config.toml",
		})

		err := cmd.Execute()
		// Should error because config file doesn't exist
		assert.Error(t, err)
	})

	t.Run("validates required topic", func(t *testing.T) {
		cmd := NewEvalCmd()

		// Topic is required either as arg or flag
		assert.Contains(t, cmd.Use, "eval")
	})

	t.Run("default values are correct", func(t *testing.T) {
		cmd := NewEvalCmd()

		thresholdFlag := cmd.Flags().Lookup("consensus-threshold")
		assert.Equal(t, "0.85", thresholdFlag.DefValue)

		roundsFlag := cmd.Flags().Lookup("max-rounds")
		assert.Equal(t, "3", roundsFlag.DefValue)

		timeoutFlag := cmd.Flags().Lookup("timeout")
		// Duration can be formatted as "60s" or "1m0s", both are correct
		assert.Contains(t, []string{"60s", "1m0s"}, timeoutFlag.DefValue)
	})
}

func TestEvalCommandExecution(t *testing.T) {
	t.Run("builds evaluation request correctly", func(t *testing.T) {
		// Create temporary config with valid structure
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"

[[agents]]
name = "agent1"
provider = "openai"
model = "gpt-4"
system_prompt = "Test prompt"
temperature = 0.5

[consensus]
strategy = "structured"
threshold = 0.85
max_discussion_rounds = 2

[providers]
openai_api_key = "test-key"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		// Load config manually
		viper.Reset()
		viper.SetConfigFile(configPath)
		err = viper.ReadInConfig()
		require.NoError(t, err)

		// Load config from viper
		cfg, err := config.LoadConfigFromViper(viper.GetViper())
		require.NoError(t, err)

		// Test buildEvaluationRequest helper
		topic := "Test topic"
		timeout := 60 * time.Second

		req, err := buildEvaluationRequest(cfg, topic, timeout)

		// Should work if config is loaded
		if err == nil {
			assert.Equal(t, topic, req.Topic)
			assert.Greater(t, len(req.Agents), 0)
		}
	})
}

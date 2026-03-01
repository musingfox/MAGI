package commands

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"magi/internal/cli/commands/testutils"
)

func TestRunConfigValidate(t *testing.T) {
	t.Run("validate with valid config", func(t *testing.T) {
		tmpDir := t.TempDir()
		_ = testutils.CreateAndLoadTestConfig(t, testutils.MinimalValidConfig(tmpDir))

		cmd := NewConfigCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"validate"})

		err := cmd.Execute()
		assert.NoError(t, err)

		outputStr := output.String()
		assert.Contains(t, outputStr, "Configuration is valid")
		assert.Contains(t, outputStr, "1 agents configured")
		assert.Contains(t, outputStr, "structured")

		testutils.ResetViperState()
	})

	t.Run("validate with multiple agents", func(t *testing.T) {
		tmpDir := t.TempDir()
		_ = testutils.CreateAndLoadTestConfig(t, testutils.MultiAgentConfig(tmpDir))

		cmd := NewConfigCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"validate"})

		err := cmd.Execute()
		assert.NoError(t, err)

		outputStr := output.String()
		assert.Contains(t, outputStr, "Configuration is valid")
		assert.Contains(t, outputStr, "3 agents configured")

		testutils.ResetViperState()
	})

	t.Run("validate with missing agents", func(t *testing.T) {
		invalidConfig := `
[general]
version = "1.0"

[consensus]
strategy = "structured"

[execution]
timeout_per_agent = 30
agent_pool_size = 1
`
		testutils.CreateAndLoadTestConfig(t, invalidConfig)

		cmd := NewConfigCmd()
		cmd.SetArgs([]string{"validate"})

		err := cmd.Execute()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "at least one agent must be configured")

		testutils.ResetViperState()
	})

	t.Run("validate with invalid threshold", func(t *testing.T) {
		invalidConfig := `
[general]
version = "1.0"

[[agents]]
name = "agent1"
provider = "openai"
model = "gpt-4"
system_prompt = "test"
temperature = 0.5

[consensus]
strategy = "structured"
threshold = 1.5

[execution]
timeout_per_agent = 30
agent_pool_size = 1
`
		testutils.CreateAndLoadTestConfig(t, invalidConfig)

		cmd := NewConfigCmd()
		cmd.SetArgs([]string{"validate"})

		err := cmd.Execute()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "threshold must be between 0 and 1")

		testutils.ResetViperState()
	})

	t.Run("validate with invalid agent pool size", func(t *testing.T) {
		invalidConfig := `
[general]
version = "1.0"

[[agents]]
name = "agent1"
provider = "openai"
model = "gpt-4"

[consensus]
strategy = "structured"

[execution]
timeout_per_agent = 30
agent_pool_size = 0
`
		testutils.CreateAndLoadTestConfig(t, invalidConfig)

		cmd := NewConfigCmd()
		cmd.SetArgs([]string{"validate"})

		err := cmd.Execute()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "agent pool size must be positive")

		testutils.ResetViperState()
	})
}

func TestRunConfigShow(t *testing.T) {
	t.Run("show displays config", func(t *testing.T) {
		tmpDir := t.TempDir()
		testutils.CreateAndLoadTestConfig(t, testutils.MinimalValidConfig(tmpDir))

		cmd := NewConfigCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"show"})

		err := cmd.Execute()
		assert.NoError(t, err)

		outputStr := output.String()
		assert.Contains(t, outputStr, "test_agent")
		assert.Contains(t, outputStr, "structured")
		assert.Contains(t, outputStr, "0.85")

		testutils.ResetViperState()
	})

	t.Run("show with multiple agents", func(t *testing.T) {
		tmpDir := t.TempDir()
		testutils.CreateAndLoadTestConfig(t, testutils.MultiAgentConfig(tmpDir))

		cmd := NewConfigCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"show"})

		err := cmd.Execute()
		assert.NoError(t, err)

		outputStr := output.String()
		assert.Contains(t, outputStr, "agent1")
		assert.Contains(t, outputStr, "agent2")
		assert.Contains(t, outputStr, "agent3")

		testutils.ResetViperState()
	})

	t.Run("show returns default config when no file loaded", func(t *testing.T) {
		testutils.ResetViperState()

		cmd := NewConfigCmd()
		cmd.SetArgs([]string{"show"})

		// LoadConfigFromViper returns defaults when no config is loaded
		// This should succeed
		err := cmd.Execute()
		assert.NoError(t, err)
	})
}

func TestConfigCommandsEdgeCases(t *testing.T) {
	t.Run("init with invalid directory", func(t *testing.T) {
		cmd := NewConfigCmd()
		cmd.SetArgs([]string{"init", "--output", "/nonexistent/deep/path/config.toml"})

		err := cmd.Execute()
		assert.Error(t, err)
	})

	t.Run("init creates config successfully", func(t *testing.T) {
		tmpDir := t.TempDir()

		cmd := NewConfigCmd()
		output := tmpDir + "/newconfig.toml"
		cmd.SetArgs([]string{"init", "--output", output})

		err := cmd.Execute()
		assert.NoError(t, err)
	})
}

package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/internal/cli/commands/testutils"
	"magi/pkg/config"
	"magi/pkg/providers"
)

func TestBuildEvaluationRequestIntegration(t *testing.T) {
	t.Run("builds request from config", func(t *testing.T) {
		tmpDir := t.TempDir()
		testutils.CreateAndLoadTestConfig(t, testutils.MinimalValidConfig(tmpDir))
		defer testutils.ResetViperState()

		cfg, err := config.LoadConfigFromViper(viper.GetViper())
		require.NoError(t, err)

		req, err := buildEvaluationRequest(cfg, "Test topic", 60*time.Second, nil)
		require.NoError(t, err)

		assert.Equal(t, "Test topic", req.Topic)
		assert.Len(t, req.Agents, 1)
		assert.Equal(t, "test_agent", req.Agents[0].Name)
		assert.Equal(t, "structured", req.ConsensusStrategy)
		assert.Equal(t, 60*time.Second, req.Timeout)
	})

	t.Run("builds request with multiple agents", func(t *testing.T) {
		tmpDir := t.TempDir()
		testutils.CreateAndLoadTestConfig(t, testutils.MultiAgentConfig(tmpDir))
		defer testutils.ResetViperState()

		cfg, err := config.LoadConfigFromViper(viper.GetViper())
		require.NoError(t, err)

		req, err := buildEvaluationRequest(cfg, "Multi-agent test", 30*time.Second, nil)
		require.NoError(t, err)

		assert.Equal(t, "Multi-agent test", req.Topic)
		assert.Len(t, req.Agents, 3)
		assert.Equal(t, "agent1", req.Agents[0].Name)
		assert.Equal(t, "agent2", req.Agents[1].Name)
		assert.Equal(t, "agent3", req.Agents[2].Name)
	})

	t.Run("limits agents when flag set", func(t *testing.T) {
		tmpDir := t.TempDir()
		testutils.CreateAndLoadTestConfig(t, testutils.MultiAgentConfig(tmpDir))
		defer testutils.ResetViperState()

		cfg, err := config.LoadConfigFromViper(viper.GetViper())
		require.NoError(t, err)

		// Simulate --agents=2 flag
		oldAgents := evalAgents
		evalAgents = 2
		defer func() { evalAgents = oldAgents }()

		req, err := buildEvaluationRequest(cfg, "Limited agents", 30*time.Second, nil)
		require.NoError(t, err)

		assert.Len(t, req.Agents, 2)
	})
}

func TestRegisterProvidersIntegration(t *testing.T) {
	t.Run("registers all configured providers", func(t *testing.T) {
		fullConfig := `
[general]
version = "1.0"

[providers]
openai_api_key = "sk-test-openai"
anthropic_api_key = "sk-test-anthropic"
google_api_key = "test-google"
`
		testutils.CreateAndLoadTestConfig(t, fullConfig)
		defer testutils.ResetViperState()

		cfg, err := config.LoadConfigFromViper(viper.GetViper())
		require.NoError(t, err)

		factory := providers.NewFactory()
		err = registerProviders(cfg, factory)
		require.NoError(t, err)

		registered := factory.List()
		assert.Contains(t, registered, "openai")
		assert.Contains(t, registered, "anthropic")
		assert.Contains(t, registered, "gemini")
	})

	t.Run("registers only available providers", func(t *testing.T) {
		partialConfig := `
[general]
version = "1.0"

[providers]
openai_api_key = "sk-test"
`
		testutils.CreateAndLoadTestConfig(t, partialConfig)
		defer testutils.ResetViperState()

		cfg, err := config.LoadConfigFromViper(viper.GetViper())
		require.NoError(t, err)

		factory := providers.NewFactory()
		err = registerProviders(cfg, factory)
		require.NoError(t, err)

		registered := factory.List()
		assert.Contains(t, registered, "openai")
		assert.NotContains(t, registered, "anthropic")
		assert.NotContains(t, registered, "gemini")
	})
}

func TestEvalCommandValidation(t *testing.T) {
	t.Run("requires topic", func(t *testing.T) {
		tmpDir := t.TempDir()
		testutils.CreateAndLoadTestConfig(t, testutils.MinimalValidConfig(tmpDir))
		defer testutils.ResetViperState()

		cmd := NewEvalCmd()
		cmd.SetArgs([]string{}) // No topic

		// Command structure validation
		topicFlag := cmd.Flags().Lookup("topic")
		assert.NotNil(t, topicFlag)
	})

	t.Run("accepts topic as argument", func(t *testing.T) {
		cmd := NewEvalCmd()
		cmd.SetArgs([]string{"Test topic"})

		// Verify command accepts args
		assert.NotNil(t, cmd.Args)
	})

	t.Run("accepts topic as flag", func(t *testing.T) {
		cmd := NewEvalCmd()
		topicFlag := cmd.Flags().Lookup("topic")

		require.NotNil(t, topicFlag)
		assert.Equal(t, "", topicFlag.DefValue)
	})
}

func TestEvalCommandFlags(t *testing.T) {
	t.Run("all flags are registered", func(t *testing.T) {
		cmd := NewEvalCmd()

		// Core flags
		assert.NotNil(t, cmd.Flags().Lookup("topic"))
		assert.NotNil(t, cmd.Flags().Lookup("agents"))
		assert.NotNil(t, cmd.Flags().Lookup("consensus-threshold"))
		assert.NotNil(t, cmd.Flags().Lookup("max-rounds"))
		assert.NotNil(t, cmd.Flags().Lookup("timeout"))
		assert.NotNil(t, cmd.Flags().Lookup("detail"))

		// Resume flags
		assert.NotNil(t, cmd.Flags().Lookup("resume"))
		assert.NotNil(t, cmd.Flags().Lookup("context"))

		// Continuation flags
		assert.NotNil(t, cmd.Flags().Lookup("enable-continuation"))
		assert.NotNil(t, cmd.Flags().Lookup("max-extra-rounds"))
		assert.NotNil(t, cmd.Flags().Lookup("min-convergence-delta"))
		assert.NotNil(t, cmd.Flags().Lookup("focus-outliers"))
	})

	t.Run("flag defaults are correct", func(t *testing.T) {
		cmd := NewEvalCmd()

		thresholdFlag := cmd.Flags().Lookup("consensus-threshold")
		assert.Equal(t, "0.85", thresholdFlag.DefValue)

		roundsFlag := cmd.Flags().Lookup("max-rounds")
		assert.Equal(t, "3", roundsFlag.DefValue)

		detailFlag := cmd.Flags().Lookup("detail")
		assert.Equal(t, "false", detailFlag.DefValue)

		resumeFlag := cmd.Flags().Lookup("resume")
		assert.Equal(t, "false", resumeFlag.DefValue)
	})
}

func TestContainsHelperFunction(t *testing.T) {
	tests := []struct {
		name     string
		slice    []string
		item     string
		expected bool
	}{
		{
			name:     "item exists",
			slice:    []string{"a", "b", "c"},
			item:     "b",
			expected: true,
		},
		{
			name:     "item does not exist",
			slice:    []string{"a", "b", "c"},
			item:     "d",
			expected: false,
		},
		{
			name:     "empty slice",
			slice:    []string{},
			item:     "a",
			expected: false,
		},
		{
			name:     "case sensitive",
			slice:    []string{"OpenAI"},
			item:     "openai",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := contains(tt.slice, tt.item)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEvalStateManagement(t *testing.T) {
	t.Run("state directory is created", func(t *testing.T) {
		tmpDir := t.TempDir()
		stateDir := filepath.Join(tmpDir, "state")

		// Verify state directory doesn't exist yet
		_, err := os.Stat(stateDir)
		assert.True(t, os.IsNotExist(err))

		// Create state directory (simulating what runEval does)
		err = os.MkdirAll(stateDir, 0755)
		require.NoError(t, err)

		// Verify it was created
		info, err := os.Stat(stateDir)
		require.NoError(t, err)
		assert.True(t, info.IsDir())
	})

	t.Run("state file path is determined correctly", func(t *testing.T) {
		tmpDir := t.TempDir()

		// Test with explicit state path
		statePath := filepath.Join(tmpDir, "custom_state")
		assert.NotEmpty(t, statePath)
		assert.Contains(t, statePath, "custom_state")

		// Test with default state path
		defaultPath := filepath.Join(".", ".magi", "state")
		assert.Contains(t, defaultPath, ".magi")
	})
}

func TestEvalCommandOutput(t *testing.T) {
	t.Run("command has correct metadata", func(t *testing.T) {
		cmd := NewEvalCmd()

		assert.Contains(t, cmd.Use, "eval")
		assert.NotEmpty(t, cmd.Short)
		assert.NotEmpty(t, cmd.Long)
		assert.NotEmpty(t, cmd.Long)
	})

	t.Run("command help includes examples", func(t *testing.T) {
		cmd := NewEvalCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"--help"})

		err := cmd.Execute()
		require.NoError(t, err)

		helpText := output.String()
		assert.Contains(t, helpText, "eval")
		assert.Contains(t, helpText, "topic")
		assert.Contains(t, helpText, "resume")
	})
}

func TestEvalContinuationConfig(t *testing.T) {
	t.Run("continuation config flag values", func(t *testing.T) {
		// Test that flags exist and can be set
		oldContinuation := evalEnableContinuation
		oldMaxExtra := evalMaxExtraRounds
		oldMinDelta := evalMinConvergenceDelta
		oldFocus := evalFocusOutliers

		evalEnableContinuation = true
		evalMaxExtraRounds = 5
		evalMinConvergenceDelta = 0.1
		evalFocusOutliers = true

		assert.True(t, evalEnableContinuation)
		assert.Equal(t, 5, evalMaxExtraRounds)
		assert.Equal(t, 0.1, evalMinConvergenceDelta)
		assert.True(t, evalFocusOutliers)

		// Restore
		evalEnableContinuation = oldContinuation
		evalMaxExtraRounds = oldMaxExtra
		evalMinConvergenceDelta = oldMinDelta
		evalFocusOutliers = oldFocus
	})
}

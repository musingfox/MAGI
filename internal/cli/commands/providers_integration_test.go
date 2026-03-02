package commands

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/internal/cli/commands/testutils"
	"magi/pkg/config"
	"magi/pkg/providers"
	"github.com/spf13/viper"
)

func TestGetDefaultModelCoverage(t *testing.T) {
	tests := []struct {
		provider string
		expected string
	}{
		{"openai", "gpt-3.5-turbo"},
		{"anthropic", "claude-3-haiku-20240307"},
		{"gemini", "gemini-2.0-flash"},
		{"unknown", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run("provider_"+tt.provider, func(t *testing.T) {
			model := getDefaultModel(tt.provider)
			assert.Equal(t, tt.expected, model)
		})
	}
}

func TestRunProvidersListIntegration(t *testing.T) {
	t.Run("list with all providers configured", func(t *testing.T) {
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

		cmd := NewProvidersCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"list"})

		err := cmd.Execute()
		require.NoError(t, err)

		outputStr := output.String()
		assert.Contains(t, outputStr, "OpenAI - Configured")
		assert.Contains(t, outputStr, "Anthropic - Configured")
		assert.Contains(t, outputStr, "Gemini - Configured")
	})

	t.Run("list with partial providers configured", func(t *testing.T) {
		partialConfig := `
[general]
version = "1.0"

[providers]
openai_api_key = "sk-test-openai"
`
		testutils.CreateAndLoadTestConfig(t, partialConfig)
		defer testutils.ResetViperState()

		cmd := NewProvidersCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"list"})

		err := cmd.Execute()
		require.NoError(t, err)

		outputStr := output.String()
		assert.Contains(t, outputStr, "OpenAI - Configured")
		assert.Contains(t, outputStr, "Anthropic - Not configured")
		assert.Contains(t, outputStr, "Gemini - Not configured")
	})

	t.Run("list with no providers configured", func(t *testing.T) {
		noProviderConfig := `
[general]
version = "1.0"

[providers]
`
		testutils.CreateAndLoadTestConfig(t, noProviderConfig)
		defer testutils.ResetViperState()

		cmd := NewProvidersCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"list"})

		err := cmd.Execute()
		require.NoError(t, err)

		outputStr := output.String()
		assert.Contains(t, outputStr, "OpenAI - Not configured")
		assert.Contains(t, outputStr, "OPENAI_API_KEY")
	})
}

func TestProvidersTestCommand(t *testing.T) {
	t.Run("test requires provider argument", func(t *testing.T) {
		cmd := NewProvidersCmd()
		cmd.SetArgs([]string{"test"})

		err := cmd.Execute()
		assert.Error(t, err)
	})

	t.Run("test with missing API key", func(t *testing.T) {
		configWithoutKey := `
[general]
version = "1.0"

[providers]
`
		testutils.CreateAndLoadTestConfig(t, configWithoutKey)
		defer testutils.ResetViperState()

		cmd := NewProvidersCmd()
		cmd.SetArgs([]string{"test", "openai"})

		err := cmd.Execute()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "API key not configured")
	})

	t.Run("test with unknown provider", func(t *testing.T) {
		tmpDir := t.TempDir()
		testutils.CreateAndLoadTestConfig(t, testutils.MinimalValidConfig(tmpDir))
		defer testutils.ResetViperState()

		cmd := NewProvidersCmd()
		cmd.SetArgs([]string{"test", "unknown_provider"})

		err := cmd.Execute()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unknown provider")
	})
}

func TestRegisterProvidersFunction(t *testing.T) {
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

	t.Run("handles empty provider config", func(t *testing.T) {
		emptyConfig := `
[general]
version = "1.0"

[providers]
`
		testutils.CreateAndLoadTestConfig(t, emptyConfig)
		defer testutils.ResetViperState()

		cfg, err := config.LoadConfigFromViper(viper.GetViper())
		require.NoError(t, err)

		factory := providers.NewFactory()
		err = registerProviders(cfg, factory)
		require.NoError(t, err)

		registered := factory.List()
		// Ollama is always registered (defaults to localhost)
		assert.Contains(t, registered, "ollama")
		assert.NotContains(t, registered, "openai")
		assert.NotContains(t, registered, "anthropic")
	})
}

func TestRunProvidersListEdgeCases(t *testing.T) {
	t.Run("list without config shows all available", func(t *testing.T) {
		viper.Reset()

		cmd := NewProvidersCmd()
		output := &bytes.Buffer{}
		cmd.SetOut(output)
		cmd.SetArgs([]string{"list"})

		err := cmd.Execute()
		require.NoError(t, err)

		outputStr := output.String()
		assert.Contains(t, outputStr, "Available Providers")
		assert.Contains(t, outputStr, "OpenAI")
		assert.Contains(t, outputStr, "Anthropic")
		assert.Contains(t, outputStr, "Gemini")
	})
}

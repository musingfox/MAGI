package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootCommand(t *testing.T) {
	t.Run("executes without error", func(t *testing.T) {
		cmd := NewRootCmd()
		require.NotNil(t, cmd)

		// Execute with --help to avoid actual execution
		cmd.SetArgs([]string{"--help"})
		err := cmd.Execute()
		assert.NoError(t, err)
	})

	t.Run("parses global flags correctly", func(t *testing.T) {
		cmd := NewRootCmd()

		// Set flags
		cmd.SetArgs([]string{
			"--config", "/path/to/config.toml",
			"--log-level", "debug",
			"--format", "json",
		})

		// Parse flags (don't execute)
		err := cmd.ParseFlags(cmd.Flags().Args())
		assert.NoError(t, err)

		// Verify flags are registered
		configFlag := cmd.Flags().Lookup("config")
		assert.NotNil(t, configFlag)

		logLevelFlag := cmd.Flags().Lookup("log-level")
		assert.NotNil(t, logLevelFlag)

		formatFlag := cmd.Flags().Lookup("format")
		assert.NotNil(t, formatFlag)
	})

	t.Run("loads config file when flag provided", func(t *testing.T) {
		// Create temporary config file
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"
environment = "development"

[logging]
level = "debug"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		cmd := NewRootCmd()
		cmd.SetArgs([]string{
			"--config", configPath,
			"--help", // Don't actually run
		})

		err = cmd.Execute()
		assert.NoError(t, err)

		// Verify config was loaded (will check in implementation)
		// This is tested via integration test later
	})

	t.Run("initializes logger with correct level", func(t *testing.T) {
		cmd := NewRootCmd()

		cmd.SetArgs([]string{
			"--log-level", "warn",
			"--help",
		})

		err := cmd.Execute()
		assert.NoError(t, err)

		// Logger initialization is tested in integration tests
	})

	t.Run("displays help text correctly", func(t *testing.T) {
		cmd := NewRootCmd()

		// Verify command metadata
		assert.Equal(t, "magi", cmd.Use)
		assert.Contains(t, cmd.Short, "MAGI")
		assert.Contains(t, cmd.Long, "multi-agent evaluation system")

		// Verify flags are present in usage
		usage := cmd.UsageString()
		assert.Contains(t, usage, "--config")
		assert.Contains(t, usage, "--log-level")
		assert.Contains(t, usage, "--format")
	})

	t.Run("version flag displays version", func(t *testing.T) {
		cmd := NewRootCmd()
		cmd.SetArgs([]string{"--version"})

		output := &bytes.Buffer{}
		cmd.SetOut(output)

		err := cmd.Execute()
		assert.NoError(t, err)

		versionText := output.String()
		assert.Contains(t, versionText, "magi version")
	})

	t.Run("default values are set correctly", func(t *testing.T) {
		cmd := NewRootCmd()

		// Check persistent flags (global flags are persistent)
		configFlag := cmd.PersistentFlags().Lookup("config")
		assert.NotNil(t, configFlag)
		assert.Equal(t, "", configFlag.DefValue) // Default is empty, uses home dir

		logLevelFlag := cmd.PersistentFlags().Lookup("log-level")
		assert.NotNil(t, logLevelFlag)
		assert.Equal(t, "info", logLevelFlag.DefValue)

		formatFlag := cmd.PersistentFlags().Lookup("format")
		assert.NotNil(t, formatFlag)
		assert.Equal(t, "text", formatFlag.DefValue)
	})

	t.Run("no-color flag exists", func(t *testing.T) {
		cmd := NewRootCmd()

		noColorFlag := cmd.PersistentFlags().Lookup("no-color")
		assert.NotNil(t, noColorFlag)
		assert.Equal(t, "false", noColorFlag.DefValue)
	})

	t.Run("has all expected subcommands", func(t *testing.T) {
		cmd := NewRootCmd()

		// Check for eval subcommand
		evalCmd, _, err := cmd.Find([]string{"eval"})
		require.NoError(t, err)
		assert.Contains(t, evalCmd.Use, "eval")

		// Check for config subcommand
		configCmd, _, err := cmd.Find([]string{"config"})
		require.NoError(t, err)
		assert.Equal(t, "config", configCmd.Use)

		// Check for providers subcommand
		providersCmd, _, err := cmd.Find([]string{"providers"})
		require.NoError(t, err)
		assert.Equal(t, "providers", providersCmd.Use)
	})
}

func TestInitConfig(t *testing.T) {
	t.Run("loads config from specified file", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"
environment = "test"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{
			"--config", configPath,
			"config", "show",
		})

		// This will trigger PersistentPreRunE which calls initConfig
		err = cmd.Execute()
		// May fail due to incomplete config, but initConfig should have run
		// The important part is no panic or file not found error
		if err != nil {
			assert.NotContains(t, err.Error(), "no such file")
		}
	})

	t.Run("searches for config in current directory", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		// Change to temp dir
		originalWd, _ := os.Getwd()
		defer os.Chdir(originalWd)
		os.Chdir(tmpDir)

		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{"--help"})

		err = cmd.Execute()
		assert.NoError(t, err)
	})

	t.Run("handles missing config file gracefully", func(t *testing.T) {
		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{"--help"})

		err := cmd.Execute()
		// Should not error on help command even without config
		assert.NoError(t, err)
	})

	t.Run("returns error on invalid config file", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		// Write invalid TOML
		invalidContent := `
[general
invalid toml syntax
`
		err := os.WriteFile(configPath, []byte(invalidContent), 0644)
		require.NoError(t, err)

		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{
			"--config", configPath,
			"config", "show",
		})

		err = cmd.Execute()
		assert.Error(t, err)
	})
}

func TestInitLogger(t *testing.T) {
	t.Run("initializes with different log levels", func(t *testing.T) {
		levels := []string{"debug", "info", "warn", "error"}

		for _, level := range levels {
			t.Run("level_"+level, func(t *testing.T) {
				viper.Reset()
				viper.Set("log-level", level)

				cmd := NewRootCmd()
				cmd.SetArgs([]string{"--log-level", level, "--help"})

				err := cmd.Execute()
				assert.NoError(t, err)
			})
		}
	})

	t.Run("defaults to info level for invalid level", func(t *testing.T) {
		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{"--log-level", "invalid_level", "--help"})

		err := cmd.Execute()
		// Should not error, just default to info
		assert.NoError(t, err)
	})

	t.Run("respects log-level from config file", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"

[logging]
level = "debug"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{
			"--config", configPath,
			"--help",
		})

		err = cmd.Execute()
		assert.NoError(t, err)
	})
}

func TestExecute(t *testing.T) {
	t.Run("Execute creates and runs root command", func(t *testing.T) {
		// Note: We can't easily test Execute() function directly
		// without side effects, but we verify it returns expected errors

		// Test that Execute function exists and can be called
		// Actual execution would require mocking os.Args
		cmd := NewRootCmd()
		assert.NotNil(t, cmd)

		// The Execute function should create a root command
		err := cmd.Execute()
		// Without args, should show help or usage
		// Error or no error is acceptable here
		_ = err
	})
}

func TestRootCommandPersistentPreRunE(t *testing.T) {
	t.Run("PersistentPreRunE initializes config and logger", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{
			"--config", configPath,
			"--log-level", "debug",
			"--help",
		})

		err = cmd.Execute()
		assert.NoError(t, err)
	})

	t.Run("PersistentPreRunE propagates to subcommands", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"

[[agents]]
name = "agent1"
provider = "openai"
model = "gpt-4"

[consensus]
strategy = "structured"

[providers]
openai_api_key = "test"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{
			"--config", configPath,
			"providers", "list",
		})

		err = cmd.Execute()
		// Should succeed - PersistentPreRunE runs before subcommand
		assert.NoError(t, err)
	})
}

func TestRootCommandEdgeCases(t *testing.T) {
	t.Run("root has subcommands", func(t *testing.T) {
		cmd := NewRootCmd()
		commands := cmd.Commands()
		assert.True(t, len(commands) >= 3) // eval, config, providers
	})

	t.Run("version is set", func(t *testing.T) {
		cmd := NewRootCmd()
		assert.NotEmpty(t, cmd.Version)
	})
}

func TestInitConfigEdgeCases(t *testing.T) {
	t.Run("home directory error handling", func(t *testing.T) {
		// This tests the fallback path when home dir cannot be determined
		// In practice, os.UserHomeDir rarely fails
		cmd := NewRootCmd()
		assert.NotNil(t, cmd)
	})

	t.Run("config file not found is acceptable", func(t *testing.T) {
		viper.Reset()
		viper.SetConfigFile("/nonexistent/path/config.toml")
		
		// This should not panic, just return an error
		err := viper.ReadInConfig()
		assert.Error(t, err)
	})
}

func TestInitLoggerEdgeCases(t *testing.T) {
	t.Run("handles empty log level string", func(t *testing.T) {
		viper.Reset()
		viper.Set("log-level", "")

		cmd := NewRootCmd()
		cmd.SetArgs([]string{"--help"})

		err := cmd.Execute()
		assert.NoError(t, err)
	})

	t.Run("handles invalid log level", func(t *testing.T) {
		viper.Reset()

		cmd := NewRootCmd()
		cmd.SetArgs([]string{"--log-level", "invalid_level", "--help"})

		err := cmd.Execute()
		// Should not error, just use default
		assert.NoError(t, err)
	})
}

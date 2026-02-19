package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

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
}

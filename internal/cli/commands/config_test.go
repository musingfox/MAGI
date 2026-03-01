package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigCommands(t *testing.T) {
	t.Run("config init creates default config", func(t *testing.T) {
		cmd := NewConfigCmd()
		assert.NotNil(t, cmd)
		assert.Equal(t, "config", cmd.Use)

		// Check subcommands
		initCmd, _, err := cmd.Find([]string{"init"})
		require.NoError(t, err)
		assert.Equal(t, "init", initCmd.Use)
	})

	t.Run("config validate checks config file", func(t *testing.T) {
		cmd := NewConfigCmd()

		validateCmd, _, err := cmd.Find([]string{"validate"})
		require.NoError(t, err)
		assert.Equal(t, "validate", validateCmd.Use)
	})

	t.Run("config show displays config", func(t *testing.T) {
		cmd := NewConfigCmd()

		showCmd, _, err := cmd.Find([]string{"show"})
		require.NoError(t, err)
		assert.Equal(t, "show", showCmd.Use)
	})
}

func TestConfigInit(t *testing.T) {
	t.Run("init generates config file", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		cmd := NewConfigCmd()
		cmd.SetArgs([]string{"init", "--output", configPath})

		err := cmd.Execute()
		assert.NoError(t, err)

		// Verify file was created
		_, err = os.Stat(configPath)
		assert.NoError(t, err)

		// Verify file has content
		content, err := os.ReadFile(configPath)
		require.NoError(t, err)
		assert.Contains(t, string(content), "[general]")
		assert.Contains(t, string(content), "[[agents]]")
	})
}

func TestConfigValidate(t *testing.T) {
	// Note: Full end-to-end validation tested in integration tests
	// Unit test just verifies command structure
	t.Run("validate command exists", func(t *testing.T) {
		cmd := NewConfigCmd()
		validateCmd, _, err := cmd.Find([]string{"validate"})
		require.NoError(t, err)
		assert.Equal(t, "validate", validateCmd.Use)
	})
}

func TestConfigInitEdgeCases(t *testing.T) {
	t.Run("init fails when directory does not exist", func(t *testing.T) {
		cmd := NewConfigCmd()
		cmd.SetArgs([]string{"init", "--output", "/nonexistent/dir/config.toml"})

		err := cmd.Execute()
		assert.Error(t, err)
	})
}

func TestConfigInitOutputFlag(t *testing.T) {
	t.Run("respects output flag shorthand", func(t *testing.T) {
		tmpDir := t.TempDir()
		outputPath := filepath.Join(tmpDir, "custom.toml")

		cmd := NewConfigCmd()
		cmd.SetArgs([]string{"init", "-o", outputPath})

		err := cmd.Execute()
		assert.NoError(t, err)

		// Verify file was created at custom path
		_, err = os.Stat(outputPath)
		assert.NoError(t, err)
	})
}

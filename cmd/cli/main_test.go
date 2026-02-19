package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCLIBuild(t *testing.T) {
	t.Run("CLI builds successfully", func(t *testing.T) {
		// Build the CLI binary
		cmd := exec.Command("go", "build", "-o", "magi-test", ".")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("Build output: %s", output)
		}
		require.NoError(t, err)

		// Clean up
		defer os.Remove("magi-test")

		// Verify binary exists
		_, err = os.Stat("magi-test")
		assert.NoError(t, err)
	})
}

func TestCLIHelp(t *testing.T) {
	t.Run("help command works", func(t *testing.T) {
		cmd := exec.Command("go", "run", "main.go", "--help")
		output, err := cmd.CombinedOutput()
		require.NoError(t, err)

		outputStr := string(output)
		assert.Contains(t, outputStr, "MAGI")
		assert.Contains(t, outputStr, "eval")
		assert.Contains(t, outputStr, "config")
		assert.Contains(t, outputStr, "providers")
	})

	t.Run("version flag works", func(t *testing.T) {
		cmd := exec.Command("go", "run", "main.go", "--version")
		output, err := cmd.CombinedOutput()
		require.NoError(t, err)

		assert.Contains(t, string(output), "magi version")
	})
}

func TestConfigInit(t *testing.T) {
	t.Run("config init creates file", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "test-config.toml")

		cmd := exec.Command("go", "run", "main.go", "config", "init", "--output", configPath)
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("Output: %s", output)
		}
		require.NoError(t, err)

		// Verify file exists
		_, err = os.Stat(configPath)
		assert.NoError(t, err)

		// Verify content
		content, err := os.ReadFile(configPath)
		require.NoError(t, err)
		assert.Contains(t, string(content), "[general]")
	})
}

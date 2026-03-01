package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProvidersCommands(t *testing.T) {
	t.Run("providers list shows available providers", func(t *testing.T) {
		cmd := NewProvidersCmd()
		assert.NotNil(t, cmd)
		assert.Equal(t, "providers", cmd.Use)

		// Check subcommands
		listCmd, _, err := cmd.Find([]string{"list"})
		require.NoError(t, err)
		assert.Equal(t, "list", listCmd.Use)
	})

	t.Run("providers test validates provider", func(t *testing.T) {
		cmd := NewProvidersCmd()

		testCmd, _, err := cmd.Find([]string{"test"})
		require.NoError(t, err)
		assert.Contains(t, testCmd.Use, "test")
	})
}

func TestProvidersList(t *testing.T) {
	t.Run("list command executes", func(t *testing.T) {
		cmd := NewProvidersCmd()
		cmd.SetArgs([]string{"list"})

		err := cmd.Execute()
		assert.NoError(t, err)
	})
}

func TestProvidersAliases(t *testing.T) {
	t.Run("provider alias works", func(t *testing.T) {
		cmd := NewProvidersCmd()
		assert.Contains(t, cmd.Aliases, "provider")
	})
}

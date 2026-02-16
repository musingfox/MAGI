package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateConfig(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		cfg := DefaultConfig()
		err := ValidateConfig(cfg)
		assert.NoError(t, err)
	})

	t.Run("no agents", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Agents = []AgentConfig{}
		err := ValidateConfig(cfg)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "at least one agent")
	})

	t.Run("invalid consensus threshold", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Consensus.Threshold = 1.5
		err := ValidateConfig(cfg)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "threshold")
	})

	t.Run("invalid temperature", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Agents[0].Temperature = -0.5
		err := ValidateConfig(cfg)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "temperature")
	})
}

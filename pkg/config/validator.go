package config

import (
	"fmt"
)

// ValidateConfig validates the configuration
func ValidateConfig(cfg *Config) error {
	// Validate agents
	if len(cfg.Agents) == 0 {
		return fmt.Errorf("at least one agent must be configured")
	}

	for i, agent := range cfg.Agents {
		if err := validateAgent(agent, i); err != nil {
			return err
		}
	}

	// Validate consensus
	if cfg.Consensus.Threshold < 0 || cfg.Consensus.Threshold > 1 {
		return fmt.Errorf("consensus threshold must be between 0 and 1, got: %f", cfg.Consensus.Threshold)
	}

	if cfg.Consensus.MaxDiscussionRounds < 0 {
		return fmt.Errorf("max discussion rounds must be non-negative, got: %d", cfg.Consensus.MaxDiscussionRounds)
	}

	// Validate execution
	if cfg.Execution.TimeoutPerAgent <= 0 {
		return fmt.Errorf("timeout per agent must be positive, got: %d", cfg.Execution.TimeoutPerAgent)
	}

	if cfg.Execution.AgentPoolSize <= 0 {
		return fmt.Errorf("agent pool size must be positive, got: %d", cfg.Execution.AgentPoolSize)
	}

	return nil
}

func validateAgent(agent AgentConfig, index int) error {
	if agent.Name == "" {
		return fmt.Errorf("agent[%d]: name is required", index)
	}

	if agent.Provider == "" {
		return fmt.Errorf("agent[%d]: provider is required", index)
	}

	if agent.Model == "" {
		return fmt.Errorf("agent[%d]: model is required", index)
	}

	if agent.Temperature < 0 || agent.Temperature > 2 {
		return fmt.Errorf("agent[%d]: temperature must be between 0 and 2, got: %f", index, agent.Temperature)
	}

	return nil
}

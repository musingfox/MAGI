package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/spf13/viper"
)

// LoadConfig loads configuration from a TOML file
func LoadConfig(path string) (*Config, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found: %s", path)
	}

	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse TOML
	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse TOML config: %w", err)
	}

	return &cfg, nil
}

// LoadConfigFromViper loads configuration from a viper instance
func LoadConfigFromViper(v *viper.Viper) (*Config, error) {
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return &cfg, nil
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		General: GeneralConfig{
			Version:     "1.0",
			Environment: "development",
		},
		Agents: []AgentConfig{
			{
				Name:         "default_agent",
				Provider:     "openai",
				Model:        "gpt-4-turbo",
				SystemPrompt: "You are a helpful AI assistant.",
				Temperature:  0.7,
			},
		},
		Consensus: ConsensusConfig{
			Strategy:            "structured",
			Threshold:           0.85,
			MaxDiscussionRounds: 3,
			EnableLLMJudge:      true,
		},
		Execution: ExecutionConfig{
			TimeoutPerAgent: 60,
			Parallel:        true,
			RetryOnFailure:  true,
			MaxRetries:      2,
			AgentPoolSize:   10,
		},
		Providers: ProvidersConfig{
			OllamaBaseURL: "http://localhost:11434",
		},
		Storage: StorageConfig{
			EnableCache:  true,
			CacheBackend: "memory",
			CacheTTL:     3600,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
		CLI: CLIConfig{
			DefaultOutputFormat: "text",
			Colorize:            true,
			ShowProgress:        true,
		},
		Web: WebConfig{
			Host:                     "0.0.0.0",
			Port:                     8080,
			EnableCORS:               true,
			EnableWebSocket:          true,
			MaxConcurrentEvaluations: 100,
		},
	}
}

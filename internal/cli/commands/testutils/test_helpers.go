package testutils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

// CreateTestConfig creates a temporary config file with the given content
func CreateTestConfig(t *testing.T, content string) string {
	t.Helper()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	err := os.WriteFile(configPath, []byte(content), 0644)
	require.NoError(t, err)

	return configPath
}

// LoadTestConfig loads a test config file into viper
func LoadTestConfig(t *testing.T, configPath string) {
	t.Helper()

	viper.Reset()
	viper.SetConfigFile(configPath)
	err := viper.ReadInConfig()
	require.NoError(t, err)
}

// CreateAndLoadTestConfig creates and loads a test config in one step
func CreateAndLoadTestConfig(t *testing.T, content string) string {
	t.Helper()

	configPath := CreateTestConfig(t, content)
	LoadTestConfig(t, configPath)
	return configPath
}

// MinimalValidConfig returns a minimal valid MAGI config
func MinimalValidConfig(statePath string) string {
	return `
[general]
version = "1.0"
environment = "test"

[[agents]]
name = "test_agent"
provider = "mock"
model = "mock-model-1"
system_prompt = "You are a test agent"
temperature = 0.5

[consensus]
strategy = "structured"
threshold = 0.85
max_discussion_rounds = 3
min_confidence = 0.7

[execution]
timeout_per_agent = 30
agent_pool_size = 2

[storage]
state_path = "` + statePath + `"

[providers]
openai_api_key = "test-key"
`
}

// MultiAgentConfig returns a config with multiple agents
func MultiAgentConfig(statePath string) string {
	return `
[general]
version = "1.0"
environment = "test"

[[agents]]
name = "agent1"
provider = "mock"
model = "mock-model-1"
system_prompt = "Agent 1"
temperature = 0.5

[[agents]]
name = "agent2"
provider = "mock"
model = "mock-model-2"
system_prompt = "Agent 2"
temperature = 0.7

[[agents]]
name = "agent3"
provider = "mock"
model = "mock-model-1"
system_prompt = "Agent 3"
temperature = 0.3

[consensus]
strategy = "structured"
threshold = 0.85
max_discussion_rounds = 3
min_confidence = 0.7

[execution]
timeout_per_agent = 60
agent_pool_size = 3

[storage]
state_path = "` + statePath + `"

[providers]
openai_api_key = "test-key"
`
}

// ResetViperState resets viper to a clean state
func ResetViperState() {
	viper.Reset()
}

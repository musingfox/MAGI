package config

// Config represents the complete MAGI configuration
type Config struct {
	General   GeneralConfig   `toml:"general"`
	Agents    []AgentConfig   `toml:"agents"`
	Consensus ConsensusConfig `toml:"consensus"`
	Execution ExecutionConfig `toml:"execution"`
	Providers ProvidersConfig `toml:"providers"`
	Storage   StorageConfig   `toml:"storage"`
	Logging   LoggingConfig   `toml:"logging"`
	CLI       CLIConfig       `toml:"cli"`
	Web       WebConfig       `toml:"web"`
}

// GeneralConfig contains general application settings
type GeneralConfig struct {
	Version     string `toml:"version"`
	Environment string `toml:"environment"` // development | production
}

// AgentConfig defines configuration for a single agent
type AgentConfig struct {
	Name         string  `toml:"name"`
	Provider     string  `toml:"provider"`
	Model        string  `toml:"model"`
	SystemPrompt string  `toml:"system_prompt"`
	Temperature  float64 `toml:"temperature"`
	MaxTokens    int     `toml:"max_tokens,omitempty"`
}

// ConsensusConfig contains consensus detection settings
type ConsensusConfig struct {
	Strategy            string  `toml:"strategy"` // structured | judge
	Threshold           float64 `toml:"threshold"`
	MaxDiscussionRounds int     `toml:"max_discussion_rounds"`
	EnableLLMJudge      bool    `toml:"enable_llm_judge"`
}

// ExecutionConfig contains execution settings
type ExecutionConfig struct {
	TimeoutPerAgent int  `toml:"timeout_per_agent"` // seconds
	Parallel        bool `toml:"parallel"`
	RetryOnFailure  bool `toml:"retry_on_failure"`
	MaxRetries      int  `toml:"max_retries"`
	AgentPoolSize   int  `toml:"agent_pool_size"`
}

// ProvidersConfig contains API keys and URLs for providers
type ProvidersConfig struct {
	OpenAIAPIKey    string `toml:"openai_api_key"`
	AnthropicAPIKey string `toml:"anthropic_api_key"`
	GoogleAPIKey    string `toml:"google_api_key"`
	OllamaBaseURL   string `toml:"ollama_base_url"`
}

// StorageConfig contains cache and storage settings
type StorageConfig struct {
	EnableCache  bool   `toml:"enable_cache"`
	CacheBackend string `toml:"cache_backend"` // memory | sqlite
	CacheTTL     int    `toml:"cache_ttl"`     // seconds
	SQLitePath   string `toml:"sqlite_path"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level    string `toml:"level"`     // debug | info | warn | error
	Format   string `toml:"format"`    // json | text
	Output   string `toml:"output"`    // stdout | file
	FilePath string `toml:"file_path"` // path if output is file
}

// CLIConfig contains CLI-specific settings
type CLIConfig struct {
	DefaultOutputFormat string `toml:"default_output_format"` // text | json | markdown
	Colorize            bool   `toml:"colorize"`
	ShowProgress        bool   `toml:"show_progress"`
}

// WebConfig contains web server settings
type WebConfig struct {
	Host                     string `toml:"host"`
	Port                     int    `toml:"port"`
	EnableCORS               bool   `toml:"enable_cors"`
	EnableWebSocket          bool   `toml:"enable_websocket"`
	MaxConcurrentEvaluations int    `toml:"max_concurrent_evaluations"`
}

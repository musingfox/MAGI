package config

// Config represents the complete MAGI configuration
type Config struct {
	General   GeneralConfig   `toml:"general" mapstructure:"general"`
	Agents    []AgentConfig   `toml:"agents" mapstructure:"agents"`
	Consensus ConsensusConfig `toml:"consensus" mapstructure:"consensus"`
	Execution ExecutionConfig `toml:"execution" mapstructure:"execution"`
	Providers ProvidersConfig `toml:"providers" mapstructure:"providers"`
	Storage   StorageConfig   `toml:"storage" mapstructure:"storage"`
	Logging   LoggingConfig   `toml:"logging" mapstructure:"logging"`
	CLI       CLIConfig       `toml:"cli" mapstructure:"cli"`
	Web       WebConfig       `toml:"web" mapstructure:"web"`
}

// GeneralConfig contains general application settings
type GeneralConfig struct {
	Version     string `toml:"version" mapstructure:"version"`
	Environment string `toml:"environment" mapstructure:"environment"` // development | production
}

// AgentConfig defines configuration for a single agent
type AgentConfig struct {
	Name         string  `toml:"name" mapstructure:"name"`
	Provider     string  `toml:"provider" mapstructure:"provider"`
	Model        string  `toml:"model" mapstructure:"model"`
	SystemPrompt string  `toml:"system_prompt" mapstructure:"system_prompt"`
	Temperature  float64 `toml:"temperature" mapstructure:"temperature"`
	MaxTokens    int     `toml:"max_tokens,omitempty" mapstructure:"max_tokens"`
}

// ConsensusConfig contains consensus detection settings
type ConsensusConfig struct {
	Strategy            string  `toml:"strategy" mapstructure:"strategy"`               // judge (default) | structured | hybrid
	Threshold           float64 `toml:"threshold" mapstructure:"threshold"`
	MaxDiscussionRounds int     `toml:"max_discussion_rounds" mapstructure:"max_discussion_rounds"`
	EnableLLMJudge      bool    `toml:"enable_llm_judge" mapstructure:"enable_llm_judge"`
	JudgeProvider       string  `toml:"judge_provider" mapstructure:"judge_provider"`             // e.g. "openai", "ollama"
	JudgeModel          string  `toml:"judge_model" mapstructure:"judge_model"`                   // e.g. "gpt-4o", "qwen3:latest"
	JudgeSystemPrompt   string  `toml:"judge_system_prompt" mapstructure:"judge_system_prompt"`   // custom system prompt (empty = default)
}

// ExecutionConfig contains execution settings
type ExecutionConfig struct {
	TimeoutPerAgent int  `toml:"timeout_per_agent" mapstructure:"timeout_per_agent"` // seconds
	Parallel        bool `toml:"parallel" mapstructure:"parallel"`
	RetryOnFailure  bool `toml:"retry_on_failure" mapstructure:"retry_on_failure"`
	MaxRetries      int  `toml:"max_retries" mapstructure:"max_retries"`
	AgentPoolSize   int  `toml:"agent_pool_size" mapstructure:"agent_pool_size"`
}

// ProvidersConfig contains API keys and URLs for providers
type ProvidersConfig struct {
	OpenAIAPIKey    string `toml:"openai_api_key" mapstructure:"openai_api_key"`
	AnthropicAPIKey string `toml:"anthropic_api_key" mapstructure:"anthropic_api_key"`
	GoogleAPIKey    string `toml:"google_api_key" mapstructure:"google_api_key"`
	OllamaBaseURL   string `toml:"ollama_base_url" mapstructure:"ollama_base_url"`
}

// StorageConfig contains cache and storage settings
type StorageConfig struct {
	EnableCache  bool   `toml:"enable_cache" mapstructure:"enable_cache"`
	CacheBackend string `toml:"cache_backend" mapstructure:"cache_backend"` // memory | sqlite
	CacheTTL     int    `toml:"cache_ttl" mapstructure:"cache_ttl"`         // seconds
	SQLitePath   string `toml:"sqlite_path" mapstructure:"sqlite_path"`
	StatePath    string `toml:"state_path" mapstructure:"state_path"` // NEW: directory for evaluation state files
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level    string `toml:"level" mapstructure:"level"`         // debug | info | warn | error
	Format   string `toml:"format" mapstructure:"format"`       // json | text
	Output   string `toml:"output" mapstructure:"output"`       // stdout | file
	FilePath string `toml:"file_path" mapstructure:"file_path"` // path if output is file
}

// CLIConfig contains CLI-specific settings
type CLIConfig struct {
	DefaultOutputFormat string `toml:"default_output_format" mapstructure:"default_output_format"` // text | json | markdown
	Colorize            bool   `toml:"colorize" mapstructure:"colorize"`
	ShowProgress        bool   `toml:"show_progress" mapstructure:"show_progress"`
}

// WebConfig contains web server settings
type WebConfig struct {
	Host                     string `toml:"host" mapstructure:"host"`
	Port                     int    `toml:"port" mapstructure:"port"`
	EnableCORS               bool   `toml:"enable_cors" mapstructure:"enable_cors"`
	EnableWebSocket          bool   `toml:"enable_websocket" mapstructure:"enable_websocket"`
	MaxConcurrentEvaluations int    `toml:"max_concurrent_evaluations" mapstructure:"max_concurrent_evaluations"`
}

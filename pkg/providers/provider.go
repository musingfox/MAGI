package providers

import (
	"context"
	"strings"
	"time"
)

// Provider defines the interface all AI providers must implement
type Provider interface {
	// Complete sends a prompt to the AI model and returns the response
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)

	// ValidateConfig validates provider-specific configuration
	ValidateConfig(config map[string]interface{}) error

	// Name returns the provider identifier (openai, anthropic, etc.)
	Name() string

	// SupportedModels returns list of available models
	SupportedModels() []string
}

// CompletionRequest represents a request to an AI model
type CompletionRequest struct {
	Prompt         string                 `json:"prompt"`
	SystemPrompt   string                 `json:"system_prompt,omitempty"`
	Model          string                 `json:"model"`
	Temperature    float64                `json:"temperature,omitempty"`
	MaxTokens      int                    `json:"max_tokens,omitempty"`
	ResponseSchema *ResponseSchema        `json:"response_schema,omitempty"` // For structured output
	Extra          map[string]interface{} `json:"extra,omitempty"`
}

// CompletionResponse represents the AI model response
type CompletionResponse struct {
	Text           string                 `json:"text"`
	Model          string                 `json:"model"`
	TokensUsed     int                    `json:"tokens_used"`
	FinishReason   string                 `json:"finish_reason"`
	ResponseTime   time.Duration          `json:"response_time"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	StructuredData interface{}            `json:"structured_data,omitempty"` // Parsed JSON if schema provided
}

// ResponseSchema defines JSON schema for structured output
type ResponseSchema struct {
	Type       string                    `json:"type"`
	Properties map[string]SchemaProperty `json:"properties"`
	Required   []string                  `json:"required"`
}

// ExtractJSON strips markdown code fences and extracts raw JSON from text.
// LLMs often wrap JSON responses in ```json...``` blocks.
func ExtractJSON(text string) string {
	trimmed := strings.TrimSpace(text)

	// Strip ```json ... ``` or ``` ... ```
	if strings.HasPrefix(trimmed, "```") {
		// Remove opening fence (with optional language tag)
		idx := strings.Index(trimmed, "\n")
		if idx != -1 {
			trimmed = trimmed[idx+1:]
		}
		// Remove closing fence
		if last := strings.LastIndex(trimmed, "```"); last != -1 {
			trimmed = trimmed[:last]
		}
		return strings.TrimSpace(trimmed)
	}

	return trimmed
}

// SchemaProperty defines a property in the response schema
type SchemaProperty struct {
	Type        string          `json:"type"`
	Description string          `json:"description,omitempty"`
	Enum        []string        `json:"enum,omitempty"`
	Items       *SchemaProperty `json:"items,omitempty"` // Required for array types
}

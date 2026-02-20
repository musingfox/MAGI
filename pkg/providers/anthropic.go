package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultAnthropicBaseURL = "https://api.anthropic.com"
	anthropicMessagesPath   = "/v1/messages"
	anthropicAPIVersion     = "2023-06-01"
)

// AnthropicProvider implements the Provider interface for Anthropic
type AnthropicProvider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewAnthropicProvider creates a new Anthropic provider
func NewAnthropicProvider(apiKey, baseURL string) *AnthropicProvider {
	if baseURL == "" {
		baseURL = defaultAnthropicBaseURL
	}

	return &AnthropicProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Name returns the provider identifier
func (p *AnthropicProvider) Name() string {
	return "anthropic"
}

// SupportedModels returns list of available Anthropic models
func (p *AnthropicProvider) SupportedModels() []string {
	return []string{
		"claude-3-5-sonnet-20241022",
		"claude-3-opus-20240229",
		"claude-3-sonnet-20240229",
		"claude-3-haiku-20240307",
	}
}

// ValidateConfig validates provider-specific configuration
func (p *AnthropicProvider) ValidateConfig(config map[string]interface{}) error {
	apiKey, ok := config["api_key"]
	if !ok {
		return fmt.Errorf("api_key is required")
	}

	apiKeyStr, ok := apiKey.(string)
	if !ok || apiKeyStr == "" {
		return fmt.Errorf("api_key must be a non-empty string")
	}

	return nil
}

// Complete sends a prompt to Anthropic and returns the response
func (p *AnthropicProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	startTime := time.Now()

	// Build request body
	reqBody := p.buildRequestBody(req)

	// Marshal to JSON
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		p.baseURL+anthropicMessagesPath,
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicAPIVersion)

	// Send request
	httpResp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check for errors
	if httpResp.StatusCode != http.StatusOK {
		return nil, p.parseError(respBody)
	}

	// Parse response
	var apiResp anthropicResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Extract response
	responseTime := time.Since(startTime)
	return p.buildResponse(apiResp, req.ResponseSchema, responseTime)
}

// buildRequestBody constructs the Anthropic API request body
func (p *AnthropicProvider) buildRequestBody(req CompletionRequest) map[string]interface{} {
	messages := []map[string]string{
		{
			"role":    "user",
			"content": req.Prompt,
		},
	}

	body := map[string]interface{}{
		"model":    req.Model,
		"messages": messages,
	}

	// Anthropic uses max_tokens (required)
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 4096 // Default max tokens
	}
	body["max_tokens"] = maxTokens

	// Add system prompt if provided
	systemPrompt := req.SystemPrompt
	if req.ResponseSchema != nil {
		// For structured output, append JSON instruction to system prompt
		schemaJSON, _ := json.Marshal(map[string]interface{}{
			"type":       req.ResponseSchema.Type,
			"properties": req.ResponseSchema.Properties,
			"required":   req.ResponseSchema.Required,
		})

		jsonInstruction := fmt.Sprintf("\n\nRespond with valid JSON matching this schema: %s", string(schemaJSON))
		systemPrompt += jsonInstruction
	}

	if systemPrompt != "" {
		body["system"] = systemPrompt
	}

	if req.Temperature > 0 {
		body["temperature"] = req.Temperature
	}

	return body
}

// buildResponse constructs the CompletionResponse from Anthropic API response
func (p *AnthropicProvider) buildResponse(apiResp anthropicResponse, schema *ResponseSchema, responseTime time.Duration) (*CompletionResponse, error) {
	if len(apiResp.Content) == 0 {
		return nil, fmt.Errorf("no content in response")
	}

	content := apiResp.Content[0]
	resp := &CompletionResponse{
		Text:         content.Text,
		Model:        apiResp.Model,
		TokensUsed:   apiResp.Usage.InputTokens + apiResp.Usage.OutputTokens,
		FinishReason: apiResp.StopReason,
		ResponseTime: responseTime,
	}

	// Parse structured data if schema was provided
	if schema != nil && content.Text != "" {
		cleaned := ExtractJSON(content.Text)
		var structuredData interface{}
		if err := json.Unmarshal([]byte(cleaned), &structuredData); err != nil {
			return nil, fmt.Errorf("failed to parse structured response: %w", err)
		}
		resp.StructuredData = structuredData
	}

	return resp, nil
}

// parseError extracts error information from Anthropic error response
func (p *AnthropicProvider) parseError(body []byte) error {
	var errResp struct {
		Type  string `json:"type"`
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("API error: %s", string(body))
	}

	return fmt.Errorf("Anthropic API error [%s]: %s", errResp.Error.Type, errResp.Error.Message)
}

// anthropicResponse represents the Anthropic API response structure
type anthropicResponse struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Role       string `json:"role"`
	Model      string `json:"model"`
	Content    []anthropicContent `json:"content"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type anthropicContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

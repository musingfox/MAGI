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
	defaultOllamaBaseURL = "http://localhost:11434"
	ollamaChatPath       = "/api/chat"
)

// OllamaProvider implements the Provider interface for Ollama
type OllamaProvider struct {
	baseURL string
	client  *http.Client
}

// NewOllamaProvider creates a new Ollama provider
func NewOllamaProvider(baseURL string) *OllamaProvider {
	if baseURL == "" {
		baseURL = defaultOllamaBaseURL
	}

	return &OllamaProvider{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Name returns the provider identifier
func (p *OllamaProvider) Name() string {
	return "ollama"
}

// SupportedModels returns list of available Ollama models
func (p *OllamaProvider) SupportedModels() []string {
	return []string{
		"llama3.2",
		"mistral",
		"qwen2.5",
		"gemma2",
	}
}

// ValidateConfig validates provider-specific configuration
func (p *OllamaProvider) ValidateConfig(config map[string]interface{}) error {
	// Ollama runs locally and doesn't require API key
	// Only validate base_url if provided

	if baseURL, ok := config["base_url"]; ok {
		if _, isString := baseURL.(string); !isString {
			return fmt.Errorf("base_url must be a string")
		}
	}

	return nil
}

// Complete sends a prompt to Ollama and returns the response
func (p *OllamaProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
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
		p.baseURL+ollamaChatPath,
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")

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
	var apiResp ollamaResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Extract response
	responseTime := time.Since(startTime)
	return p.buildResponse(apiResp, req.ResponseSchema, responseTime)
}

// buildRequestBody constructs the Ollama API request body
func (p *OllamaProvider) buildRequestBody(req CompletionRequest) map[string]interface{} {
	messages := []map[string]string{}

	// Build system prompt with schema if needed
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
		messages = append(messages, map[string]string{
			"role":    "system",
			"content": systemPrompt,
		})
	}

	messages = append(messages, map[string]string{
		"role":    "user",
		"content": req.Prompt,
	})

	body := map[string]interface{}{
		"model":    req.Model,
		"messages": messages,
		"stream":   false,
	}

	// Add options if temperature or max tokens specified
	options := map[string]interface{}{}
	if req.Temperature > 0 {
		options["temperature"] = req.Temperature
	}
	if req.MaxTokens > 0 {
		options["num_predict"] = req.MaxTokens
	}
	if len(options) > 0 {
		body["options"] = options
	}

	// Enable JSON mode if schema provided
	if req.ResponseSchema != nil {
		body["format"] = "json"
	}

	return body
}

// buildResponse constructs the CompletionResponse from Ollama API response
func (p *OllamaProvider) buildResponse(apiResp ollamaResponse, schema *ResponseSchema, responseTime time.Duration) (*CompletionResponse, error) {
	text := apiResp.Message.Content

	// Determine finish reason
	finishReason := "unknown"
	if apiResp.Done {
		finishReason = "stop"
	}

	resp := &CompletionResponse{
		Text:         text,
		Model:        apiResp.Model,
		TokensUsed:   apiResp.PromptEvalCount + apiResp.EvalCount,
		FinishReason: finishReason,
		ResponseTime: responseTime,
	}

	// Parse structured data if schema was provided
	if schema != nil && text != "" {
		cleaned := ExtractJSON(text)
		var structuredData interface{}
		if err := json.Unmarshal([]byte(cleaned), &structuredData); err != nil {
			return nil, fmt.Errorf("failed to parse structured response: %w", err)
		}
		resp.StructuredData = structuredData
	}

	return resp, nil
}

// parseError extracts error information from Ollama error response
func (p *OllamaProvider) parseError(body []byte) error {
	var errResp struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("API error: %s", string(body))
	}

	return fmt.Errorf("Ollama API error: %s", errResp.Error)
}

// ollamaResponse represents the Ollama API response structure
type ollamaResponse struct {
	Model           string        `json:"model"`
	Message         ollamaMessage `json:"message"`
	Done            bool          `json:"done"`
	TotalDuration   int64         `json:"total_duration"`
	PromptEvalCount int           `json:"prompt_eval_count"`
	EvalCount       int           `json:"eval_count"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

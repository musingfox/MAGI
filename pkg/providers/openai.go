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
	defaultOpenAIBaseURL = "https://api.openai.com"
	openAICompletionPath = "/v1/chat/completions"
)

// OpenAIProvider implements the Provider interface for OpenAI
type OpenAIProvider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewOpenAIProvider creates a new OpenAI provider
func NewOpenAIProvider(apiKey, baseURL string) *OpenAIProvider {
	if baseURL == "" {
		baseURL = defaultOpenAIBaseURL
	}

	return &OpenAIProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Name returns the provider identifier
func (p *OpenAIProvider) Name() string {
	return "openai"
}

// SupportedModels returns list of available OpenAI models
func (p *OpenAIProvider) SupportedModels() []string {
	return []string{
		"gpt-4-turbo",
		"gpt-4",
		"gpt-4-32k",
		"gpt-3.5-turbo",
		"gpt-3.5-turbo-16k",
	}
}

// ValidateConfig validates provider-specific configuration
func (p *OpenAIProvider) ValidateConfig(config map[string]interface{}) error {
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

// Complete sends a prompt to OpenAI and returns the response
func (p *OpenAIProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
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
		p.baseURL+openAICompletionPath,
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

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
	var apiResp openAIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Extract response
	responseTime := time.Since(startTime)
	return p.buildResponse(apiResp, req.ResponseSchema, responseTime)
}

// buildRequestBody constructs the OpenAI API request body
func (p *OpenAIProvider) buildRequestBody(req CompletionRequest) map[string]interface{} {
	messages := []map[string]string{}

	if req.SystemPrompt != "" {
		messages = append(messages, map[string]string{
			"role":    "system",
			"content": req.SystemPrompt,
		})
	}

	messages = append(messages, map[string]string{
		"role":    "user",
		"content": req.Prompt,
	})

	body := map[string]interface{}{
		"model":    req.Model,
		"messages": messages,
	}

	if req.Temperature > 0 {
		body["temperature"] = req.Temperature
	}

	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}

	// Add structured output schema if provided
	if req.ResponseSchema != nil {
		body["response_format"] = map[string]interface{}{
			"type": "json_schema",
			"json_schema": map[string]interface{}{
				"name":   "response",
				"strict": true,
				"schema": map[string]interface{}{
					"type":       req.ResponseSchema.Type,
					"properties": req.ResponseSchema.Properties,
					"required":   req.ResponseSchema.Required,
					"additionalProperties": false,
				},
			},
		}
	}

	return body
}

// buildResponse constructs the CompletionResponse from OpenAI API response
func (p *OpenAIProvider) buildResponse(apiResp openAIResponse, schema *ResponseSchema, responseTime time.Duration) (*CompletionResponse, error) {
	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	choice := apiResp.Choices[0]
	resp := &CompletionResponse{
		Text:         choice.Message.Content,
		Model:        apiResp.Model,
		TokensUsed:   apiResp.Usage.TotalTokens,
		FinishReason: choice.FinishReason,
		ResponseTime: responseTime,
	}

	// Parse structured data if schema was provided
	if schema != nil && choice.Message.Content != "" {
		cleaned := ExtractJSON(choice.Message.Content)
		var structuredData interface{}
		if err := json.Unmarshal([]byte(cleaned), &structuredData); err != nil {
			return nil, fmt.Errorf("failed to parse structured response: %w", err)
		}
		resp.StructuredData = structuredData
	}

	return resp, nil
}

// parseError extracts error information from OpenAI error response
func (p *OpenAIProvider) parseError(body []byte) error {
	var errResp struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("API error: %s", string(body))
	}

	return fmt.Errorf("OpenAI API error [%s]: %s", errResp.Error.Type, errResp.Error.Message)
}

// openAIResponse represents the OpenAI API response structure
type openAIResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

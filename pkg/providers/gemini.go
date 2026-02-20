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
	defaultGeminiBaseURL = "https://generativelanguage.googleapis.com"
	geminiGeneratePath   = "/v1beta/models/%s:generateContent"
)

// GeminiProvider implements the Provider interface for Google Gemini
type GeminiProvider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewGeminiProvider creates a new Gemini provider
func NewGeminiProvider(apiKey, baseURL string) *GeminiProvider {
	if baseURL == "" {
		baseURL = defaultGeminiBaseURL
	}

	return &GeminiProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Name returns the provider identifier
func (p *GeminiProvider) Name() string {
	return "gemini"
}

// SupportedModels returns list of available Gemini models
func (p *GeminiProvider) SupportedModels() []string {
	return []string{
		"gemini-2.5-pro",
		"gemini-2.5-flash",
		"gemini-2.0-flash",
	}
}

// ValidateConfig validates provider-specific configuration
func (p *GeminiProvider) ValidateConfig(config map[string]interface{}) error {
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

// Complete sends a prompt to Gemini and returns the response
func (p *GeminiProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	startTime := time.Now()

	// Build request body
	reqBody := p.buildRequestBody(req)

	// Marshal to JSON
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request — model is embedded in the URL path
	url := fmt.Sprintf("%s"+geminiGeneratePath+"?key=%s", p.baseURL, req.Model, p.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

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
	var apiResp geminiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	responseTime := time.Since(startTime)
	return p.buildResponse(apiResp, req.Model, req.ResponseSchema, responseTime)
}

// buildRequestBody constructs the Gemini API request body
func (p *GeminiProvider) buildRequestBody(req CompletionRequest) map[string]interface{} {
	contents := []map[string]interface{}{
		{
			"role": "user",
			"parts": []map[string]string{
				{"text": req.Prompt},
			},
		},
	}

	body := map[string]interface{}{
		"contents": contents,
	}

	// Add system instruction if provided
	systemPrompt := req.SystemPrompt
	if req.ResponseSchema != nil {
		schemaJSON, _ := json.Marshal(map[string]interface{}{
			"type":       req.ResponseSchema.Type,
			"properties": req.ResponseSchema.Properties,
			"required":   req.ResponseSchema.Required,
		})
		jsonInstruction := fmt.Sprintf("\n\nRespond with valid JSON matching this schema: %s", string(schemaJSON))
		systemPrompt += jsonInstruction
	}

	if systemPrompt != "" {
		body["systemInstruction"] = map[string]interface{}{
			"parts": []map[string]string{
				{"text": systemPrompt},
			},
		}
	}

	// Generation config
	genConfig := map[string]interface{}{}
	if req.Temperature > 0 {
		genConfig["temperature"] = req.Temperature
	}
	if req.MaxTokens > 0 {
		genConfig["maxOutputTokens"] = req.MaxTokens
	}
	if len(genConfig) > 0 {
		body["generationConfig"] = genConfig
	}

	return body
}

// buildResponse constructs the CompletionResponse from Gemini API response
func (p *GeminiProvider) buildResponse(apiResp geminiResponse, model string, schema *ResponseSchema, responseTime time.Duration) (*CompletionResponse, error) {
	if len(apiResp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates in response")
	}

	candidate := apiResp.Candidates[0]
	if len(candidate.Content.Parts) == 0 {
		return nil, fmt.Errorf("no parts in response content")
	}

	text := candidate.Content.Parts[0].Text

	resp := &CompletionResponse{
		Text:         text,
		Model:        model,
		TokensUsed:   apiResp.UsageMetadata.TotalTokenCount,
		FinishReason: candidate.FinishReason,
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

// parseError extracts error information from Gemini error response
func (p *GeminiProvider) parseError(body []byte) error {
	var errResp struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Status  string `json:"status"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("API error: %s", string(body))
	}

	return fmt.Errorf("Gemini API error [%s]: %s", errResp.Error.Status, errResp.Error.Message)
}

// geminiResponse represents the Gemini API response structure
type geminiResponse struct {
	Candidates []geminiCandidate `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

type geminiCandidate struct {
	Content      geminiContent `json:"content"`
	FinishReason string        `json:"finishReason"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
	Role  string       `json:"role"`
}

type geminiPart struct {
	Text string `json:"text"`
}

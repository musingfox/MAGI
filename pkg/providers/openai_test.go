package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewOpenAIProvider(t *testing.T) {
	t.Run("create provider with API key", func(t *testing.T) {
		provider := NewOpenAIProvider("test-api-key", "")
		assert.NotNil(t, provider)
		assert.Equal(t, "openai", provider.Name())
	})

	t.Run("create provider with custom base URL", func(t *testing.T) {
		provider := NewOpenAIProvider("test-key", "https://custom.openai.com")
		assert.NotNil(t, provider)
	})
}

func TestOpenAIProviderName(t *testing.T) {
	provider := NewOpenAIProvider("test-key", "")
	assert.Equal(t, "openai", provider.Name())
}

func TestOpenAIProviderSupportedModels(t *testing.T) {
	provider := NewOpenAIProvider("test-key", "")
	models := provider.SupportedModels()

	assert.NotEmpty(t, models)
	assert.Contains(t, models, "gpt-4-turbo")
	assert.Contains(t, models, "gpt-4")
	assert.Contains(t, models, "gpt-3.5-turbo")
}

func TestOpenAIProviderValidateConfig(t *testing.T) {
	provider := NewOpenAIProvider("test-key", "")

	t.Run("valid config", func(t *testing.T) {
		config := map[string]interface{}{
			"api_key": "sk-test123",
			"model":   "gpt-4",
		}
		err := provider.ValidateConfig(config)
		assert.NoError(t, err)
	})

	t.Run("missing api_key", func(t *testing.T) {
		config := map[string]interface{}{
			"model": "gpt-4",
		}
		err := provider.ValidateConfig(config)
		assert.Error(t, err)
	})

	t.Run("empty api_key", func(t *testing.T) {
		config := map[string]interface{}{
			"api_key": "",
		}
		err := provider.ValidateConfig(config)
		assert.Error(t, err)
	})
}

func TestOpenAIProviderComplete(t *testing.T) {
	t.Run("successful completion without schema", func(t *testing.T) {
		// Create mock HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/v1/chat/completions", r.URL.Path)
			assert.Equal(t, "POST", r.Method)
			assert.Equal(t, "Bearer test-api-key", r.Header.Get("Authorization"))

			response := map[string]interface{}{
				"id":      "chatcmpl-123",
				"object":  "chat.completion",
				"created": 1677652288,
				"model":   "gpt-4-turbo",
				"choices": []map[string]interface{}{
					{
						"index": 0,
						"message": map[string]interface{}{
							"role":    "assistant",
							"content": "This is a test response",
						},
						"finish_reason": "stop",
					},
				},
				"usage": map[string]interface{}{
					"prompt_tokens":     10,
					"completion_tokens": 20,
					"total_tokens":      30,
				},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOpenAIProvider("test-api-key", server.URL)

		req := CompletionRequest{
			Prompt:       "Test prompt",
			SystemPrompt: "You are a helpful assistant",
			Model:        "gpt-4-turbo",
			Temperature:  0.7,
			MaxTokens:    100,
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "This is a test response", resp.Text)
		assert.Equal(t, "gpt-4-turbo", resp.Model)
		assert.Equal(t, 30, resp.TokensUsed)
		assert.Equal(t, "stop", resp.FinishReason)
		assert.Greater(t, resp.ResponseTime, time.Duration(0))
	})

	t.Run("successful completion with structured output", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify structured output request
			var reqBody map[string]interface{}
			json.NewDecoder(r.Body).Decode(&reqBody)

			responseFormat, ok := reqBody["response_format"].(map[string]interface{})
			assert.True(t, ok)
			assert.Equal(t, "json_schema", responseFormat["type"])

			structuredResponse := map[string]interface{}{
				"conclusion": "Test conclusion",
				"confidence": 0.95,
				"reasoning":  []string{"reason1", "reason2"},
			}
			structuredJSON, _ := json.Marshal(structuredResponse)

			response := map[string]interface{}{
				"id":      "chatcmpl-456",
				"object":  "chat.completion",
				"created": 1677652288,
				"model":   "gpt-4-turbo",
				"choices": []map[string]interface{}{
					{
						"index": 0,
						"message": map[string]interface{}{
							"role":    "assistant",
							"content": string(structuredJSON),
						},
						"finish_reason": "stop",
					},
				},
				"usage": map[string]interface{}{
					"total_tokens": 50,
				},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOpenAIProvider("test-api-key", server.URL)

		schema := &ResponseSchema{
			Type:     "object",
			Required: []string{"conclusion", "confidence"},
			Properties: map[string]SchemaProperty{
				"conclusion": {Type: "string"},
				"confidence": {Type: "number"},
			},
		}

		req := CompletionRequest{
			Prompt:         "Analyze this",
			Model:          "gpt-4-turbo",
			ResponseSchema: schema,
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.NotNil(t, resp.StructuredData)

		data, ok := resp.StructuredData.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Test conclusion", data["conclusion"])
		assert.Equal(t, 0.95, data["confidence"])
	})

	t.Run("API error handling", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			response := map[string]interface{}{
				"error": map[string]interface{}{
					"message": "Invalid API key",
					"type":    "invalid_request_error",
				},
			}
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOpenAIProvider("invalid-key", server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "gpt-4",
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "Invalid API key")
	})

	t.Run("context cancellation", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(2 * time.Second)
		}))
		defer server.Close()

		provider := NewOpenAIProvider("test-key", server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "gpt-4",
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		resp, err := provider.Complete(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

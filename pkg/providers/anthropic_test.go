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

func TestNewAnthropicProvider(t *testing.T) {
	t.Run("create provider with API key", func(t *testing.T) {
		provider := NewAnthropicProvider("test-api-key", "")
		assert.NotNil(t, provider)
		assert.Equal(t, "anthropic", provider.Name())
	})

	t.Run("create provider with custom base URL", func(t *testing.T) {
		provider := NewAnthropicProvider("test-key", "https://custom.anthropic.com")
		assert.NotNil(t, provider)
	})
}

func TestAnthropicProviderName(t *testing.T) {
	provider := NewAnthropicProvider("test-key", "")
	assert.Equal(t, "anthropic", provider.Name())
}

func TestAnthropicProviderSupportedModels(t *testing.T) {
	provider := NewAnthropicProvider("test-key", "")
	models := provider.SupportedModels()

	assert.NotEmpty(t, models)
	assert.Contains(t, models, "claude-3-5-sonnet-20241022")
	assert.Contains(t, models, "claude-3-opus-20240229")
	assert.Contains(t, models, "claude-3-sonnet-20240229")
}

func TestAnthropicProviderValidateConfig(t *testing.T) {
	provider := NewAnthropicProvider("test-key", "")

	t.Run("valid config", func(t *testing.T) {
		config := map[string]interface{}{
			"api_key": "sk-ant-test123",
			"model":   "claude-3-opus-20240229",
		}
		err := provider.ValidateConfig(config)
		assert.NoError(t, err)
	})

	t.Run("missing api_key", func(t *testing.T) {
		config := map[string]interface{}{
			"model": "claude-3-opus-20240229",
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

func TestAnthropicProviderComplete(t *testing.T) {
	t.Run("successful completion", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/v1/messages", r.URL.Path)
			assert.Equal(t, "POST", r.Method)
			assert.Equal(t, "test-api-key", r.Header.Get("x-api-key"))
			assert.Equal(t, "2023-06-01", r.Header.Get("anthropic-version"))

			response := map[string]interface{}{
				"id":    "msg_123",
				"type":  "message",
				"role":  "assistant",
				"model": "claude-3-opus-20240229",
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": "This is a test response from Claude",
					},
				},
				"stop_reason": "end_turn",
				"usage": map[string]interface{}{
					"input_tokens":  10,
					"output_tokens": 20,
				},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewAnthropicProvider("test-api-key", server.URL)

		req := CompletionRequest{
			Prompt:       "Test prompt",
			SystemPrompt: "You are a helpful assistant",
			Model:        "claude-3-opus-20240229",
			Temperature:  0.7,
			MaxTokens:    1000,
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "This is a test response from Claude", resp.Text)
		assert.Equal(t, "claude-3-opus-20240229", resp.Model)
		assert.Equal(t, 30, resp.TokensUsed) // 10 + 20
		assert.Equal(t, "end_turn", resp.FinishReason)
		assert.Greater(t, resp.ResponseTime, time.Duration(0))
	})

	t.Run("successful completion with structured output", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var reqBody map[string]interface{}
			json.NewDecoder(r.Body).Decode(&reqBody)

			// Verify system prompt includes JSON instruction
			system, ok := reqBody["system"].(string)
			assert.True(t, ok)
			assert.Contains(t, system, "JSON")

			structuredResponse := map[string]interface{}{
				"conclusion": "Test conclusion",
				"confidence": 0.9,
				"reasoning":  []string{"reason1", "reason2"},
			}
			structuredJSON, _ := json.Marshal(structuredResponse)

			response := map[string]interface{}{
				"id":    "msg_456",
				"type":  "message",
				"role":  "assistant",
				"model": "claude-3-opus-20240229",
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": string(structuredJSON),
					},
				},
				"stop_reason": "end_turn",
				"usage": map[string]interface{}{
					"input_tokens":  15,
					"output_tokens": 35,
				},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewAnthropicProvider("test-api-key", server.URL)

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
			Model:          "claude-3-opus-20240229",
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
		assert.Equal(t, 0.9, data["confidence"])
	})

	t.Run("API error handling", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			response := map[string]interface{}{
				"type": "error",
				"error": map[string]interface{}{
					"type":    "authentication_error",
					"message": "Invalid API key",
				},
			}
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewAnthropicProvider("invalid-key", server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "claude-3-opus-20240229",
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

		provider := NewAnthropicProvider("test-key", server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "claude-3-opus-20240229",
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		resp, err := provider.Complete(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

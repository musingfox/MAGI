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

func TestNewOllamaProvider(t *testing.T) {
	t.Run("create provider with default base URL", func(t *testing.T) {
		provider := NewOllamaProvider("")
		assert.NotNil(t, provider)
		assert.Equal(t, "ollama", provider.Name())
		assert.Equal(t, defaultOllamaBaseURL, provider.baseURL)
	})

	t.Run("create provider with custom base URL", func(t *testing.T) {
		provider := NewOllamaProvider("http://custom-ollama:11434")
		assert.NotNil(t, provider)
		assert.Equal(t, "http://custom-ollama:11434", provider.baseURL)
	})
}

func TestOllamaProviderName(t *testing.T) {
	provider := NewOllamaProvider("")
	assert.Equal(t, "ollama", provider.Name())
}

func TestOllamaProviderSupportedModels(t *testing.T) {
	provider := NewOllamaProvider("")
	models := provider.SupportedModels()

	assert.NotEmpty(t, models)
	assert.Contains(t, models, "llama3.2")
	assert.Contains(t, models, "mistral")
	assert.Contains(t, models, "qwen2.5")
	assert.Contains(t, models, "gemma2")
	assert.Len(t, models, 4)
}

func TestOllamaProviderValidateConfig(t *testing.T) {
	provider := NewOllamaProvider("")

	t.Run("valid config with base_url", func(t *testing.T) {
		config := map[string]interface{}{
			"base_url": "http://localhost:11434",
			"model":    "llama3.2",
		}
		err := provider.ValidateConfig(config)
		assert.NoError(t, err)
	})

	t.Run("valid config without base_url", func(t *testing.T) {
		config := map[string]interface{}{
			"model": "mistral",
		}
		err := provider.ValidateConfig(config)
		assert.NoError(t, err)
	})

	t.Run("invalid base_url type", func(t *testing.T) {
		config := map[string]interface{}{
			"base_url": 12345,
		}
		err := provider.ValidateConfig(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "base_url must be a string")
	})

	t.Run("empty config", func(t *testing.T) {
		config := map[string]interface{}{}
		err := provider.ValidateConfig(config)
		assert.NoError(t, err)
	})
}

func TestOllamaProviderComplete_Success(t *testing.T) {
	t.Run("successful completion without schema", func(t *testing.T) {
		// Create mock HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/api/chat", r.URL.Path)
			assert.Equal(t, "POST", r.Method)
			assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

			// Verify request body
			var reqBody map[string]interface{}
			json.NewDecoder(r.Body).Decode(&reqBody)
			assert.Equal(t, "llama3.2", reqBody["model"])
			assert.Equal(t, false, reqBody["stream"])

			// Verify messages structure
			messages, ok := reqBody["messages"].([]interface{})
			assert.True(t, ok)
			assert.Len(t, messages, 2) // system + user

			response := map[string]interface{}{
				"model": "llama3.2",
				"message": map[string]interface{}{
					"role":    "assistant",
					"content": "This is a test response from Ollama",
				},
				"done":              true,
				"total_duration":    1234567890,
				"prompt_eval_count": 10,
				"eval_count":        20,
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOllamaProvider(server.URL)

		req := CompletionRequest{
			Prompt:       "Test prompt",
			SystemPrompt: "You are a helpful assistant",
			Model:        "llama3.2",
			Temperature:  0.7,
			MaxTokens:    100,
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "This is a test response from Ollama", resp.Text)
		assert.Equal(t, "llama3.2", resp.Model)
		assert.Equal(t, 30, resp.TokensUsed) // 10 + 20
		assert.Equal(t, "stop", resp.FinishReason)
		assert.Greater(t, resp.ResponseTime, time.Duration(0))
	})
}

func TestOllamaProviderComplete_WithStructuredOutput(t *testing.T) {
	t.Run("successful completion with JSON schema", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify structured output request
			var reqBody map[string]interface{}
			json.NewDecoder(r.Body).Decode(&reqBody)

			// Verify JSON format is enabled
			assert.Equal(t, "json", reqBody["format"])

			// Verify system prompt includes schema
			messages := reqBody["messages"].([]interface{})
			systemMsg := messages[0].(map[string]interface{})
			systemContent := systemMsg["content"].(string)
			assert.Contains(t, systemContent, "Respond with valid JSON matching this schema")

			structuredResponse := map[string]interface{}{
				"conclusion": "Test conclusion",
				"confidence": 0.95,
				"reasoning":  []string{"reason1", "reason2"},
			}
			structuredJSON, _ := json.Marshal(structuredResponse)

			response := map[string]interface{}{
				"model": "llama3.2",
				"message": map[string]interface{}{
					"role":    "assistant",
					"content": string(structuredJSON),
				},
				"done":              true,
				"total_duration":    1234567890,
				"prompt_eval_count": 15,
				"eval_count":        25,
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOllamaProvider(server.URL)

		schema := &ResponseSchema{
			Type:     "object",
			Required: []string{"conclusion", "confidence"},
			Properties: map[string]SchemaProperty{
				"conclusion": {Type: "string"},
				"confidence": {Type: "number"},
				"reasoning": {
					Type:  "array",
					Items: &SchemaProperty{Type: "string"},
				},
			},
		}

		req := CompletionRequest{
			Prompt:         "Analyze this",
			Model:          "llama3.2",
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

	t.Run("structured output with markdown code fence", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Ollama sometimes wraps JSON in markdown code fences
			jsonContent := `{"conclusion":"Wrapped in fence","confidence":0.8}`
			wrappedJSON := "```json\n" + jsonContent + "\n```"

			response := map[string]interface{}{
				"model": "llama3.2",
				"message": map[string]interface{}{
					"role":    "assistant",
					"content": wrappedJSON,
				},
				"done":              true,
				"prompt_eval_count": 10,
				"eval_count":        15,
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOllamaProvider(server.URL)

		schema := &ResponseSchema{
			Type:     "object",
			Required: []string{"conclusion", "confidence"},
			Properties: map[string]SchemaProperty{
				"conclusion": {Type: "string"},
				"confidence": {Type: "number"},
			},
		}

		req := CompletionRequest{
			Prompt:         "Test",
			Model:          "llama3.2",
			ResponseSchema: schema,
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		require.NoError(t, err)
		data, ok := resp.StructuredData.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Wrapped in fence", data["conclusion"])
		assert.Equal(t, 0.8, data["confidence"])
	})
}

func TestOllamaProviderComplete_APIError(t *testing.T) {
	t.Run("Ollama API returns error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			response := map[string]interface{}{
				"error": "model 'invalid-model' not found",
			}
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOllamaProvider(server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "invalid-model",
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "model 'invalid-model' not found")
	})

	t.Run("invalid JSON in error response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Internal server error"))
		}))
		defer server.Close()

		provider := NewOllamaProvider(server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "llama3.2",
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "API error")
	})
}

func TestOllamaProviderComplete_ContextCancellation(t *testing.T) {
	t.Run("request cancelled by context timeout", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(2 * time.Second)
		}))
		defer server.Close()

		provider := NewOllamaProvider(server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "llama3.2",
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		resp, err := provider.Complete(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestOllamaProviderComplete_ConnectionFailure(t *testing.T) {
	t.Run("Ollama not running - connection refused", func(t *testing.T) {
		// Use a port that's definitely not listening
		provider := NewOllamaProvider("http://localhost:9999")

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "llama3.2",
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "failed to send request")
	})
}

func TestOllamaProviderComplete_RequestBodyConstruction(t *testing.T) {
	t.Run("verify options are included when specified", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var reqBody map[string]interface{}
			json.NewDecoder(r.Body).Decode(&reqBody)

			// Verify options structure
			options, ok := reqBody["options"].(map[string]interface{})
			assert.True(t, ok)
			assert.Equal(t, 0.8, options["temperature"])
			assert.Equal(t, float64(500), options["num_predict"])

			response := map[string]interface{}{
				"model": "llama3.2",
				"message": map[string]interface{}{
					"role":    "assistant",
					"content": "Response",
				},
				"done":              true,
				"prompt_eval_count": 5,
				"eval_count":        10,
			}
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOllamaProvider(server.URL)

		req := CompletionRequest{
			Prompt:      "Test",
			Model:       "llama3.2",
			Temperature: 0.8,
			MaxTokens:   500,
		}

		ctx := context.Background()
		_, err := provider.Complete(ctx, req)
		assert.NoError(t, err)
	})

	t.Run("verify no options when not specified", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var reqBody map[string]interface{}
			json.NewDecoder(r.Body).Decode(&reqBody)

			// Options should not be present
			_, hasOptions := reqBody["options"]
			assert.False(t, hasOptions)

			response := map[string]interface{}{
				"model": "llama3.2",
				"message": map[string]interface{}{
					"role":    "assistant",
					"content": "Response",
				},
				"done":              true,
				"prompt_eval_count": 5,
				"eval_count":        10,
			}
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewOllamaProvider(server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "llama3.2",
		}

		ctx := context.Background()
		_, err := provider.Complete(ctx, req)
		assert.NoError(t, err)
	})
}

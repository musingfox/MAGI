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

func TestNewGeminiProvider(t *testing.T) {
	t.Run("create provider with API key", func(t *testing.T) {
		provider := NewGeminiProvider("test-api-key", "")
		assert.NotNil(t, provider)
		assert.Equal(t, "gemini", provider.Name())
	})

	t.Run("create provider with custom base URL", func(t *testing.T) {
		provider := NewGeminiProvider("test-key", "https://custom.googleapis.com")
		assert.NotNil(t, provider)
		assert.Equal(t, "https://custom.googleapis.com", provider.baseURL)
	})
}

func TestGeminiProviderSupportedModels(t *testing.T) {
	provider := NewGeminiProvider("test-key", "")
	models := provider.SupportedModels()

	assert.NotEmpty(t, models)
	assert.Contains(t, models, "gemini-2.5-pro")
	assert.Contains(t, models, "gemini-2.0-flash")
}

func TestGeminiProviderValidateConfig(t *testing.T) {
	provider := NewGeminiProvider("test-key", "")

	t.Run("valid config", func(t *testing.T) {
		config := map[string]interface{}{
			"api_key": "test-key-123",
		}
		err := provider.ValidateConfig(config)
		assert.NoError(t, err)
	})

	t.Run("missing api_key", func(t *testing.T) {
		config := map[string]interface{}{}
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

func TestGeminiProviderComplete(t *testing.T) {
	t.Run("successful completion", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify URL path contains model and key
			assert.Contains(t, r.URL.Path, "/v1beta/models/gemini-2.0-flash:generateContent")
			assert.Equal(t, "test-api-key", r.URL.Query().Get("key"))
			assert.Equal(t, "POST", r.Method)

			// Verify request body
			var reqBody map[string]interface{}
			json.NewDecoder(r.Body).Decode(&reqBody)

			contents, ok := reqBody["contents"].([]interface{})
			assert.True(t, ok)
			assert.Len(t, contents, 1)

			response := geminiResponse{
				Candidates: []geminiCandidate{
					{
						Content: geminiContent{
							Parts: []geminiPart{{Text: "This is a Gemini test response"}},
							Role:  "model",
						},
						FinishReason: "STOP",
					},
				},
				UsageMetadata: struct {
					PromptTokenCount     int `json:"promptTokenCount"`
					CandidatesTokenCount int `json:"candidatesTokenCount"`
					TotalTokenCount      int `json:"totalTokenCount"`
				}{
					PromptTokenCount:     10,
					CandidatesTokenCount: 20,
					TotalTokenCount:      30,
				},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewGeminiProvider("test-api-key", server.URL)

		req := CompletionRequest{
			Prompt:       "Test prompt",
			SystemPrompt: "You are a helpful assistant",
			Model:        "gemini-2.0-flash",
			Temperature:  0.7,
			MaxTokens:    100,
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "This is a Gemini test response", resp.Text)
		assert.Equal(t, "gemini-2.0-flash", resp.Model)
		assert.Equal(t, 30, resp.TokensUsed)
		assert.Equal(t, "STOP", resp.FinishReason)
		assert.Greater(t, resp.ResponseTime, time.Duration(0))
	})

	t.Run("successful completion with structured output", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify system instruction contains schema
			var reqBody map[string]interface{}
			json.NewDecoder(r.Body).Decode(&reqBody)

			sysInstr, ok := reqBody["systemInstruction"].(map[string]interface{})
			assert.True(t, ok)
			parts := sysInstr["parts"].([]interface{})
			partText := parts[0].(map[string]interface{})["text"].(string)
			assert.Contains(t, partText, "Respond with valid JSON")

			structuredResponse := map[string]interface{}{
				"conclusion": "Gemini conclusion",
				"confidence": 0.88,
			}
			structuredJSON, _ := json.Marshal(structuredResponse)

			response := geminiResponse{
				Candidates: []geminiCandidate{
					{
						Content: geminiContent{
							Parts: []geminiPart{{Text: string(structuredJSON)}},
							Role:  "model",
						},
						FinishReason: "STOP",
					},
				},
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewGeminiProvider("test-api-key", server.URL)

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
			Model:          "gemini-2.5-pro",
			ResponseSchema: schema,
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, resp.StructuredData)

		data, ok := resp.StructuredData.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Gemini conclusion", data["conclusion"])
		assert.Equal(t, 0.88, data["confidence"])
	})

	t.Run("API error handling", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			response := map[string]interface{}{
				"error": map[string]interface{}{
					"code":    403,
					"message": "API key not valid",
					"status":  "PERMISSION_DENIED",
				},
			}
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewGeminiProvider("invalid-key", server.URL)

		req := CompletionRequest{
			Prompt: "Test",
			Model:  "gemini-2.0-flash",
		}

		ctx := context.Background()
		resp, err := provider.Complete(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "API key not valid")
	})

	t.Run("empty candidates", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			response := geminiResponse{Candidates: []geminiCandidate{}}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		}))
		defer server.Close()

		provider := NewGeminiProvider("test-key", server.URL)
		req := CompletionRequest{Prompt: "Test", Model: "gemini-2.0-flash"}

		resp, err := provider.Complete(context.Background(), req)
		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "no candidates")
	})

	t.Run("context cancellation", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(2 * time.Second)
		}))
		defer server.Close()

		provider := NewGeminiProvider("test-key", server.URL)
		req := CompletionRequest{Prompt: "Test", Model: "gemini-2.0-flash"}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		resp, err := provider.Complete(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

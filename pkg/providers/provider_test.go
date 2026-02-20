package providers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCompletionRequest(t *testing.T) {
	t.Run("valid completion request", func(t *testing.T) {
		req := CompletionRequest{
			Prompt:       "Test prompt",
			SystemPrompt: "System instructions",
			Model:        "gpt-4",
			Temperature:  0.7,
			MaxTokens:    1000,
			Extra:        map[string]interface{}{"key": "value"},
		}

		assert.Equal(t, "Test prompt", req.Prompt)
		assert.Equal(t, "System instructions", req.SystemPrompt)
		assert.Equal(t, "gpt-4", req.Model)
		assert.Equal(t, 0.7, req.Temperature)
		assert.Equal(t, 1000, req.MaxTokens)
		assert.NotNil(t, req.Extra)
	})

	t.Run("request with response schema", func(t *testing.T) {
		schema := &ResponseSchema{
			Type:     "object",
			Required: []string{"conclusion", "confidence"},
			Properties: map[string]SchemaProperty{
				"conclusion": {
					Type:        "string",
					Description: "The final conclusion",
				},
				"confidence": {
					Type:        "number",
					Description: "Confidence level",
				},
			},
		}

		req := CompletionRequest{
			Prompt:         "Analyze this",
			Model:          "gpt-4",
			ResponseSchema: schema,
		}

		assert.NotNil(t, req.ResponseSchema)
		assert.Equal(t, "object", req.ResponseSchema.Type)
		assert.Len(t, req.ResponseSchema.Required, 2)
		assert.Contains(t, req.ResponseSchema.Properties, "conclusion")
	})
}

func TestCompletionResponse(t *testing.T) {
	t.Run("successful completion response", func(t *testing.T) {
		resp := CompletionResponse{
			Text:          "This is the response",
			Model:         "gpt-4-turbo",
			TokensUsed:    250,
			FinishReason:  "stop",
			ResponseTime:  2 * time.Second,
			Metadata:      map[string]interface{}{"usage": "standard"},
		}

		assert.Equal(t, "This is the response", resp.Text)
		assert.Equal(t, "gpt-4-turbo", resp.Model)
		assert.Equal(t, 250, resp.TokensUsed)
		assert.Equal(t, "stop", resp.FinishReason)
		assert.Equal(t, 2*time.Second, resp.ResponseTime)
		assert.NotNil(t, resp.Metadata)
	})

	t.Run("response with structured data", func(t *testing.T) {
		structuredData := map[string]interface{}{
			"conclusion": "Test conclusion",
			"confidence": 0.95,
		}

		resp := CompletionResponse{
			Text:           `{"conclusion":"Test conclusion","confidence":0.95}`,
			Model:          "gpt-4",
			TokensUsed:     150,
			FinishReason:   "stop",
			ResponseTime:   1 * time.Second,
			StructuredData: structuredData,
		}

		assert.NotNil(t, resp.StructuredData)
		data, ok := resp.StructuredData.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Test conclusion", data["conclusion"])
		assert.Equal(t, 0.95, data["confidence"])
	})
}

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "plain JSON",
			input:    `{"conclusion":"test","confidence":0.9}`,
			expected: `{"conclusion":"test","confidence":0.9}`,
		},
		{
			name:     "json code fence",
			input:    "```json\n{\"conclusion\":\"test\"}\n```",
			expected: `{"conclusion":"test"}`,
		},
		{
			name:     "plain code fence",
			input:    "```\n{\"key\":\"value\"}\n```",
			expected: `{"key":"value"}`,
		},
		{
			name:     "with leading/trailing whitespace",
			input:    "  ```json\n{\"a\":1}\n```  ",
			expected: `{"a":1}`,
		},
		{
			name:     "multiline JSON in fence",
			input:    "```json\n{\n  \"conclusion\": \"walk\",\n  \"confidence\": 0.95\n}\n```",
			expected: "{\n  \"conclusion\": \"walk\",\n  \"confidence\": 0.95\n}",
		},
		{
			name:     "no fences needed",
			input:    `  {"already":"json"}  `,
			expected: `{"already":"json"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractJSON(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestResponseSchema(t *testing.T) {
	t.Run("complete response schema", func(t *testing.T) {
		schema := ResponseSchema{
			Type:     "object",
			Required: []string{"field1", "field2"},
			Properties: map[string]SchemaProperty{
				"field1": {
					Type:        "string",
					Description: "First field",
				},
				"field2": {
					Type:        "number",
					Description: "Second field",
				},
			},
		}

		assert.Equal(t, "object", schema.Type)
		assert.Len(t, schema.Required, 2)
		assert.Len(t, schema.Properties, 2)
		assert.Contains(t, schema.Properties, "field1")
		assert.Contains(t, schema.Properties, "field2")
	})

	t.Run("schema property with enum", func(t *testing.T) {
		prop := SchemaProperty{
			Type:        "string",
			Description: "Status field",
			Enum:        []string{"active", "inactive", "pending"},
		}

		assert.Equal(t, "string", prop.Type)
		assert.Len(t, prop.Enum, 3)
		assert.Contains(t, prop.Enum, "active")
	})
}

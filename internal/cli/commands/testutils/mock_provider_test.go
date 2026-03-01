package testutils

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/pkg/providers"
)

func TestConfigurableMockProvider(t *testing.T) {
	t.Run("default mock provider", func(t *testing.T) {
		mock := NewMockProvider("test-provider")

		assert.Equal(t, "test-provider", mock.Name())
		assert.NotEmpty(t, mock.SupportedModels())

		ctx := context.Background()
		req := providers.CompletionRequest{
			Prompt: "test",
			Model:  "mock-model-1",
		}

		resp, err := mock.Complete(ctx, req)
		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Contains(t, resp.Text, "test-provider")
		assert.Equal(t, "mock-model-1", resp.Model)
	})

	t.Run("custom response text", func(t *testing.T) {
		mock := NewMockProvider("test").WithResponseText("custom response")

		ctx := context.Background()
		req := providers.CompletionRequest{Model: "test"}

		resp, err := mock.Complete(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, "custom response", resp.Text)
	})

	t.Run("error response", func(t *testing.T) {
		expectedErr := errors.New("mock error")
		mock := NewMockProvider("test").WithResponseError(expectedErr)

		ctx := context.Background()
		req := providers.CompletionRequest{Model: "test"}

		resp, err := mock.Complete(ctx, req)
		assert.Error(t, err)
		assert.Equal(t, expectedErr, err)
		assert.Nil(t, resp)
	})

	t.Run("structured response", func(t *testing.T) {
		data := map[string]interface{}{
			"conclusion": "yes",
			"confidence": 0.9,
		}

		mock := NewMockProvider("test").WithStructuredResponse(data)

		ctx := context.Background()
		req := providers.CompletionRequest{Model: "test"}

		resp, err := mock.Complete(ctx, req)
		require.NoError(t, err)
		assert.NotNil(t, resp.StructuredData)
		assert.Contains(t, resp.Text, "conclusion")
		assert.Contains(t, resp.Text, "yes")
	})

	t.Run("validate config error", func(t *testing.T) {
		expectedErr := errors.New("validation failed")
		mock := NewMockProvider("test").WithValidateError(expectedErr)

		err := mock.ValidateConfig(map[string]interface{}{})
		assert.Error(t, err)
		assert.Equal(t, expectedErr, err)
	})

	t.Run("response delay", func(t *testing.T) {
		delay := 50 * time.Millisecond
		mock := NewMockProvider("test").WithResponseDelay(delay)

		ctx := context.Background()
		req := providers.CompletionRequest{Model: "test"}

		start := time.Now()
		resp, err := mock.Complete(ctx, req)
		elapsed := time.Since(start)

		require.NoError(t, err)
		assert.NotNil(t, resp)
		assert.GreaterOrEqual(t, elapsed, delay)
	})

	t.Run("context cancellation", func(t *testing.T) {
		mock := NewMockProvider("test").WithResponseDelay(1 * time.Second)

		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		req := providers.CompletionRequest{Model: "test"}

		resp, err := mock.Complete(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, context.DeadlineExceeded, err)
	})

	t.Run("custom models", func(t *testing.T) {
		models := []string{"model-a", "model-b"}
		mock := NewMockProvider("test").WithModels(models)

		assert.Equal(t, models, mock.SupportedModels())
	})
}

func TestNewStructuredMockProvider(t *testing.T) {
	t.Run("creates provider with structured consensus response", func(t *testing.T) {
		mock := NewStructuredMockProvider("agent1", "yes", 0.95)

		ctx := context.Background()
		req := providers.CompletionRequest{Model: "test"}

		resp, err := mock.Complete(ctx, req)
		require.NoError(t, err)

		assert.NotNil(t, resp.StructuredData)

		data, ok := resp.StructuredData.(map[string]interface{})
		require.True(t, ok)
		assert.Equal(t, "yes", data["conclusion"])
		assert.Equal(t, 0.95, data["confidence"])
		assert.NotNil(t, data["reasoning"])
	})
}

func TestMockProviderChaining(t *testing.T) {
	t.Run("method chaining works", func(t *testing.T) {
		mock := NewMockProvider("test").
			WithResponseText("chained response").
			WithResponseDelay(10 * time.Millisecond).
			WithModels([]string{"model-x"})

		assert.Equal(t, "test", mock.Name())
		assert.Equal(t, []string{"model-x"}, mock.SupportedModels())

		ctx := context.Background()
		req := providers.CompletionRequest{Model: "model-x"}

		resp, err := mock.Complete(ctx, req)
		require.NoError(t, err)
		assert.Equal(t, "chained response", resp.Text)
	})
}

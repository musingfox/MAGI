package providers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// MockProvider is a mock implementation of Provider for testing
type MockProvider struct {
	name            string
	supportedModels []string
}

func (m *MockProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	return &CompletionResponse{
		Text:         "Mock response",
		Model:        req.Model,
		TokensUsed:   100,
		FinishReason: "stop",
	}, nil
}

func (m *MockProvider) ValidateConfig(config map[string]interface{}) error {
	return nil
}

func (m *MockProvider) Name() string {
	return m.name
}

func (m *MockProvider) SupportedModels() []string {
	return m.supportedModels
}

func TestFactory(t *testing.T) {
	t.Run("register and get provider", func(t *testing.T) {
		factory := NewFactory()
		mockProvider := &MockProvider{
			name:            "mock",
			supportedModels: []string{"model-1", "model-2"},
		}

		err := factory.Register("mock", mockProvider)
		assert.NoError(t, err)

		provider, err := factory.Get("mock")
		assert.NoError(t, err)
		assert.NotNil(t, provider)
		assert.Equal(t, "mock", provider.Name())
	})

	t.Run("get non-existent provider", func(t *testing.T) {
		factory := NewFactory()
		provider, err := factory.Get("nonexistent")
		assert.Error(t, err)
		assert.Nil(t, provider)
	})

	t.Run("register duplicate provider", func(t *testing.T) {
		factory := NewFactory()
		mock1 := &MockProvider{name: "mock"}
		mock2 := &MockProvider{name: "mock"}

		err := factory.Register("mock", mock1)
		assert.NoError(t, err)

		err = factory.Register("mock", mock2)
		assert.Error(t, err)
	})

	t.Run("list all providers", func(t *testing.T) {
		factory := NewFactory()
		mock1 := &MockProvider{name: "provider1"}
		mock2 := &MockProvider{name: "provider2"}

		factory.Register("provider1", mock1)
		factory.Register("provider2", mock2)

		providers := factory.List()
		assert.Len(t, providers, 2)
		assert.Contains(t, providers, "provider1")
		assert.Contains(t, providers, "provider2")
	})

	t.Run("unregister provider", func(t *testing.T) {
		factory := NewFactory()
		mock := &MockProvider{name: "mock"}

		factory.Register("mock", mock)
		providers := factory.List()
		assert.Len(t, providers, 1)

		factory.Unregister("mock")
		providers = factory.List()
		assert.Len(t, providers, 0)

		_, err := factory.Get("mock")
		assert.Error(t, err)
	})

	t.Run("unregister non-existent provider", func(t *testing.T) {
		factory := NewFactory()
		// Should not panic
		factory.Unregister("nonexistent")
	})
}

func TestFactorySingleton(t *testing.T) {
	t.Run("global factory instance", func(t *testing.T) {
		factory1 := GetFactory()
		factory2 := GetFactory()
		assert.Equal(t, factory1, factory2, "should return the same instance")
	})
}

func TestFactoryConcurrency(t *testing.T) {
	t.Run("concurrent registration", func(t *testing.T) {
		factory := NewFactory()
		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func(index int) {
				mockProvider := &MockProvider{
					name: "mock",
				}
				factory.Register("mock", mockProvider)
				done <- true
			}(i)
		}

		for i := 0; i < 10; i++ {
			<-done
		}

		provider, err := factory.Get("mock")
		assert.NoError(t, err)
		assert.NotNil(t, provider)
	})

	t.Run("concurrent get", func(t *testing.T) {
		factory := NewFactory()
		mockProvider := &MockProvider{name: "mock"}
		factory.Register("mock", mockProvider)

		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func() {
				provider, err := factory.Get("mock")
				assert.NoError(t, err)
				assert.NotNil(t, provider)
				done <- true
			}()
		}

		for i := 0; i < 10; i++ {
			<-done
		}
	})
}

package core

import (
	"context"
	"errors"
	"magi/pkg/providers"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockProviderFactory for testing
type MockProviderFactory struct {
	providers map[string]providers.Provider
}

func NewMockProviderFactory() *MockProviderFactory {
	return &MockProviderFactory{
		providers: make(map[string]providers.Provider),
	}
}

func (f *MockProviderFactory) Register(name string, provider providers.Provider) {
	f.providers[name] = provider
}

func (f *MockProviderFactory) Get(name string) (providers.Provider, error) {
	provider, ok := f.providers[name]
	if !ok {
		return nil, ErrProviderNotFound
	}
	return provider, nil
}

// SpyProvider records requests for verification
type SpyProvider struct {
	name             string
	response         *providers.CompletionResponse
	ReceivedRequests []providers.CompletionRequest
	mu               sync.Mutex
}

func (s *SpyProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	s.mu.Lock()
	s.ReceivedRequests = append(s.ReceivedRequests, req)
	s.mu.Unlock()
	return s.response, nil
}
func (s *SpyProvider) ValidateConfig(config map[string]interface{}) error { return nil }
func (s *SpyProvider) Name() string                                       { return s.name }
func (s *SpyProvider) SupportedModels() []string                          { return []string{"spy-model"} }

// MockProvider for testing
type MockProvider struct {
	name      string
	response  *providers.CompletionResponse
	err       error
	delay     time.Duration
	callCount int
}

func (m *MockProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	m.callCount++

	if m.delay > 0 {
		select {
		case <-time.After(m.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	if m.err != nil {
		return nil, m.err
	}

	return m.response, nil
}

func (m *MockProvider) ValidateConfig(config map[string]interface{}) error {
	return nil
}

func (m *MockProvider) Name() string {
	return m.name
}

func (m *MockProvider) SupportedModels() []string {
	return []string{"mock-model"}
}

func TestNewAgentPool(t *testing.T) {
	t.Run("create pool with agents", func(t *testing.T) {
		factory := NewMockProviderFactory()
		factory.Register("mock", &MockProvider{name: "mock"})

		agents := []AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "mock-model"},
			{Name: "agent2", Provider: "mock", Model: "mock-model"},
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		assert.NotNil(t, pool)
	})
}

func TestAgentPoolExecuteParallel(t *testing.T) {
	t.Run("successful parallel execution", func(t *testing.T) {
		factory := NewMockProviderFactory()

		mockProvider := &MockProvider{
			name: "mock",
			response: &providers.CompletionResponse{
				Text:       "Test response",
				Model:      "mock-model",
				TokensUsed: 100,
			},
		}
		factory.Register("mock", mockProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "mock-model", SystemPrompt: "System 1"},
			{Name: "agent2", Provider: "mock", Model: "mock-model", SystemPrompt: "System 2"},
			{Name: "agent3", Provider: "mock", Model: "mock-model", SystemPrompt: "System 3"},
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallel(ctx, "Test topic")

		require.NoError(t, err)
		assert.Len(t, responses, 3)

		// Verify all agents responded
		agentNames := make(map[string]bool)
		for _, resp := range responses {
			agentNames[resp.AgentName] = true
			assert.Equal(t, "Test response", resp.ResponseText)
			assert.Equal(t, 100, resp.TokensUsed)
			assert.Empty(t, resp.Error)
		}
		assert.Len(t, agentNames, 3)
		assert.Equal(t, 3, mockProvider.callCount)
	})

	t.Run("partial success - some agents fail", func(t *testing.T) {
		factory := NewMockProviderFactory()

		successProvider := &MockProvider{
			name: "success",
			response: &providers.CompletionResponse{
				Text:       "Success response",
				TokensUsed: 50,
			},
		}

		failProvider := &MockProvider{
			name: "fail",
			err:  errors.New("provider error"),
		}

		factory.Register("success", successProvider)
		factory.Register("fail", failProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "success", Model: "model1"},
			{Name: "agent2", Provider: "fail", Model: "model2"},
			{Name: "agent3", Provider: "success", Model: "model3"},
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallel(ctx, "Test topic")

		require.NoError(t, err)
		assert.Len(t, responses, 2) // Only 2 successful responses

		for _, resp := range responses {
			assert.Equal(t, "Success response", resp.ResponseText)
			assert.Empty(t, resp.Error)
		}
	})

	t.Run("all agents fail", func(t *testing.T) {
		factory := NewMockProviderFactory()

		failProvider := &MockProvider{
			name: "fail",
			err:  errors.New("provider error"),
		}
		factory.Register("fail", failProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "fail", Model: "model1"},
			{Name: "agent2", Provider: "fail", Model: "model2"},
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallel(ctx, "Test topic")

		assert.Error(t, err)
		assert.Equal(t, ErrAllAgentsFailed, err)
		assert.Nil(t, responses)
	})

	t.Run("context cancellation", func(t *testing.T) {
		factory := NewMockProviderFactory()

		slowProvider := &MockProvider{
			name:  "slow",
			delay: 2 * time.Second,
			response: &providers.CompletionResponse{
				Text: "Slow response",
			},
		}
		factory.Register("slow", slowProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "slow", Model: "model1"},
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		responses, err := pool.ExecuteParallel(ctx, "Test topic")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "context")
		assert.Nil(t, responses)
	})

	t.Run("agent timeout", func(t *testing.T) {
		factory := NewMockProviderFactory()

		slowProvider := &MockProvider{
			name:  "slow",
			delay: 2 * time.Second,
			response: &providers.CompletionResponse{
				Text: "Response",
			},
		}
		factory.Register("slow", slowProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "slow", Model: "model1"},
		}

		// Very short timeout
		pool := NewAgentPool(agents, factory, 100*time.Millisecond)
		ctx := context.Background()

		responses, err := pool.ExecuteParallel(ctx, "Test topic")

		assert.Error(t, err)
		assert.Equal(t, ErrAllAgentsFailed, err)
		assert.Nil(t, responses)
	})

	t.Run("provider not found", func(t *testing.T) {
		factory := NewMockProviderFactory()
		// Don't register the provider

		agents := []AgentConfig{
			{Name: "agent1", Provider: "nonexistent", Model: "model1"},
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallel(ctx, "Test topic")

		assert.Error(t, err)
		assert.Equal(t, ErrAllAgentsFailed, err)
		assert.Nil(t, responses)
	})

	t.Run("structured output", func(t *testing.T) {
		factory := NewMockProviderFactory()

		structuredData := map[string]interface{}{
			"conclusion": "Test conclusion",
			"confidence": 0.95,
		}

		mockProvider := &MockProvider{
			name: "mock",
			response: &providers.CompletionResponse{
				Text:           `{"conclusion":"Test conclusion","confidence":0.95}`,
				StructuredData: structuredData,
			},
		}
		factory.Register("mock", mockProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "model1"},
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallel(ctx, "Test topic")

		require.NoError(t, err)
		assert.Len(t, responses, 1)
		assert.NotNil(t, responses[0].StructuredData)
	})
}

func TestAgentPool_PassesResponseSchemaToProvider(t *testing.T) {
	schema := &providers.ResponseSchema{
		Type:     "object",
		Required: []string{"conclusion", "confidence"},
		Properties: map[string]providers.SchemaProperty{
			"conclusion": {Type: "string"},
			"confidence": {Type: "number"},
		},
	}

	spy := &SpyProvider{
		name: "spy",
		response: &providers.CompletionResponse{
			Text:       `{"conclusion":"test","confidence":0.9}`,
			Model:      "spy-model",
			TokensUsed: 10,
			StructuredData: map[string]interface{}{
				"conclusion": "test",
				"confidence": 0.9,
			},
		},
	}

	factory := NewMockProviderFactory()
	factory.Register("spy", spy)

	agents := []AgentConfig{
		{
			Name:           "agent1",
			Provider:       "spy",
			Model:          "spy-model",
			SystemPrompt:   "Test prompt",
			ResponseSchema: schema,
		},
	}

	pool := NewAgentPool(agents, factory, 10*time.Second)
	_, err := pool.ExecuteParallel(context.Background(), "Test topic")

	require.NoError(t, err)
	require.Len(t, spy.ReceivedRequests, 1)

	// Verify the provider received the ResponseSchema
	assert.NotNil(t, spy.ReceivedRequests[0].ResponseSchema, "ResponseSchema must be passed to provider")
	assert.Equal(t, "object", spy.ReceivedRequests[0].ResponseSchema.Type)
	assert.Contains(t, spy.ReceivedRequests[0].ResponseSchema.Required, "conclusion")
}

func TestAgentPool_NilSchemaPassedThrough(t *testing.T) {
	spy := &SpyProvider{
		name: "spy",
		response: &providers.CompletionResponse{
			Text:       "plain text",
			Model:      "spy-model",
			TokensUsed: 10,
		},
	}

	factory := NewMockProviderFactory()
	factory.Register("spy", spy)

	agents := []AgentConfig{
		{
			Name:           "agent1",
			Provider:       "spy",
			Model:          "spy-model",
			ResponseSchema: nil, // No schema
		},
	}

	pool := NewAgentPool(agents, factory, 10*time.Second)
	responses, err := pool.ExecuteParallel(context.Background(), "Test topic")

	require.NoError(t, err)
	require.Len(t, spy.ReceivedRequests, 1)
	assert.Nil(t, spy.ReceivedRequests[0].ResponseSchema)
	assert.Nil(t, responses[0].StructuredData)
}

func TestAgentPoolConcurrency(t *testing.T) {
	t.Run("verify parallel execution", func(t *testing.T) {
		factory := NewMockProviderFactory()

		// Each agent takes 100ms, but parallel execution should be faster
		mockProvider := &MockProvider{
			name:  "mock",
			delay: 100 * time.Millisecond,
			response: &providers.CompletionResponse{
				Text: "Response",
			},
		}
		factory.Register("mock", mockProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "model1"},
			{Name: "agent2", Provider: "mock", Model: "model2"},
			{Name: "agent3", Provider: "mock", Model: "model3"},
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		start := time.Now()
		responses, err := pool.ExecuteParallel(ctx, "Test topic")
		duration := time.Since(start)

		require.NoError(t, err)
		assert.Len(t, responses, 3)

		// Should complete in ~100ms (parallel), not 300ms (sequential)
		assert.Less(t, duration, 200*time.Millisecond, "execution should be parallel")
	})
}

func TestAgentPoolExecuteParallelWithContextMap(t *testing.T) {
	t.Run("successful execution with per-agent context", func(t *testing.T) {
		factory := NewMockProviderFactory()

		spy := &SpyProvider{
			name: "spy",
			response: &providers.CompletionResponse{
				Text:       "Response",
				TokensUsed: 50,
			},
		}
		factory.Register("spy", spy)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "spy", Model: "model1"},
			{Name: "agent2", Provider: "spy", Model: "model2"},
			{Name: "agent3", Provider: "spy", Model: "model3"},
		}

		contextMap := map[string]string{
			"agent1": "Context for agent 1 with specific focus on topic A",
			"agent2": "Context for agent 2 with specific focus on topic B",
			"agent3": "Context for agent 3 with specific focus on topic C",
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallelWithContextMap(ctx, contextMap)

		require.NoError(t, err)
		assert.Len(t, responses, 3)

		// Verify all agents received their specific context
		require.Len(t, spy.ReceivedRequests, 3)

		promptsReceived := make(map[string]bool)
		for _, req := range spy.ReceivedRequests {
			promptsReceived[req.Prompt] = true
		}

		// Each unique prompt should have been sent
		assert.Contains(t, promptsReceived, "Context for agent 1 with specific focus on topic A")
		assert.Contains(t, promptsReceived, "Context for agent 2 with specific focus on topic B")
		assert.Contains(t, promptsReceived, "Context for agent 3 with specific focus on topic C")
		assert.Len(t, promptsReceived, 3)
	})

	t.Run("missing context for agent returns error", func(t *testing.T) {
		factory := NewMockProviderFactory()

		mockProvider := &MockProvider{
			name: "mock",
			response: &providers.CompletionResponse{
				Text: "Response",
			},
		}
		factory.Register("mock", mockProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "mock", Model: "model1"},
			{Name: "agent2", Provider: "mock", Model: "model2"},
		}

		// Missing agent2 context
		contextMap := map[string]string{
			"agent1": "Context for agent 1",
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallelWithContextMap(ctx, contextMap)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "missing context for agent")
		assert.Nil(t, responses)
	})

	t.Run("partial success with context map", func(t *testing.T) {
		factory := NewMockProviderFactory()

		successProvider := &MockProvider{
			name: "success",
			response: &providers.CompletionResponse{
				Text: "Success",
			},
		}

		failProvider := &MockProvider{
			name: "fail",
			err:  errors.New("provider error"),
		}

		factory.Register("success", successProvider)
		factory.Register("fail", failProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "success", Model: "model1"},
			{Name: "agent2", Provider: "fail", Model: "model2"},
		}

		contextMap := map[string]string{
			"agent1": "Context for agent 1",
			"agent2": "Context for agent 2",
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallelWithContextMap(ctx, contextMap)

		require.NoError(t, err)
		assert.Len(t, responses, 1) // Only agent1 succeeded
		assert.Equal(t, "agent1", responses[0].AgentName)
	})

	t.Run("all agents fail with context map", func(t *testing.T) {
		factory := NewMockProviderFactory()

		failProvider := &MockProvider{
			name: "fail",
			err:  errors.New("provider error"),
		}
		factory.Register("fail", failProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "fail", Model: "model1"},
		}

		contextMap := map[string]string{
			"agent1": "Context for agent 1",
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)
		ctx := context.Background()

		responses, err := pool.ExecuteParallelWithContextMap(ctx, contextMap)

		assert.Error(t, err)
		assert.Equal(t, ErrAllAgentsFailed, err)
		assert.Nil(t, responses)
	})

	t.Run("context cancellation with context map", func(t *testing.T) {
		factory := NewMockProviderFactory()

		slowProvider := &MockProvider{
			name:  "slow",
			delay: 2 * time.Second,
			response: &providers.CompletionResponse{
				Text: "Response",
			},
		}
		factory.Register("slow", slowProvider)

		agents := []AgentConfig{
			{Name: "agent1", Provider: "slow", Model: "model1"},
		}

		contextMap := map[string]string{
			"agent1": "Context for agent 1",
		}

		pool := NewAgentPool(agents, factory, 30*time.Second)

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		responses, err := pool.ExecuteParallelWithContextMap(ctx, contextMap)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "context")
		assert.Nil(t, responses)
	})
}

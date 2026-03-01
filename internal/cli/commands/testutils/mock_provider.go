package testutils

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"magi/pkg/providers"
)

// ConfigurableMockProvider is a mock provider that can be configured for different test scenarios
type ConfigurableMockProvider struct {
	name            string
	supportedModels []string
	responseText    string
	responseError   error
	responseDelay   time.Duration
	structuredData  interface{}
	validateError   error
}

// NewMockProvider creates a new mock provider with sensible defaults
func NewMockProvider(name string) *ConfigurableMockProvider {
	return &ConfigurableMockProvider{
		name:            name,
		supportedModels: []string{"mock-model-1", "mock-model-2"},
		responseText:    "Mock response from " + name,
		responseDelay:   10 * time.Millisecond,
	}
}

// WithResponseText sets the response text
func (m *ConfigurableMockProvider) WithResponseText(text string) *ConfigurableMockProvider {
	m.responseText = text
	return m
}

// WithResponseError makes the provider return an error
func (m *ConfigurableMockProvider) WithResponseError(err error) *ConfigurableMockProvider {
	m.responseError = err
	return m
}

// WithResponseDelay sets the simulated response delay
func (m *ConfigurableMockProvider) WithResponseDelay(delay time.Duration) *ConfigurableMockProvider {
	m.responseDelay = delay
	return m
}

// WithStructuredResponse sets a structured JSON response
func (m *ConfigurableMockProvider) WithStructuredResponse(data interface{}) *ConfigurableMockProvider {
	m.structuredData = data
	return m
}

// WithValidateError makes ValidateConfig return an error
func (m *ConfigurableMockProvider) WithValidateError(err error) *ConfigurableMockProvider {
	m.validateError = err
	return m
}

// WithModels sets the supported models
func (m *ConfigurableMockProvider) WithModels(models []string) *ConfigurableMockProvider {
	m.supportedModels = models
	return m
}

// Complete implements the Provider interface
func (m *ConfigurableMockProvider) Complete(ctx context.Context, req providers.CompletionRequest) (*providers.CompletionResponse, error) {
	// Simulate response delay
	if m.responseDelay > 0 {
		select {
		case <-time.After(m.responseDelay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	// Return configured error if set
	if m.responseError != nil {
		return nil, m.responseError
	}

	resp := &providers.CompletionResponse{
		Model:        req.Model,
		TokensUsed:   50,
		FinishReason: "stop",
		ResponseTime: m.responseDelay,
	}

	// If structured response is configured, use it
	if m.structuredData != nil {
		jsonBytes, err := json.Marshal(m.structuredData)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal structured data: %w", err)
		}
		resp.Text = string(jsonBytes)
		resp.StructuredData = m.structuredData
	} else {
		resp.Text = m.responseText
	}

	return resp, nil
}

// ValidateConfig implements the Provider interface
func (m *ConfigurableMockProvider) ValidateConfig(config map[string]interface{}) error {
	return m.validateError
}

// Name implements the Provider interface
func (m *ConfigurableMockProvider) Name() string {
	return m.name
}

// SupportedModels implements the Provider interface
func (m *ConfigurableMockProvider) SupportedModels() []string {
	return m.supportedModels
}

// NewStructuredMockProvider creates a mock provider that returns structured consensus responses
func NewStructuredMockProvider(name, conclusion string, confidence float64) *ConfigurableMockProvider {
	data := map[string]interface{}{
		"conclusion": conclusion,
		"confidence": confidence,
		"reasoning":  []string{"Mock reasoning"},
		"concerns":   []string{},
	}

	return NewMockProvider(name).WithStructuredResponse(data)
}

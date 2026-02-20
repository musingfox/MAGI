package core

import (
	"errors"
	"fmt"
)

// Predefined errors
var (
	// Configuration errors
	ErrInvalidConfig      = errors.New("invalid configuration")
	ErrInvalidAgentConfig = errors.New("invalid agent configuration")
	ErrProviderNotFound   = errors.New("provider not found")

	// Execution errors
	ErrAgentTimeout       = errors.New("agent execution timeout")
	ErrInsufficientAgents = errors.New("insufficient valid agent responses")
	ErrAllAgentsFailed    = errors.New("all agents failed")
	ErrConsensusTimeout   = errors.New("consensus detection timeout")
	ErrMissingContext     = errors.New("missing context for agent")
)

// ProviderError represents a provider-specific error
type ProviderError struct {
	Provider string
	Cause    error
}

func (e *ProviderError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("provider error [%s]: %v", e.Provider, e.Cause)
	}
	return fmt.Sprintf("provider error [%s]", e.Provider)
}

func (e *ProviderError) Unwrap() error {
	return e.Cause
}

// NewProviderError creates a new provider error
func NewProviderError(provider string, cause error) *ProviderError {
	return &ProviderError{
		Provider: provider,
		Cause:    cause,
	}
}

// AgentError represents an agent-specific error
type AgentError struct {
	AgentName string
	Cause     error
}

func (e *AgentError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("agent error [%s]: %v", e.AgentName, e.Cause)
	}
	return fmt.Sprintf("agent error [%s]", e.AgentName)
}

func (e *AgentError) Unwrap() error {
	return e.Cause
}

// NewAgentError creates a new agent error
func NewAgentError(agentName string, cause error) *AgentError {
	return &AgentError{
		AgentName: agentName,
		Cause:     cause,
	}
}

// ValidationError represents a configuration validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error [%s]: %s", e.Field, e.Message)
	}
	return fmt.Sprintf("validation error: %s", e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

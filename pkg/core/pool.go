package core

import (
	"context"
	"magi/pkg/logger"
	"magi/pkg/providers"
	"time"

	"go.uber.org/zap"
)

// ProviderFactory interface for getting providers
type ProviderFactory interface {
	Get(name string) (providers.Provider, error)
}

// AgentPool manages parallel execution of agents
type AgentPool struct {
	agents         []AgentConfig
	factory        ProviderFactory
	defaultTimeout time.Duration
}

// NewAgentPool creates a new agent pool
func NewAgentPool(agents []AgentConfig, factory ProviderFactory, defaultTimeout time.Duration) *AgentPool {
	return &AgentPool{
		agents:         agents,
		factory:        factory,
		defaultTimeout: defaultTimeout,
	}
}

// ExecuteParallel executes all agents in parallel and collects responses
func (p *AgentPool) ExecuteParallel(ctx context.Context, topic string) ([]AgentResponse, error) {
	// Phase 1: Create channels
	responseChan := make(chan AgentResponse, len(p.agents))
	errorChan := make(chan error, len(p.agents))

	// Phase 2: Launch goroutines for each agent
	for _, agent := range p.agents {
		go func(agent AgentConfig) {
			// Create timeout context
			timeout := p.defaultTimeout
			if timeout == 0 {
				timeout = 60 * time.Second
			}

			agentCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			startTime := time.Now()

			// Get provider
			provider, err := p.factory.Get(agent.Provider)
			if err != nil {
				logger.Error("Provider not found",
					zap.String("agent_name", agent.Name),
					zap.String("provider", agent.Provider),
					zap.Error(err),
				)
				errorChan <- NewProviderError(agent.Provider, err)
				return
			}

			// Build completion request
			req := providers.CompletionRequest{
				Prompt:         topic,
				SystemPrompt:   agent.SystemPrompt,
				Model:          agent.Model,
				Temperature:    agent.Temperature,
				MaxTokens:      0, // Use provider default
				ResponseSchema: agent.ResponseSchema,
			}

			// Call provider
			resp, err := provider.Complete(agentCtx, req)
			if err != nil {
				logger.Error("Agent execution failed",
					zap.String("agent_name", agent.Name),
					zap.String("provider", agent.Provider),
					zap.Error(err),
				)
				errorChan <- NewAgentError(agent.Name, err)
				return
			}

			// Build agent response
			agentResp := AgentResponse{
				AgentName:      agent.Name,
				Provider:       agent.Provider,
				Model:          agent.Model,
				ResponseText:   resp.Text,
				Timestamp:      time.Now(),
				ExecutionTime:  time.Since(startTime),
				TokensUsed:     resp.TokensUsed,
				Error:          "",
				StructuredData: convertToAgentStructuredResponse(resp.StructuredData),
			}

			logger.Info("Agent completed successfully",
				zap.String("agent_name", agent.Name),
				zap.Duration("execution_time", agentResp.ExecutionTime),
				zap.Int("tokens_used", agentResp.TokensUsed),
			)

			responseChan <- agentResp
		}(agent)
	}

	// Phase 3: Collect responses with timeout
	responses := []AgentResponse{}
	errors := []error{}

	for i := 0; i < len(p.agents); i++ {
		select {
		case resp := <-responseChan:
			responses = append(responses, resp)
		case err := <-errorChan:
			errors = append(errors, err)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	// Phase 4: Return results (allow partial success)
	if len(responses) == 0 {
		return nil, ErrAllAgentsFailed
	}

	if len(errors) > 0 {
		logger.Warn("Some agents failed",
			zap.Int("failed_count", len(errors)),
			zap.Int("success_count", len(responses)),
		)
	}

	return responses, nil
}

// ExecuteParallelWithContextMap executes agents with per-agent context
// Each agent receives its own prompt from contextMap[agent.Name]
func (p *AgentPool) ExecuteParallelWithContextMap(ctx context.Context, contextMap map[string]string) ([]AgentResponse, error) {
	// Validate all agents have context
	for _, agent := range p.agents {
		if _, ok := contextMap[agent.Name]; !ok {
			return nil, NewAgentError(agent.Name, ErrMissingContext)
		}
	}

	// Same structure as ExecuteParallel, but use contextMap[agent.Name] as prompt
	responseChan := make(chan AgentResponse, len(p.agents))
	errorChan := make(chan error, len(p.agents))

	for _, agent := range p.agents {
		go func(agent AgentConfig) {
			timeout := p.defaultTimeout
			if timeout == 0 {
				timeout = 60 * time.Second
			}

			agentCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			startTime := time.Now()

			provider, err := p.factory.Get(agent.Provider)
			if err != nil {
				logger.Error("Provider not found",
					zap.String("agent_name", agent.Name),
					zap.String("provider", agent.Provider),
					zap.Error(err),
				)
				errorChan <- NewProviderError(agent.Provider, err)
				return
			}

			// KEY DIFFERENCE: use per-agent context
			prompt := contextMap[agent.Name]

			req := providers.CompletionRequest{
				Prompt:         prompt,
				SystemPrompt:   agent.SystemPrompt,
				Model:          agent.Model,
				Temperature:    agent.Temperature,
				MaxTokens:      0,
				ResponseSchema: agent.ResponseSchema,
			}

			resp, err := provider.Complete(agentCtx, req)
			if err != nil {
				logger.Error("Agent execution failed",
					zap.String("agent_name", agent.Name),
					zap.String("provider", agent.Provider),
					zap.Error(err),
				)
				errorChan <- NewAgentError(agent.Name, err)
				return
			}

			agentResp := AgentResponse{
				AgentName:      agent.Name,
				Provider:       agent.Provider,
				Model:          agent.Model,
				ResponseText:   resp.Text,
				Timestamp:      time.Now(),
				ExecutionTime:  time.Since(startTime),
				TokensUsed:     resp.TokensUsed,
				StructuredData: convertToAgentStructuredResponse(resp.StructuredData),
			}

			logger.Info("Agent completed successfully",
				zap.String("agent_name", agent.Name),
				zap.Duration("execution_time", agentResp.ExecutionTime),
				zap.Int("tokens_used", agentResp.TokensUsed),
			)

			responseChan <- agentResp
		}(agent)
	}

	// Collect responses (same as ExecuteParallel)
	responses := []AgentResponse{}
	errors := []error{}

	for i := 0; i < len(p.agents); i++ {
		select {
		case resp := <-responseChan:
			responses = append(responses, resp)
		case err := <-errorChan:
			errors = append(errors, err)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	if len(responses) == 0 {
		return nil, ErrAllAgentsFailed
	}

	if len(errors) > 0 {
		logger.Warn("Some agents failed (context map execution)",
			zap.Int("failed_count", len(errors)),
			zap.Int("success_count", len(responses)),
		)
	}

	return responses, nil
}

// convertToAgentStructuredResponse converts provider structured data to AgentStructuredResponse
func convertToAgentStructuredResponse(data interface{}) *AgentStructuredResponse {
	if data == nil {
		return nil
	}

	// Try to convert from map
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil
	}

	resp := &AgentStructuredResponse{}

	if conclusion, ok := dataMap["conclusion"].(string); ok {
		resp.Conclusion = conclusion
	}

	if confidence, ok := dataMap["confidence"].(float64); ok {
		resp.Confidence = confidence
	}

	if reasoning, ok := dataMap["reasoning"].([]interface{}); ok {
		resp.Reasoning = make([]string, 0, len(reasoning))
		for _, r := range reasoning {
			if str, ok := r.(string); ok {
				resp.Reasoning = append(resp.Reasoning, str)
			}
		}
	}

	if concerns, ok := dataMap["concerns"].([]interface{}); ok {
		resp.Concerns = make([]string, 0, len(concerns))
		for _, c := range concerns {
			if str, ok := c.(string); ok {
				resp.Concerns = append(resp.Concerns, str)
			}
		}
	}

	if alternatives, ok := dataMap["alternatives"].([]interface{}); ok {
		resp.Alternatives = make([]string, 0, len(alternatives))
		for _, a := range alternatives {
			if str, ok := a.(string); ok {
				resp.Alternatives = append(resp.Alternatives, str)
			}
		}
	}

	if metadata, ok := dataMap["metadata"].(map[string]interface{}); ok {
		resp.Metadata = metadata
	}

	return resp
}

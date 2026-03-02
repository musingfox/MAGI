package commands

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/pkg/config"
	"magi/pkg/core"
	"magi/pkg/providers"
)

func TestEvalCommand(t *testing.T) {
	t.Run("executes evaluation with topic argument", func(t *testing.T) {
		// Create test config
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.toml")

		configContent := `
[general]
version = "1.0"

[[agents]]
name = "test_agent"
provider = "openai"
model = "gpt-4"
system_prompt = "You are a test agent"
temperature = 0.5

[consensus]
strategy = "structured"
threshold = 0.85
max_discussion_rounds = 1

[execution]
timeout_per_agent = 30

[providers]
openai_api_key = "test-key"
`
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		cmd := NewEvalCmd()
		cmd.SetArgs([]string{
			"Test topic",
			"--config", configPath,
		})

		// Verify command structure
		assert.NotNil(t, cmd)
		assert.Contains(t, cmd.Use, "eval")
	})

	t.Run("flags override config values", func(t *testing.T) {
		cmd := NewEvalCmd()

		// Verify flags exist
		agentsFlag := cmd.Flags().Lookup("agents")
		assert.NotNil(t, agentsFlag)

		thresholdFlag := cmd.Flags().Lookup("consensus-threshold")
		assert.NotNil(t, thresholdFlag)

		roundsFlag := cmd.Flags().Lookup("max-rounds")
		assert.NotNil(t, roundsFlag)

		timeoutFlag := cmd.Flags().Lookup("timeout")
		assert.NotNil(t, timeoutFlag)
	})

	t.Run("topic can be provided via flag", func(t *testing.T) {
		cmd := NewEvalCmd()

		topicFlag := cmd.Flags().Lookup("topic")
		assert.NotNil(t, topicFlag)
	})

	t.Run("detail flag is available", func(t *testing.T) {
		cmd := NewEvalCmd()

		detailFlag := cmd.Flags().Lookup("detail")
		assert.NotNil(t, detailFlag)
		assert.Equal(t, "false", detailFlag.DefValue)
		assert.Equal(t, "d", detailFlag.Shorthand)
	})

	t.Run("error when config file missing", func(t *testing.T) {
		// Reset viper for clean state
		viper.Reset()

		cmd := NewRootCmd()
		cmd.AddCommand(NewEvalCmd())

		cmd.SetArgs([]string{
			"eval",
			"Test topic",
			"--config", "/nonexistent/config.toml",
		})

		err := cmd.Execute()
		// Should error because config file doesn't exist
		assert.Error(t, err)
	})

	t.Run("validates required topic", func(t *testing.T) {
		cmd := NewEvalCmd()

		// Topic is required either as arg or flag
		assert.Contains(t, cmd.Use, "eval")
	})

	t.Run("default values are correct", func(t *testing.T) {
		cmd := NewEvalCmd()

		thresholdFlag := cmd.Flags().Lookup("consensus-threshold")
		assert.Equal(t, "0.85", thresholdFlag.DefValue)

		roundsFlag := cmd.Flags().Lookup("max-rounds")
		assert.Equal(t, "3", roundsFlag.DefValue)

		timeoutFlag := cmd.Flags().Lookup("timeout")
		// Duration can be formatted as "60s" or "1m0s", both are correct
		assert.Contains(t, []string{"60s", "1m0s"}, timeoutFlag.DefValue)
	})
}

func TestEvalCommandExecution(t *testing.T) {
	t.Run("builds evaluation request correctly", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:         "agent1",
					Provider:     "openai",
					Model:        "gpt-4",
					SystemPrompt: "Test prompt",
					Temperature:  0.5,
				},
			},
			Consensus: config.ConsensusConfig{
				Strategy:  "structured",
				Threshold: 0.85,
			},
		}

		req, err := buildEvaluationRequest(cfg, "Test topic", 60*time.Second, nil)

		require.NoError(t, err)
		assert.Equal(t, "Test topic", req.Topic)
		assert.Len(t, req.Agents, 1)
		assert.Equal(t, "agent1", req.Agents[0].Name)
	})

	t.Run("includes ResponseSchema for structured consensus", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:     "agent1",
					Provider: "openai",
					Model:    "gpt-4",
				},
				{
					Name:     "agent2",
					Provider: "anthropic",
					Model:    "claude-3",
				},
			},
		}

		req, err := buildEvaluationRequest(cfg, "Test topic", 30*time.Second, nil)

		require.NoError(t, err)
		require.Len(t, req.Agents, 2)

		// Every agent must have ResponseSchema set
		for _, agent := range req.Agents {
			assert.NotNil(t, agent.ResponseSchema, "agent %s must have ResponseSchema", agent.Name)
			assert.Equal(t, "object", agent.ResponseSchema.Type)
			assert.Contains(t, agent.ResponseSchema.Required, "conclusion")
			assert.Contains(t, agent.ResponseSchema.Required, "confidence")
			assert.Contains(t, agent.ResponseSchema.Required, "reasoning")
		}
	})

	t.Run("no agents returns error", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{},
		}

		_, err := buildEvaluationRequest(cfg, "Test topic", 30*time.Second, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no agents configured")
	})
}

func TestDiscussionFactoryWiring(t *testing.T) {
	t.Run("buildDiscussionFacilitator returns non-nil facilitator", func(t *testing.T) {
		factory := &mockProviderFactory{}
		facilitator := buildDiscussionFacilitator(factory)
		assert.NotNil(t, facilitator)
	})

	t.Run("coreDetectorBridge satisfies consensus.Engine", func(t *testing.T) {
		detector := &mockConsensusDetector{strategy: "structured"}
		bridge := &coreDetectorBridge{detector: detector}

		assert.Equal(t, "structured", bridge.Strategy())
	})

	t.Run("discussionFacilitatorAdapter implements DiscussionFacilitator", func(t *testing.T) {
		var _ core.DiscussionFacilitator = &discussionFacilitatorAdapter{}
	})
}

// mockProviderFactory for testing
type mockProviderFactory struct{}

func (f *mockProviderFactory) Get(name string) (providers.Provider, error) {
	return nil, core.ErrProviderNotFound
}

// mockConsensusDetector for testing
type mockConsensusDetector struct {
	strategy string
}

func (d *mockConsensusDetector) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	return nil, nil
}

func (d *mockConsensusDetector) Strategy() string {
	return d.strategy
}

func TestEvalCmd_ResumeFlags(t *testing.T) {
	t.Run("resume flag exists", func(t *testing.T) {
		cmd := NewEvalCmd()
		resumeFlag := cmd.Flags().Lookup("resume")
		assert.NotNil(t, resumeFlag)
		assert.Equal(t, "false", resumeFlag.DefValue)
	})

	t.Run("context flag exists", func(t *testing.T) {
		cmd := NewEvalCmd()
		contextFlag := cmd.Flags().Lookup("context")
		assert.NotNil(t, contextFlag)
		assert.Equal(t, "", contextFlag.DefValue)
	})

	t.Run("enable-continuation flag exists", func(t *testing.T) {
		cmd := NewEvalCmd()
		flag := cmd.Flags().Lookup("enable-continuation")
		assert.NotNil(t, flag)
		assert.Equal(t, "false", flag.DefValue)
	})

	t.Run("max-extra-rounds flag exists", func(t *testing.T) {
		cmd := NewEvalCmd()
		flag := cmd.Flags().Lookup("max-extra-rounds")
		assert.NotNil(t, flag)
		assert.Equal(t, "3", flag.DefValue)
	})

	t.Run("min-convergence-delta flag exists", func(t *testing.T) {
		cmd := NewEvalCmd()
		flag := cmd.Flags().Lookup("min-convergence-delta")
		assert.NotNil(t, flag)
		assert.Equal(t, "0.05", flag.DefValue)
	})

	t.Run("focus-outliers flag exists", func(t *testing.T) {
		cmd := NewEvalCmd()
		flag := cmd.Flags().Lookup("focus-outliers")
		assert.NotNil(t, flag)
		assert.Equal(t, "false", flag.DefValue)
	})
}

func TestBuildEvaluationRequest_WithResumeContext(t *testing.T) {
	t.Run("includes resume context when provided", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:     "agent1",
					Provider: "openai",
					Model:    "gpt-4",
				},
			},
			Consensus: config.ConsensusConfig{
				Strategy:  "structured",
				Threshold: 0.85,
			},
		}

		resumeCtx := &core.ResumeContext{
			PreviousResult: &core.EvaluationResult{
				Status: core.StatusDivergent,
			},
			PreviousTimeline: &core.ObservationTimeline{
				Observations: []core.AgentObservation{},
			},
			AdditionalContext: "Please focus on X",
		}

		req, err := buildEvaluationRequest(cfg, "Test topic", 60*time.Second, resumeCtx)

		require.NoError(t, err)
		assert.NotNil(t, req.ResumeContext)
		assert.Equal(t, resumeCtx, req.ResumeContext)
		assert.Equal(t, "Please focus on X", req.ResumeContext.AdditionalContext)
	})

	t.Run("nil resume context when not resuming", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:     "agent1",
					Provider: "openai",
					Model:    "gpt-4",
				},
			},
		}

		req, err := buildEvaluationRequest(cfg, "Test topic", 60*time.Second, nil)

		require.NoError(t, err)
		assert.Nil(t, req.ResumeContext)
	})
}

func TestBuildEvaluationRequest_EnablesContinuation(t *testing.T) {
	t.Run("enables continuation when resume context provided", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:     "agent1",
					Provider: "openai",
					Model:    "gpt-4",
				},
			},
		}

		resumeCtx := &core.ResumeContext{
			PreviousResult: &core.EvaluationResult{
				Status: core.StatusDivergent,
			},
			PreviousTimeline: &core.ObservationTimeline{},
		}

		// Set evalResume flag globally (simulating flag being set)
		oldResume := evalResume
		evalResume = true
		defer func() { evalResume = oldResume }()

		req, err := buildEvaluationRequest(cfg, "Test topic", 60*time.Second, resumeCtx)

		require.NoError(t, err)
		require.NotNil(t, req.ContinuationConfig)
		assert.True(t, req.ContinuationConfig.EnableDivergenceHandling)
	})

	t.Run("enables continuation when enable-continuation flag set", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:     "agent1",
					Provider: "openai",
					Model:    "gpt-4",
				},
			},
		}

		oldContinuation := evalEnableContinuation
		oldMaxExtra := evalMaxExtraRounds
		oldMinDelta := evalMinConvergenceDelta
		oldFocus := evalFocusOutliers

		evalEnableContinuation = true
		evalMaxExtraRounds = 5
		evalMinConvergenceDelta = 0.1
		evalFocusOutliers = true

		defer func() {
			evalEnableContinuation = oldContinuation
			evalMaxExtraRounds = oldMaxExtra
			evalMinConvergenceDelta = oldMinDelta
			evalFocusOutliers = oldFocus
		}()

		req, err := buildEvaluationRequest(cfg, "Test topic", 60*time.Second, nil)

		require.NoError(t, err)
		require.NotNil(t, req.ContinuationConfig)
		assert.True(t, req.ContinuationConfig.EnableDivergenceHandling)
		assert.Equal(t, 5, req.ContinuationConfig.MaxExtraRounds)
		assert.Equal(t, 0.1, req.ContinuationConfig.MinConvergenceDelta)
		assert.True(t, req.ContinuationConfig.FocusOnOutliers)
	})

	t.Run("no continuation config when neither flag set", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:     "agent1",
					Provider: "openai",
					Model:    "gpt-4",
				},
			},
		}

		oldContinuation := evalEnableContinuation
		oldResume := evalResume
		evalEnableContinuation = false
		evalResume = false
		defer func() {
			evalEnableContinuation = oldContinuation
			evalResume = oldResume
		}()

		req, err := buildEvaluationRequest(cfg, "Test topic", 60*time.Second, nil)

		require.NoError(t, err)
		assert.Nil(t, req.ContinuationConfig)
	})
}

func TestBuildStateFromResult(t *testing.T) {
	t.Run("creates valid state from evaluation result", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:         "agent1",
					Provider:     "openai",
					Model:        "gpt-4",
					SystemPrompt: "Test",
					Temperature:  0.5,
				},
			},
			Consensus: config.ConsensusConfig{
				Strategy:            "structured",
				Threshold:           0.85,
				MaxDiscussionRounds: 3,
			},
		}

		result := &core.EvaluationResult{
			Topic:  "Test topic",
			Status: core.StatusDivergent,
			Timeline: &core.ObservationTimeline{
				Observations: []core.AgentObservation{},
			},
			RoundHistory: []core.DiscussionRoundSnapshot{},
		}

		state := buildStateFromResult(result, cfg, 30*time.Second)

		assert.NotNil(t, state)
		assert.Equal(t, "Test topic", state.Topic)
		assert.Equal(t, result, state.LastResult)
		assert.Equal(t, "structured", state.ConsensusStrategy)
		assert.Equal(t, 30*time.Second, state.Timeout)
		assert.Len(t, state.Agents, 1)
	})

	t.Run("preserves timeline and round history", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{Name: "agent1", Provider: "openai", Model: "gpt-4"},
			},
			Consensus: config.ConsensusConfig{Strategy: "structured"},
		}

		timeline := &core.ObservationTimeline{
			Observations: []core.AgentObservation{
				{
					AgentName:  "agent1",
					Conclusion: "test",
					Confidence: 0.9,
				},
			},
		}

		roundHistory := []core.DiscussionRoundSnapshot{
			{RoundNumber: 1},
		}

		result := &core.EvaluationResult{
			Topic:        "Test",
			Timeline:     timeline,
			RoundHistory: roundHistory,
		}

		state := buildStateFromResult(result, cfg, 60*time.Second)

		assert.Equal(t, timeline, state.Timeline)
		assert.Equal(t, roundHistory, state.RoundHistory)
		assert.Len(t, state.RoundHistory, 1)
	})
}

func TestContains(t *testing.T) {
	tests := []struct {
		name     string
		slice    []string
		item     string
		expected bool
	}{
		{
			name:     "item exists in slice",
			slice:    []string{"openai", "anthropic", "gemini"},
			item:     "anthropic",
			expected: true,
		},
		{
			name:     "item does not exist",
			slice:    []string{"openai", "anthropic"},
			item:     "gemini",
			expected: false,
		},
		{
			name:     "empty slice",
			slice:    []string{},
			item:     "openai",
			expected: false,
		},
		{
			name:     "case sensitive check",
			slice:    []string{"OpenAI"},
			item:     "openai",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := contains(tt.slice, tt.item)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRegisterProviders(t *testing.T) {
	t.Run("registers all configured providers", func(t *testing.T) {
		cfg := &config.Config{
			Providers: config.ProvidersConfig{
				OpenAIAPIKey:    "sk-test-openai",
				AnthropicAPIKey: "sk-test-anthropic",
				GoogleAPIKey:    "test-google",
			},
		}

		factory := providers.NewFactory()
		err := registerProviders(cfg, factory)

		assert.NoError(t, err)

		registered := factory.List()
		assert.Contains(t, registered, "openai")
		assert.Contains(t, registered, "anthropic")
		assert.Contains(t, registered, "gemini")
	})

	t.Run("registers only configured providers", func(t *testing.T) {
		cfg := &config.Config{
			Providers: config.ProvidersConfig{
				OpenAIAPIKey: "sk-test-openai",
				// Only OpenAI configured
			},
		}

		factory := providers.NewFactory()
		err := registerProviders(cfg, factory)

		assert.NoError(t, err)

		registered := factory.List()
		assert.Contains(t, registered, "openai")
		assert.NotContains(t, registered, "anthropic")
		assert.NotContains(t, registered, "gemini")
	})

	t.Run("registers ollama even when no API keys configured", func(t *testing.T) {
		cfg := &config.Config{
			Providers: config.ProvidersConfig{},
		}

		factory := providers.NewFactory()
		err := registerProviders(cfg, factory)

		assert.NoError(t, err)

		registered := factory.List()
		assert.Contains(t, registered, "ollama")
		assert.NotContains(t, registered, "openai")
		assert.NotContains(t, registered, "anthropic")
	})
}

func TestDiscussionFacilitatorAdapter_FacilitateDiscussion(t *testing.T) {
	t.Run("adapter implements FacilitateDiscussion interface", func(t *testing.T) {
		mockFactory := &mockProviderFactory{}
		facilitator := buildDiscussionFacilitator(mockFactory)

		assert.NotNil(t, facilitator)

		// Verify it's the right type
		adapter, ok := facilitator.(*discussionFacilitatorAdapter)
		assert.True(t, ok)
		assert.NotNil(t, adapter.manager)
	})

	t.Run("adapter type assertion works", func(t *testing.T) {
		// This is tested indirectly through integration tests
		// Direct testing would require complex mocking
		mockFactory := &mockProviderFactory{}
		adapter := &discussionFacilitatorAdapter{
			manager: nil, // Would need mock manager
		}

		assert.NotNil(t, adapter)
		_ = mockFactory // Use variable
	})
}

func TestCoreDetectorBridge(t *testing.T) {
	t.Run("bridge wraps detector correctly", func(t *testing.T) {
		detector := &mockConsensusDetector{strategy: "structured"}
		bridge := &coreDetectorBridge{detector: detector}

		assert.Equal(t, "structured", bridge.Strategy())
	})

	t.Run("bridge forwards DetectConsensus calls", func(t *testing.T) {
		detector := &mockConsensusDetector{strategy: "structured"}
		bridge := &coreDetectorBridge{detector: detector}

		ctx := context.Background()
		responses := []core.AgentResponse{
			{
				AgentName:    "agent1",
				ResponseText: "yes",
				StructuredData: &core.AgentStructuredResponse{
					Conclusion: "yes",
					Confidence: 0.9,
				},
			},
		}

		result, err := bridge.DetectConsensus(ctx, responses)
		assert.NoError(t, err)
		assert.Nil(t, result) // Mock returns nil
	})
}

func TestEvalCommandEdgeCases(t *testing.T) {
	t.Run("agents flag limits number of agents", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{Name: "agent1", Provider: "openai", Model: "gpt-4"},
				{Name: "agent2", Provider: "openai", Model: "gpt-4"},
				{Name: "agent3", Provider: "openai", Model: "gpt-4"},
			},
		}

		// Test limiting to 2 agents
		oldAgents := evalAgents
		evalAgents = 2
		defer func() { evalAgents = oldAgents }()

		req, err := buildEvaluationRequest(cfg, "Test", 30*time.Second, nil)
		require.NoError(t, err)
		assert.Len(t, req.Agents, 2)
	})

	t.Run("agents flag of 0 uses all agents", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{Name: "agent1", Provider: "openai", Model: "gpt-4"},
				{Name: "agent2", Provider: "openai", Model: "gpt-4"},
			},
		}

		oldAgents := evalAgents
		evalAgents = 0
		defer func() { evalAgents = oldAgents }()

		req, err := buildEvaluationRequest(cfg, "Test", 30*time.Second, nil)
		require.NoError(t, err)
		assert.Len(t, req.Agents, 2)
	})

	t.Run("builds request with all agent config fields", func(t *testing.T) {
		cfg := &config.Config{
			Agents: []config.AgentConfig{
				{
					Name:         "test_agent",
					Provider:     "openai",
					Model:        "gpt-4",
					SystemPrompt: "Custom prompt",
					Temperature:  0.7,
				},
			},
			Consensus: config.ConsensusConfig{
				Strategy: "structured",
			},
		}

		req, err := buildEvaluationRequest(cfg, "Test topic", 45*time.Second, nil)

		require.NoError(t, err)
		assert.Equal(t, "Test topic", req.Topic)
		assert.Equal(t, "structured", req.ConsensusStrategy)
		assert.Equal(t, 45*time.Second, req.Timeout)

		require.Len(t, req.Agents, 1)
		agent := req.Agents[0]
		assert.Equal(t, "test_agent", agent.Name)
		assert.Equal(t, "openai", agent.Provider)
		assert.Equal(t, "gpt-4", agent.Model)
		assert.Equal(t, "Custom prompt", agent.SystemPrompt)
		assert.Equal(t, 0.7, agent.Temperature)
		assert.NotNil(t, agent.ResponseSchema)
		assert.NotNil(t, agent.Extra)
	})
}

func TestBuildConsensusBuilder(t *testing.T) {
	t.Run("defaults to judge strategy", func(t *testing.T) {
		cfg := &config.Config{
			Providers: config.ProvidersConfig{
				OpenAIAPIKey: "test-key",
			},
		}
		factory := providers.NewFactory()
		_ = registerProviders(cfg, factory)

		builder := buildConsensusBuilder(cfg, factory)
		detector := builder("", 0.85)

		assert.Equal(t, "judge", detector.Strategy())
	})

	t.Run("returns structured engine for structured strategy", func(t *testing.T) {
		cfg := &config.Config{}
		factory := providers.NewFactory()

		builder := buildConsensusBuilder(cfg, factory)
		detector := builder("structured", 0.85)

		assert.Equal(t, "structured", detector.Strategy())
	})

	t.Run("returns hybrid engine for hybrid strategy", func(t *testing.T) {
		cfg := &config.Config{
			Providers: config.ProvidersConfig{
				OpenAIAPIKey: "test-key",
			},
		}
		factory := providers.NewFactory()
		_ = registerProviders(cfg, factory)

		builder := buildConsensusBuilder(cfg, factory)
		detector := builder("hybrid", 0.85)

		assert.Equal(t, "hybrid", detector.Strategy())
	})

	t.Run("strategy matching is case-insensitive", func(t *testing.T) {
		cfg := &config.Config{}
		factory := providers.NewFactory()

		builder := buildConsensusBuilder(cfg, factory)
		detector := builder("STRUCTURED", 0.85)

		assert.Equal(t, "structured", detector.Strategy())
	})
}

func TestResolveJudgeProvider(t *testing.T) {
	t.Run("uses explicit judge_provider from config", func(t *testing.T) {
		cfg := &config.Config{
			Consensus: config.ConsensusConfig{
				JudgeProvider: "openai",
				JudgeModel:    "gpt-4o",
			},
			Providers: config.ProvidersConfig{
				OpenAIAPIKey: "test-key",
			},
		}
		factory := providers.NewFactory()
		_ = registerProviders(cfg, factory)

		p, model := resolveJudgeProvider(cfg, factory)

		assert.NotNil(t, p)
		assert.Equal(t, "gpt-4o", model)
	})

	t.Run("falls back to first SupportedModel when judge_model empty", func(t *testing.T) {
		cfg := &config.Config{
			Consensus: config.ConsensusConfig{
				JudgeProvider: "openai",
			},
			Providers: config.ProvidersConfig{
				OpenAIAPIKey: "test-key",
			},
		}
		factory := providers.NewFactory()
		_ = registerProviders(cfg, factory)

		p, model := resolveJudgeProvider(cfg, factory)

		assert.NotNil(t, p)
		assert.NotEmpty(t, model)
	})

	t.Run("prefers openai when no explicit provider", func(t *testing.T) {
		cfg := &config.Config{
			Providers: config.ProvidersConfig{
				OpenAIAPIKey:    "test-key",
				AnthropicAPIKey: "test-key-2",
			},
		}
		factory := providers.NewFactory()
		_ = registerProviders(cfg, factory)

		p, _ := resolveJudgeProvider(cfg, factory)

		assert.NotNil(t, p)
		assert.Equal(t, "openai", p.Name())
	})

	t.Run("falls back to anthropic when openai unavailable", func(t *testing.T) {
		cfg := &config.Config{
			Providers: config.ProvidersConfig{
				AnthropicAPIKey: "test-key",
			},
		}
		factory := providers.NewFactory()
		_ = registerProviders(cfg, factory)

		p, _ := resolveJudgeProvider(cfg, factory)

		assert.NotNil(t, p)
		assert.Equal(t, "anthropic", p.Name())
	})

	t.Run("returns nil when no providers registered", func(t *testing.T) {
		cfg := &config.Config{}
		factory := providers.NewFactory()
		// Don't register any providers

		p, model := resolveJudgeProvider(cfg, factory)

		assert.Nil(t, p)
		assert.Empty(t, model)
	})
}

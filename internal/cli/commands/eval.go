package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"magi/internal/cli/output"
	"magi/internal/cli/state"
	"magi/pkg/config"
	"magi/pkg/consensus"
	"magi/pkg/core"
	"magi/pkg/discussion"
	"magi/pkg/logger"
	"magi/pkg/providers"
)

var (
	evalTopic              string
	evalAgents             int
	evalConsensusThreshold float64
	evalMaxRounds          int
	evalTimeout            time.Duration
	evalDetail             bool

	// Resume flags (NEW)
	evalResume        bool
	evalResumeContext string

	// ContinuationConfig flags (NEW)
	evalEnableContinuation  bool
	evalMaxExtraRounds      int
	evalMinConvergenceDelta float64
	evalFocusOutliers       bool
)

// NewEvalCmd creates the eval command
func NewEvalCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "eval [topic]",
		Short: "Evaluate a topic using multi-agent consensus",
		Long: `Evaluate a topic by consulting multiple AI agents and detecting consensus.

The topic can be provided as a positional argument or via the --topic flag.
Agent configurations are loaded from the config file, but can be overridden
with command-line flags.

Resume functionality: Use --resume to continue a previous divergent evaluation.
Add --context to provide additional clarification for agents.`,
		Args: cobra.MaximumNArgs(1),
		RunE: runEval,
	}

	// Define flags
	cmd.Flags().StringVarP(&evalTopic, "topic", "t", "", "topic to evaluate (alternative to positional arg)")
	cmd.Flags().IntVarP(&evalAgents, "agents", "a", 0, "number of agents to use (0 = use all from config)")
	cmd.Flags().Float64VarP(&evalConsensusThreshold, "consensus-threshold", "", 0.85, "consensus threshold (0.0-1.0)")
	cmd.Flags().IntVarP(&evalMaxRounds, "max-rounds", "r", 3, "maximum discussion rounds")
	cmd.Flags().DurationVar(&evalTimeout, "timeout", 60*time.Second, "timeout per agent")
	cmd.Flags().BoolVarP(&evalDetail, "detail", "d", false, "show detailed output including full agent responses")

	// Resume flags
	cmd.Flags().BoolVar(&evalResume, "resume", false, "resume previous evaluation")
	cmd.Flags().StringVar(&evalResumeContext, "context", "", "additional context for resumed evaluation (requires --resume)")

	// ContinuationConfig flags
	cmd.Flags().BoolVar(&evalEnableContinuation, "enable-continuation", false, "enable automatic divergence handling")
	cmd.Flags().IntVar(&evalMaxExtraRounds, "max-extra-rounds", 3, "maximum extra rounds for divergence continuation")
	cmd.Flags().Float64Var(&evalMinConvergenceDelta, "min-convergence-delta", 0.05, "minimum improvement to continue")
	cmd.Flags().BoolVar(&evalFocusOutliers, "focus-outliers", false, "prioritize outlier concerns in continuation")

	return cmd
}

func runEval(cmd *cobra.Command, args []string) error {
	// Load configuration from viper
	cfg, err := config.LoadConfigFromViper(viper.GetViper())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Validate configuration
	if err := config.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Determine state directory
	stateDir := cfg.Storage.StatePath
	if stateDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			stateDir = filepath.Join(".", ".magi", "state")
		} else {
			stateDir = filepath.Join(homeDir, ".magi", "state")
		}
	}

	// Create state manager
	stateManager := state.NewFileStateManager(stateDir)

	// Get topic from args or flag
	topic := ""
	if len(args) > 0 {
		topic = args[0]
	} else if evalTopic != "" {
		topic = evalTopic
	}

	// Resume logic
	var resumeContext *core.ResumeContext
	if evalResume {
		// Load previous state
		prevState, loadErr := stateManager.LoadState()
		if loadErr != nil {
			if loadErr == state.ErrNoState {
				return fmt.Errorf("no evaluation state found\nHint: Run 'magi eval \"topic\"' first to create an evaluation")
			} else if loadErr == state.ErrCorruptedState {
				return fmt.Errorf("state file is corrupted\nHint: Delete %s and start fresh", filepath.Join(stateDir, state.DefaultStateFile))
			} else if loadErr == state.ErrVersionMismatch {
				return fmt.Errorf("state version mismatch\nHint: Delete %s and start fresh", filepath.Join(stateDir, state.DefaultStateFile))
			}
			return fmt.Errorf("failed to load state: %w", loadErr)
		}

		// Validate can resume
		if prevState.LastResult.Status == core.StatusConsensus {
			return fmt.Errorf("cannot resume - previous evaluation already reached consensus\nHint: Use 'magi eval \"new topic\"' to start a new evaluation")
		}

		// Use previous topic if not overridden
		if topic == "" {
			topic = prevState.Topic
		} else if topic != prevState.Topic {
			// Different topic provided - clear state and start fresh
			logger.Info("Different topic provided, clearing previous state",
				zap.String("previous", prevState.Topic),
				zap.String("new", topic))
			if err := stateManager.ClearState(); err != nil {
				logger.Warn("Failed to clear state", zap.Error(err))
			}
			resumeContext = nil
		} else {
			// Build resume context
			resumeContext = &core.ResumeContext{
				PreviousResult:    prevState.LastResult,
				PreviousTimeline:  prevState.Timeline,
				PreviousRounds:    prevState.RoundHistory,
				AdditionalContext: evalResumeContext,
			}

			logger.Info("Resuming previous evaluation",
				zap.String("topic", topic),
				zap.Int("previous_rounds", prevState.LastResult.DiscussionRounds),
				zap.String("previous_status", string(prevState.LastResult.Status)))
		}
	} else {
		// Not resuming
		if evalResumeContext != "" {
			logger.Warn("--context flag ignored without --resume")
		}

		// Require topic for new evaluation
		if topic == "" {
			return fmt.Errorf("topic is required (provide as argument or use --topic flag)")
		}

		// Clear any existing state when starting fresh
		if stateManager.HasState() {
			logger.Info("Clearing previous state for new evaluation")
			if err := stateManager.ClearState(); err != nil {
				logger.Warn("Failed to clear state", zap.Error(err))
			}
		}
	}

	logger.Info("Starting evaluation", zap.String("topic", topic))

	// Register providers
	factory := providers.NewFactory()
	if err := registerProviders(cfg, factory); err != nil {
		return fmt.Errorf("failed to register providers: %w", err)
	}

	// Validate all agents use registered providers
	registered := factory.List()
	for _, agent := range cfg.Agents {
		if !contains(registered, agent.Provider) {
			return fmt.Errorf("agent %q uses provider %q which is not available (available: %v)", agent.Name, agent.Provider, registered)
		}
	}

	// Build evaluation request
	ctx := context.Background()
	req, err := buildEvaluationRequest(cfg, topic, evalTimeout, resumeContext)
	if err != nil {
		return fmt.Errorf("failed to build evaluation request: %w", err)
	}

	// Create consensus engine builder (defaults to LLM judge)
	consensusBuilder := buildConsensusBuilder(cfg, factory)

	// Create orchestrator with consensus builder and discussion factory
	orchestrator := core.NewDefaultOrchestrator(factory).
		WithConsensusBuilder(consensusBuilder).
		WithDiscussionFactory(buildDiscussionFacilitator)

	// Execute evaluation
	logger.Info("Executing evaluation with agents", zap.Int("count", len(req.Agents)))
	result, err := orchestrator.Evaluate(ctx, req)
	if err != nil {
		return fmt.Errorf("evaluation failed: %w", err)
	}

	// Save state if divergent
	if result.Status == core.StatusDivergent {
		evalState := buildStateFromResult(result, cfg, evalTimeout)
		if saveErr := stateManager.SaveState(evalState); saveErr != nil {
			logger.Warn("Failed to save state", zap.Error(saveErr))
		} else {
			logger.Info("State saved for future resume",
				zap.String("file", filepath.Join(stateDir, state.DefaultStateFile)))
		}
	} else if result.Status == core.StatusConsensus {
		// Clear state on consensus
		if stateManager.HasState() {
			if clearErr := stateManager.ClearState(); clearErr != nil {
				logger.Warn("Failed to clear state", zap.Error(clearErr))
			}
		}
	}

	// Output result using formatter
	logger.Info("Evaluation completed",
		zap.String("status", string(result.Status)),
		zap.Duration("duration", result.TotalTime),
		zap.Int("rounds", result.DiscussionRounds),
	)

	// Get output format from viper (flag or config)
	formatType := viper.GetString("format")
	noColor := viper.GetBool("no-color")

	// Create formatter with detail flag
	formatter, err := output.NewFormatter(formatType, !noColor, evalDetail)
	if err != nil {
		return fmt.Errorf("failed to create formatter: %w", err)
	}

	// Format and print result
	formatted, err := formatter.Format(result)
	if err != nil {
		return fmt.Errorf("failed to format result: %w", err)
	}

	fmt.Fprint(cmd.OutOrStdout(), formatted)

	return nil
}

// buildEvaluationRequest constructs an evaluation request from config and flags
func buildEvaluationRequest(cfg *config.Config, topic string, timeout time.Duration, resumeCtx *core.ResumeContext) (core.EvaluationRequest, error) {
	// Convert config agents to core.AgentConfig
	agents := make([]core.AgentConfig, 0, len(cfg.Agents))
	maxAgents := evalAgents
	if maxAgents == 0 {
		maxAgents = len(cfg.Agents)
	}

	for i := 0; i < len(cfg.Agents) && i < maxAgents; i++ {
		agent := cfg.Agents[i]
		agents = append(agents, core.AgentConfig{
			Name:           agent.Name,
			Provider:       agent.Provider,
			Model:          agent.Model,
			SystemPrompt:   agent.SystemPrompt,
			Temperature:    agent.Temperature,
			ResponseSchema: providers.StructuredConsensusSchema,
			Extra:          make(map[string]interface{}),
		})
	}

	if len(agents) == 0 {
		return core.EvaluationRequest{}, fmt.Errorf("no agents configured")
	}

	// Build continuation config
	var continuationConfig *core.ContinuationConfig
	if evalEnableContinuation || evalResume {
		continuationConfig = &core.ContinuationConfig{
			EnableDivergenceHandling: true,
			MaxExtraRounds:           evalMaxExtraRounds,
			MinConvergenceDelta:      evalMinConvergenceDelta,
			FocusOnOutliers:          evalFocusOutliers,
		}
	}

	return core.EvaluationRequest{
		Topic:               topic,
		Agents:              agents,
		ConsensusStrategy:   cfg.Consensus.Strategy,
		ConsensusThreshold:  evalConsensusThreshold,
		MaxDiscussionRounds: evalMaxRounds,
		Timeout:             timeout,
		ContinuationConfig:  continuationConfig,
		ResumeContext:       resumeCtx,
	}, nil
}

// buildStateFromResult creates EvaluationState from result
func buildStateFromResult(result *core.EvaluationResult, cfg *config.Config, timeout time.Duration) *state.EvaluationState {
	// Convert core.AgentConfig to config.AgentConfig for state
	agents := make([]core.AgentConfig, 0, len(cfg.Agents))
	for _, agent := range cfg.Agents {
		agents = append(agents, core.AgentConfig{
			Name:         agent.Name,
			Provider:     agent.Provider,
			Model:        agent.Model,
			SystemPrompt: agent.SystemPrompt,
			Temperature:  agent.Temperature,
		})
	}

	return &state.EvaluationState{
		Version:             state.StateVersion,
		SavedAt:             time.Now(),
		Topic:               result.Topic,
		Agents:              agents,
		ConsensusStrategy:   cfg.Consensus.Strategy,
		ConsensusThreshold:  evalConsensusThreshold,
		MaxDiscussionRounds: evalMaxRounds,
		Timeout:             timeout,
		LastResult:          result,
		Timeline:            result.Timeline,
		RoundHistory:        result.RoundHistory,
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// discussionFacilitatorAdapter wraps discussion.DiscussionManager to satisfy core.DiscussionFacilitator
type discussionFacilitatorAdapter struct {
	manager *discussion.DiscussionManager
}

func (d *discussionFacilitatorAdapter) FacilitateDiscussion(ctx context.Context, req core.DiscussionFacilitatorRequest) (*core.DiscussionFacilitatorResult, error) {
	discReq := discussion.DiscussionRequest{
		Topic:            req.Topic,
		Agents:           req.Agents,
		InitialResponses: req.InitialResponses,
		MaxRounds:        req.MaxRounds,
		ConsensusEngine:  &coreDetectorBridge{detector: req.ConsensusEngine},
	}

	result, err := d.manager.FacilitateDiscussion(ctx, discReq)
	if err != nil {
		return nil, err
	}

	var lastResponses []core.AgentResponse
	if len(result.Rounds) > 0 {
		lastResponses = result.Rounds[len(result.Rounds)-1].Responses
	}

	// Convert discussion rounds to snapshots
	snapshots := make([]core.DiscussionRoundSnapshot, len(result.Rounds))
	for i, round := range result.Rounds {
		snapshots[i] = core.DiscussionRoundSnapshot{
			RoundNumber:     round.RoundNumber,
			Responses:       round.Responses,
			ConsensusResult: round.Consensus,
			// StartTime/EndTime not available in current implementation
		}
	}

	return &core.DiscussionFacilitatorResult{
		FinalConsensus: result.FinalConsensus,
		TotalRounds:    result.TotalRounds,
		LastResponses:  lastResponses,
		RoundSnapshots: snapshots,
	}, nil
}

// coreDetectorBridge adapts core.ConsensusDetector to consensus.Engine interface
type coreDetectorBridge struct {
	detector core.ConsensusDetector
}

func (c *coreDetectorBridge) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	return c.detector.DetectConsensus(ctx, responses)
}

func (c *coreDetectorBridge) Strategy() string {
	return c.detector.Strategy()
}

// buildDiscussionFacilitator creates a discussion facilitator from a provider factory
func buildDiscussionFacilitator(factory core.ProviderFactory) core.DiscussionFacilitator {
	return &discussionFacilitatorAdapter{
		manager: discussion.NewDiscussionManager(factory),
	}
}

// buildConsensusBuilder creates a ConsensusEngineBuilder that respects the strategy config.
// Default strategy is "judge" (LLM-based), which avoids the exact-string-match failure of structured mode.
func buildConsensusBuilder(cfg *config.Config, factory *providers.Factory) core.ConsensusEngineBuilder {
	return func(strategy string, threshold float64) core.ConsensusDetector {
		switch strings.ToLower(strategy) {
		case "structured":
			return consensus.NewStructuredConsensusEngine(threshold)
		case "hybrid":
			judgeProvider, judgeModel := resolveJudgeProvider(cfg, factory)
			structured := consensus.NewStructuredConsensusEngine(threshold)
			judge := consensus.NewLLMJudgeEngine(judgeProvider, judgeModel, cfg.Consensus.JudgeSystemPrompt)
			return consensus.NewHybridConsensusEngine(structured, judge, threshold*0.6)
		default: // "judge" or empty — default to LLM judge
			judgeProvider, judgeModel := resolveJudgeProvider(cfg, factory)
			return consensus.NewLLMJudgeEngine(judgeProvider, judgeModel, cfg.Consensus.JudgeSystemPrompt)
		}
	}
}

// resolveJudgeProvider selects the provider and model for the LLM judge.
// Priority: explicit config > openai > anthropic > first available.
func resolveJudgeProvider(cfg *config.Config, factory *providers.Factory) (providers.Provider, string) {
	// 1. Use explicit config if set
	if cfg.Consensus.JudgeProvider != "" {
		if p, err := factory.Get(cfg.Consensus.JudgeProvider); err == nil {
			model := cfg.Consensus.JudgeModel
			if model == "" {
				model = p.SupportedModels()[0]
			}
			return p, model
		}
	}
	// 2. Fallback: prefer openai > anthropic > first available
	for _, name := range []string{"openai", "anthropic"} {
		if p, err := factory.Get(name); err == nil {
			model := cfg.Consensus.JudgeModel
			if model == "" {
				model = p.SupportedModels()[0]
			}
			return p, model
		}
	}
	// 3. Last resort: first registered provider
	list := factory.List()
	if len(list) > 0 {
		p, _ := factory.Get(list[0])
		return p, p.SupportedModels()[0]
	}
	return nil, ""
}

// registerProviders registers all configured providers
func registerProviders(cfg *config.Config, factory *providers.Factory) error {
	// Register OpenAI if configured
	if cfg.Providers.OpenAIAPIKey != "" {
		provider := providers.NewOpenAIProvider(cfg.Providers.OpenAIAPIKey, "")
		factory.Register("openai", provider)
	}

	// Register Anthropic if configured
	if cfg.Providers.AnthropicAPIKey != "" {
		provider := providers.NewAnthropicProvider(cfg.Providers.AnthropicAPIKey, "")
		factory.Register("anthropic", provider)
	}

	// Register Gemini if configured
	if cfg.Providers.GoogleAPIKey != "" {
		provider := providers.NewGeminiProvider(cfg.Providers.GoogleAPIKey, "")
		factory.Register("gemini", provider)
	}


	// Register Ollama if configured (or use default localhost)
	ollamaBaseURL := cfg.Providers.OllamaBaseURL
	if ollamaBaseURL == "" {
		ollamaBaseURL = "http://localhost:11434"
	}
	provider := providers.NewOllamaProvider(ollamaBaseURL)
	factory.Register("ollama", provider)
	return nil
}

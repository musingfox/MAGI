package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"magi/internal/cli/output"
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
)

// NewEvalCmd creates the eval command
func NewEvalCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "eval [topic]",
		Short: "Evaluate a topic using multi-agent consensus",
		Long: `Evaluate a topic by consulting multiple AI agents and detecting consensus.

The topic can be provided as a positional argument or via the --topic flag.
Agent configurations are loaded from the config file, but can be overridden
with command-line flags.`,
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

	return cmd
}

func runEval(cmd *cobra.Command, args []string) error {
	// Get topic from args or flag
	topic := ""
	if len(args) > 0 {
		topic = args[0]
	} else if evalTopic != "" {
		topic = evalTopic
	} else {
		return fmt.Errorf("topic is required (provide as argument or use --topic flag)")
	}

	logger.Info("Starting evaluation", zap.String("topic", topic))

	// Load configuration from viper
	cfg, err := config.LoadConfigFromViper(viper.GetViper())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Validate configuration
	if err := config.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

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
	req, err := buildEvaluationRequest(cfg, topic, evalTimeout)
	if err != nil {
		return fmt.Errorf("failed to build evaluation request: %w", err)
	}

	// Create consensus engine builder
	consensusBuilder := func(strategy string, threshold float64) core.ConsensusDetector {
		return consensus.NewStructuredConsensusEngine(threshold)
	}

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
func buildEvaluationRequest(cfg *config.Config, topic string, timeout time.Duration) (core.EvaluationRequest, error) {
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

	return core.EvaluationRequest{
		Topic:               topic,
		Agents:              agents,
		ConsensusStrategy:   cfg.Consensus.Strategy,
		ConsensusThreshold:  evalConsensusThreshold,
		MaxDiscussionRounds: evalMaxRounds,
		Timeout:             timeout,
	}, nil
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

	return nil
}

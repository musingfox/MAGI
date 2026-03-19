package web

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"magi/internal/web/handlers"
	"magi/internal/web/job"
	webmid "magi/internal/web/middleware"
	"magi/pkg/config"
	"magi/pkg/consensus"
	"magi/pkg/core"
	"magi/pkg/discussion"
	"magi/pkg/providers"
)

// NewServer creates an HTTP server wired with routes and an orchestrator built from cfg.
func NewServer(cfg *config.Config) (*http.Server, error) {
	orch, err := buildOrchestrator(cfg)
	if err != nil {
		return nil, fmt.Errorf("building orchestrator: %w", err)
	}

	store := job.NewStore(orch)
	h := handlers.New(store)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", h.Health)
	mux.HandleFunc("POST /api/v1/evaluations", h.CreateEvaluation)
	mux.HandleFunc("GET /api/v1/evaluations/{id}", h.GetEvaluation)
	mux.HandleFunc("DELETE /api/v1/evaluations/{id}", h.CancelEvaluation)
	mux.HandleFunc("GET /api/v1/evaluations/{id}/ws", h.StreamEvaluation)
	mux.HandleFunc("GET /openapi.yaml", h.OpenAPISpec)

	var handler http.Handler = mux
	if cfg.Web.EnableCORS {
		handler = webmid.CORS(handler)
	}
	handler = webmid.RequestLogger(handler)

	addr := fmt.Sprintf("%s:%d", cfg.Web.Host, cfg.Web.Port)
	return &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second, // longer for WebSocket/streaming
		IdleTimeout:  120 * time.Second,
	}, nil
}

// buildOrchestrator constructs a DefaultOrchestrator wired with all configured providers.
// This mirrors the setup in internal/cli/commands/eval.go.
func buildOrchestrator(cfg *config.Config) (core.Orchestrator, error) {
	factory := providers.NewFactory()

	if cfg.Providers.OpenAIAPIKey != "" {
		factory.Register("openai", providers.NewOpenAIProvider(cfg.Providers.OpenAIAPIKey, ""))
	}
	if cfg.Providers.AnthropicAPIKey != "" {
		factory.Register("anthropic", providers.NewAnthropicProvider(cfg.Providers.AnthropicAPIKey, ""))
	}
	if cfg.Providers.GoogleAPIKey != "" {
		factory.Register("gemini", providers.NewGeminiProvider(cfg.Providers.GoogleAPIKey, ""))
	}

	ollamaURL := cfg.Providers.OllamaBaseURL
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}
	factory.Register("ollama", providers.NewOllamaProvider(ollamaURL))

	consensusBuilder := func(strategy string, threshold float64) core.ConsensusDetector {
		switch strings.ToLower(strategy) {
		case "structured":
			return consensus.NewStructuredConsensusEngine(threshold)
		case "hybrid":
			jp, jm := resolveJudge(cfg, factory)
			s := consensus.NewStructuredConsensusEngine(threshold)
			j := consensus.NewLLMJudgeEngine(jp, jm, cfg.Consensus.JudgeSystemPrompt)
			return consensus.NewHybridConsensusEngine(s, j, threshold*0.6)
		default: // "judge" or empty
			jp, jm := resolveJudge(cfg, factory)
			return consensus.NewLLMJudgeEngine(jp, jm, cfg.Consensus.JudgeSystemPrompt)
		}
	}

	discussionFactory := func(pf core.ProviderFactory) core.DiscussionFacilitator {
		return &discussionAdapter{manager: discussion.NewDiscussionManager(pf)}
	}

	orch := core.NewDefaultOrchestrator(factory).
		WithConsensusBuilder(consensusBuilder).
		WithDiscussionFactory(discussionFactory)

	return orch, nil
}

// resolveJudge selects the provider and model for the LLM judge from config.
func resolveJudge(cfg *config.Config, factory *providers.Factory) (providers.Provider, string) {
	if cfg.Consensus.JudgeProvider != "" && cfg.Consensus.JudgeModel != "" {
		p, err := factory.Get(cfg.Consensus.JudgeProvider)
		if err == nil {
			return p, cfg.Consensus.JudgeModel
		}
	}
	// Fallback to first available provider
	registered := factory.List()
	for _, name := range registered {
		p, err := factory.Get(name)
		if err == nil {
			switch name {
			case "openai":
				return p, "gpt-4o"
			case "anthropic":
				return p, "claude-opus-4-6"
			case "gemini":
				return p, "gemini-1.5-pro"
			case "ollama":
				return p, "llama3"
			}
		}
	}
	return nil, ""
}

// discussionAdapter bridges discussion.DiscussionManager to core.DiscussionFacilitator.
type discussionAdapter struct {
	manager *discussion.DiscussionManager
}

func (d *discussionAdapter) FacilitateDiscussion(ctx context.Context, req core.DiscussionFacilitatorRequest) (*core.DiscussionFacilitatorResult, error) {
	discReq := discussion.DiscussionRequest{
		Topic:            req.Topic,
		Agents:           req.Agents,
		InitialResponses: req.InitialResponses,
		MaxRounds:        req.MaxRounds,
		ConsensusEngine:  &engineBridge{det: req.ConsensusEngine},
	}

	result, err := d.manager.FacilitateDiscussion(ctx, discReq)
	if err != nil {
		return nil, err
	}

	var lastResponses []core.AgentResponse
	if len(result.Rounds) > 0 {
		lastResponses = result.Rounds[len(result.Rounds)-1].Responses
	}

	snapshots := make([]core.DiscussionRoundSnapshot, len(result.Rounds))
	for i, round := range result.Rounds {
		snapshots[i] = core.DiscussionRoundSnapshot{
			RoundNumber:     round.RoundNumber,
			Responses:       round.Responses,
			ConsensusResult: round.Consensus,
		}
	}

	return &core.DiscussionFacilitatorResult{
		FinalConsensus: result.FinalConsensus,
		TotalRounds:    result.TotalRounds,
		LastResponses:  lastResponses,
		RoundSnapshots: snapshots,
	}, nil
}

// engineBridge adapts core.ConsensusDetector to consensus.Engine.
// Both interfaces share the same method signatures; this bridge allows assignment.
type engineBridge struct {
	det core.ConsensusDetector
}

func (b *engineBridge) DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*core.ConsensusResult, error) {
	return b.det.DetectConsensus(ctx, responses)
}

func (b *engineBridge) Strategy() string {
	return b.det.Strategy()
}

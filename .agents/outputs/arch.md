# MAGI System - Go Architecture Design

**Status**: Auto-Approved (Hive Mode)
**Generated**: 2026-02-16
**Phase**: Architecture & Design (Go Implementation)
**Language**: Go 1.22+

---

## Executive Summary

MAGI employs a unified Go backend architecture with a core library shared between CLI and Web interfaces. The system uses goroutines and channels for parallel agent execution, structured output schemas for consensus detection, and a plugin-based provider system for AI model integration.

**Key Architectural Decisions**:
- **Unified Backend**: Single core library (`pkg/core`) shared by CLI and Web
- **Concurrency Model**: Goroutines + channels for parallel agent execution
- **Consensus Strategy**: Structured Output + LLM Judge for ambiguous cases
- **Provider System**: Interface-based adapters (OpenAI, Anthropic, Google, Ollama)
- **Configuration**: TOML with Viper for hot-reload support
- **Web Framework**: Gin for HTTP/WebSocket endpoints

---

## System Architecture

### High-Level Component Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                     User Interfaces Layer                        │
│  ┌──────────────┐                    ┌──────────────────────┐   │
│  │  CLI (Cobra) │                    │  Web (Gin + WS)      │   │
│  │  cmd/cli/    │                    │  cmd/web/            │   │
│  └──────┬───────┘                    └──────┬───────────────┘   │
└─────────┼──────────────────────────────────┼───────────────────┘
          │                                   │
          └───────────┬───────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────────┐
│                     Core Library (pkg/core)                      │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  Orchestrator                                            │   │
│  │  - Manages evaluation lifecycle                          │   │
│  │  - Coordinates parallel agent execution                  │   │
│  │  - Handles discussion rounds                             │   │
│  └──────────────────┬───────────────────────────────────────┘   │
│                     │                                            │
│  ┌──────────────────▼──────────┬──────────────┬──────────────┐  │
│  │  Agent Pool Manager         │  Consensus   │  Discussion  │  │
│  │  - goroutine pool           │  Engine      │  Manager     │  │
│  │  - result aggregation       │              │              │  │
│  └─────────────────────────────┴──────────────┴──────────────┘  │
└─────────────────────┬───────────────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────────┐
│                     Provider Layer (pkg/providers)               │
│  ┌────────────────────────────────────────────────────────┐     │
│  │  ProviderInterface (interface)                         │     │
│  │  - Complete(ctx, req) (resp, error)                    │     │
│  │  - ValidateConfig(cfg) error                           │     │
│  │  - Name() string                                       │     │
│  └────┬───────────┬───────────┬──────────────┬────────────┘     │
│       │           │           │              │                  │
│  ┌────▼────┐ ┌────▼────┐ ┌───▼─────┐ ┌──────▼────┐            │
│  │ OpenAI  │ │Anthropic│ │ Google  │ │  Ollama   │            │
│  └─────────┘ └─────────┘ └─────────┘ └───────────┘            │
└─────────────────────────────────────────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────────┐
│              Supporting Components                               │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐       │
│  │ Config   │  │ Storage  │  │ Schema   │  │ Logger   │       │
│  │ (Viper)  │  │ (Cache)  │  │ (JSON)   │  │ (Zap)    │       │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘       │
└─────────────────────────────────────────────────────────────────┘
```

---

## Module Structure

### Go Module Layout (Standard Go Project Layout)

```
magi/
├── go.mod                          # Go module definition
├── go.sum                          # Dependency checksums
├── README.md                       # Project documentation
├── LICENSE                         # License file
├── .gitignore                      # Git ignore patterns
├── Makefile                        # Build automation
├── config.example.toml             # Example configuration
│
├── cmd/                            # Application entry points
│   ├── cli/                        # CLI application
│   │   └── main.go                 # CLI entry point (Cobra setup)
│   └── web/                        # Web application
│       └── main.go                 # Web server entry point (Gin setup)
│
├── pkg/                            # Public libraries (importable)
│   ├── core/                       # Core business logic
│   │   ├── orchestrator.go         # Main orchestration
│   │   ├── agent.go                # Agent definition
│   │   ├── pool.go                 # Agent pool manager
│   │   ├── models.go               # Core data types
│   │   └── errors.go               # Custom errors
│   │
│   ├── consensus/                  # Consensus detection
│   │   ├── engine.go               # Consensus engine interface
│   │   ├── structured.go           # Structured output strategy
│   │   ├── judge.go                # LLM judge for ambiguous cases
│   │   └── schema.go               # Response schemas
│   │
│   ├── discussion/                 # Discussion management
│   │   ├── manager.go              # Discussion orchestration
│   │   └── context.go              # Context builder
│   │
│   ├── providers/                  # AI provider adapters
│   │   ├── provider.go             # Provider interface
│   │   ├── openai.go               # OpenAI implementation
│   │   ├── anthropic.go            # Anthropic implementation
│   │   ├── google.go               # Google Gemini implementation
│   │   ├── ollama.go               # Ollama local models
│   │   └── factory.go              # Provider factory
│   │
│   ├── config/                     # Configuration management
│   │   ├── config.go               # Config structures
│   │   ├── loader.go               # Viper-based loader
│   │   └── validator.go            # Config validation
│   │
│   ├── storage/                    # Persistence layer
│   │   ├── cache.go                # Response cache interface
│   │   ├── memory.go               # In-memory cache
│   │   └── sqlite.go               # SQLite cache (optional)
│   │
│   └── logger/                     # Logging
│       └── logger.go               # Zap logger wrapper
│
├── internal/                       # Private application code
│   ├── cli/                        # CLI-specific logic
│   │   ├── commands/               # Cobra commands
│   │   │   ├── root.go             # Root command
│   │   │   ├── eval.go             # Evaluate command
│   │   │   └── config.go           # Config management commands
│   │   └── output/                 # Output formatters
│   │       ├── text.go             # Human-readable output
│   │       ├── json.go             # JSON output
│   │       └── markdown.go         # Markdown output
│   │
│   └── web/                        # Web-specific logic
│       ├── handlers/               # HTTP handlers
│       │   ├── evaluate.go         # POST /evaluate
│       │   ├── status.go           # GET /status/:id
│       │   └── ws.go               # WebSocket handler
│       ├── middleware/             # Gin middleware
│       │   ├── auth.go             # Authentication (future)
│       │   └── logging.go          # Request logging
│       └── models/                 # HTTP request/response models
│           └── requests.go
│
├── api/                            # API definitions
│   ├── openapi.yaml                # OpenAPI 3.0 spec
│   └── schemas/                    # JSON schemas
│       ├── agent_response.json     # Agent response schema
│       └── consensus_result.json   # Consensus result schema
│
├── configs/                        # Configuration files
│   ├── development.toml            # Dev config
│   └── production.toml             # Prod config
│
├── scripts/                        # Build and utility scripts
│   ├── build.sh                    # Build script
│   ├── test.sh                     # Test script
│   └── install.sh                  # Installation script
│
├── test/                           # Integration tests
│   ├── integration_test.go         # End-to-end tests
│   └── fixtures/                   # Test data
│       └── sample_configs.toml
│
└── docs/                           # Documentation
    ├── architecture.md             # This file
    ├── configuration.md            # Config guide
    ├── providers.md                # Provider documentation
    └── api.md                      # API documentation
```

**Total Files to Create**: 51 files
**Complexity Estimate**: Fibonacci 21 (major system redesign with new language)

---

## Core Interfaces (Contract-First Design)

### 1. Provider Interface

**Location**: `pkg/providers/provider.go`

```go
package providers

import (
    "context"
    "time"
)

// Provider defines the interface all AI providers must implement
type Provider interface {
    // Complete sends a prompt to the AI model and returns the response
    Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)

    // ValidateConfig validates provider-specific configuration
    ValidateConfig(config map[string]interface{}) error

    // Name returns the provider identifier (openai, anthropic, etc.)
    Name() string

    // SupportedModels returns list of available models
    SupportedModels() []string
}

// CompletionRequest represents a request to an AI model
type CompletionRequest struct {
    Prompt        string                 `json:"prompt"`
    SystemPrompt  string                 `json:"system_prompt,omitempty"`
    Model         string                 `json:"model"`
    Temperature   float64                `json:"temperature,omitempty"`
    MaxTokens     int                    `json:"max_tokens,omitempty"`
    ResponseSchema *ResponseSchema       `json:"response_schema,omitempty"` // For structured output
    Extra         map[string]interface{} `json:"extra,omitempty"`
}

// CompletionResponse represents the AI model response
type CompletionResponse struct {
    Text          string                 `json:"text"`
    Model         string                 `json:"model"`
    TokensUsed    int                    `json:"tokens_used"`
    FinishReason  string                 `json:"finish_reason"`
    ResponseTime  time.Duration          `json:"response_time"`
    Metadata      map[string]interface{} `json:"metadata,omitempty"`
    StructuredData interface{}           `json:"structured_data,omitempty"` // Parsed JSON if schema provided
}

// ResponseSchema defines JSON schema for structured output
type ResponseSchema struct {
    Type       string                    `json:"type"`
    Properties map[string]SchemaProperty `json:"properties"`
    Required   []string                  `json:"required"`
}

type SchemaProperty struct {
    Type        string   `json:"type"`
    Description string   `json:"description,omitempty"`
    Enum        []string `json:"enum,omitempty"`
}
```

---

### 2. Orchestrator Interface

**Location**: `pkg/core/orchestrator.go`

```go
package core

import (
    "context"
    "time"
)

// Orchestrator manages the multi-agent evaluation lifecycle
type Orchestrator interface {
    // Evaluate runs multi-agent evaluation with consensus detection
    Evaluate(ctx context.Context, req EvaluationRequest) (*EvaluationResult, error)

    // GetStatus retrieves the status of an ongoing evaluation
    GetStatus(evaluationID string) (*EvaluationStatus, error)

    // Cancel cancels an ongoing evaluation
    Cancel(evaluationID string) error
}

// EvaluationRequest represents a request for multi-agent evaluation
type EvaluationRequest struct {
    Topic             string        `json:"topic"`
    Agents            []AgentConfig `json:"agents"`
    ConsensusStrategy string        `json:"consensus_strategy"` // "structured" or "judge"
    ConsensusThreshold float64      `json:"consensus_threshold"`
    MaxDiscussionRounds int         `json:"max_discussion_rounds"`
    Timeout           time.Duration `json:"timeout"`
}

// AgentConfig defines configuration for a single agent
type AgentConfig struct {
    Name          string                 `json:"name"`
    Provider      string                 `json:"provider"` // "openai", "anthropic", etc.
    Model         string                 `json:"model"`
    SystemPrompt  string                 `json:"system_prompt"`
    Temperature   float64                `json:"temperature"`
    Extra         map[string]interface{} `json:"extra,omitempty"`
}

// EvaluationResult represents the final result of an evaluation
type EvaluationResult struct {
    ID                  string             `json:"id"`
    Topic               string             `json:"topic"`
    AgentResponses      []AgentResponse    `json:"agent_responses"`
    ConsensusResult     *ConsensusResult   `json:"consensus_result"`
    DiscussionRounds    int                `json:"discussion_rounds"`
    TotalTime           time.Duration      `json:"total_time"`
    ClarificationNeeded bool               `json:"clarification_needed"`
    ClarificationQuestions []string        `json:"clarification_questions,omitempty"`
    FinalConclusion     string             `json:"final_conclusion,omitempty"`
    Status              EvaluationStatusType `json:"status"`
}

// AgentResponse represents a single agent's response
type AgentResponse struct {
    AgentName     string                 `json:"agent_name"`
    Provider      string                 `json:"provider"`
    Model         string                 `json:"model"`
    ResponseText  string                 `json:"response_text"`
    Timestamp     time.Time              `json:"timestamp"`
    ExecutionTime time.Duration          `json:"execution_time"`
    TokensUsed    int                    `json:"tokens_used"`
    Error         string                 `json:"error,omitempty"`
    StructuredData *AgentStructuredResponse `json:"structured_data,omitempty"`
}

// AgentStructuredResponse defines the schema for structured agent responses
type AgentStructuredResponse struct {
    Conclusion string                 `json:"conclusion"`
    Confidence float64                `json:"confidence"` // 0.0 - 1.0
    Reasoning  []string               `json:"reasoning"`
    Concerns   []string               `json:"concerns,omitempty"`
    Alternatives []string             `json:"alternatives,omitempty"`
    Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// EvaluationStatusType represents the current state of an evaluation
type EvaluationStatusType string

const (
    StatusPending     EvaluationStatusType = "pending"
    StatusRunning     EvaluationStatusType = "running"
    StatusConsensus   EvaluationStatusType = "consensus_reached"
    StatusDivergent   EvaluationStatusType = "divergent"
    StatusFailed      EvaluationStatusType = "failed"
    StatusCancelled   EvaluationStatusType = "cancelled"
)

// EvaluationStatus represents the current status of an ongoing evaluation
type EvaluationStatus struct {
    ID               string               `json:"id"`
    Status           EvaluationStatusType `json:"status"`
    StartTime        time.Time            `json:"start_time"`
    CurrentRound     int                  `json:"current_round"`
    CompletedAgents  int                  `json:"completed_agents"`
    TotalAgents      int                  `json:"total_agents"`
    Error            string               `json:"error,omitempty"`
}
```

---

### 3. Consensus Engine Interface

**Location**: `pkg/consensus/engine.go`

```go
package consensus

import (
    "context"
    "magi/pkg/core"
)

// Engine defines the interface for consensus detection
type Engine interface {
    // DetectConsensus analyzes agent responses and determines consensus
    DetectConsensus(ctx context.Context, responses []core.AgentResponse) (*ConsensusResult, error)

    // Strategy returns the consensus strategy name
    Strategy() string
}

// ConsensusResult represents the result of consensus detection
type ConsensusResult struct {
    Status           ConsensusStatus `json:"status"`
    Confidence       float64         `json:"confidence"` // 0.0 - 1.0
    MajorityPosition string          `json:"majority_position,omitempty"`
    AgreementPoints  []string        `json:"agreement_points"`
    DivergentPoints  []string        `json:"divergent_points"`
    OutlierAgents    []string        `json:"outlier_agents,omitempty"`
    Reasoning        string          `json:"reasoning"` // Explanation of consensus decision
}

// ConsensusStatus represents the consensus state
type ConsensusStatus string

const (
    ConsensusReached  ConsensusStatus = "consensus_reached"
    Divergent         ConsensusStatus = "divergent"
    PartialConsensus  ConsensusStatus = "partial_consensus"
)
```

---

### 4. Discussion Manager Interface

**Location**: `pkg/discussion/manager.go`

```go
package discussion

import (
    "context"
    "magi/pkg/core"
    "magi/pkg/consensus"
)

// Manager orchestrates multi-round agent discussions
type Manager interface {
    // FacilitateDiscussion runs discussion rounds until consensus or max rounds
    FacilitateDiscussion(ctx context.Context, req DiscussionRequest) (*DiscussionResult, error)
}

// DiscussionRequest represents a request for facilitated discussion
type DiscussionRequest struct {
    Topic            string              `json:"topic"`
    Agents           []core.AgentConfig  `json:"agents"`
    InitialResponses []core.AgentResponse `json:"initial_responses"`
    MaxRounds        int                 `json:"max_rounds"`
    ConsensusEngine  consensus.Engine    `json:"-"` // Not serialized
}

// DiscussionResult represents the result of a discussion session
type DiscussionResult struct {
    Rounds           []DiscussionRound    `json:"rounds"`
    FinalConsensus   *consensus.ConsensusResult `json:"final_consensus"`
    PositionChanges  map[string][]string  `json:"position_changes"` // agent -> list of position shifts
    TotalRounds      int                  `json:"total_rounds"`
}

// DiscussionRound represents one round of discussion
type DiscussionRound struct {
    RoundNumber int                    `json:"round_number"`
    Responses   []core.AgentResponse   `json:"responses"`
    Consensus   *consensus.ConsensusResult `json:"consensus"`
}
```

---

## Configuration Schema (TOML)

**Location**: `config.example.toml`

```toml
# MAGI Configuration File

[general]
version = "1.0"
environment = "development"  # development | production

# Agent Configurations
[[agents]]
name = "conservative_agent"
provider = "openai"
model = "gpt-4-turbo"
system_prompt = "You are a conservative analyst. Prioritize risk assessment and provide cautious recommendations."
temperature = 0.3

[[agents]]
name = "creative_agent"
provider = "anthropic"
model = "claude-3-5-sonnet-20241022"
system_prompt = "You are a creative thinker. Explore novel possibilities and innovative solutions."
temperature = 0.9

[[agents]]
name = "balanced_agent"
provider = "google"
model = "gemini-pro"
system_prompt = "You are a balanced evaluator. Consider all perspectives objectively."
temperature = 0.6

# Consensus Configuration
[consensus]
strategy = "structured"  # structured | judge
threshold = 0.85  # 0.0 - 1.0
max_discussion_rounds = 3
enable_llm_judge = true  # Fallback to LLM judge for ambiguous cases

# Structured Output Schema (for consensus)
[consensus.structured_schema]
type = "object"
required = ["conclusion", "confidence", "reasoning"]

[consensus.structured_schema.properties.conclusion]
type = "string"
description = "The agent's final conclusion"

[consensus.structured_schema.properties.confidence]
type = "number"
description = "Confidence level from 0.0 to 1.0"

[consensus.structured_schema.properties.reasoning]
type = "array"
description = "List of reasoning steps"

# Execution Configuration
[execution]
timeout_per_agent = 60  # seconds
parallel = true
retry_on_failure = true
max_retries = 2
agent_pool_size = 10  # Max concurrent agents

# Provider API Keys (via environment variables)
[providers]
openai_api_key = "${OPENAI_API_KEY}"
anthropic_api_key = "${ANTHROPIC_API_KEY}"
google_api_key = "${GOOGLE_API_KEY}"
ollama_base_url = "${OLLAMA_BASE_URL:-http://localhost:11434}"

# Storage Configuration
[storage]
enable_cache = true
cache_backend = "memory"  # memory | sqlite
cache_ttl = 3600  # seconds
sqlite_path = "./magi-cache.db"

# Logging Configuration
[logging]
level = "info"  # debug | info | warn | error
format = "json"  # json | text
output = "stdout"  # stdout | file
file_path = "./logs/magi.log"

# CLI Configuration
[cli]
default_output_format = "text"  # text | json | markdown
colorize = true
show_progress = true

# Web Server Configuration (for web mode)
[web]
host = "0.0.0.0"
port = 8080
enable_cors = true
enable_websocket = true
max_concurrent_evaluations = 100
```

---

## L2 Pseudocode (SDD Methodology)

### Orchestrator.Evaluate (Auto-Approved)

**Location**: `pkg/core/orchestrator.go`

**Status**: Auto-Approved (Hive Mode)

```pseudocode
function Evaluate(ctx Context, req EvaluationRequest) -> (EvaluationResult, error):
    // Phase 1: Initialization
    evaluationID = generateUUID()
    startTime = now()
    logger.Info("Starting evaluation", evaluationID, req.Topic)

    // Phase 2: Validate configuration
    if len(req.Agents) < 2:
        return error("At least 2 agents required")

    for agent in req.Agents:
        err = validateAgentConfig(agent)
        if err != nil:
            return error("Invalid agent config: " + agent.Name)

    // Phase 3: Create agent pool with goroutines
    agentPool = NewAgentPool(req.Agents, timeout=req.Timeout)

    // Phase 4: Execute initial evaluation (parallel)
    responses, err = agentPool.ExecuteParallel(ctx, req.Topic)
    if err != nil:
        return error("Agent execution failed: " + err)

    // Filter out failed responses
    validResponses = filterValid(responses)
    if len(validResponses) < 2:
        return error("Insufficient valid responses")

    // Phase 5: Detect consensus
    consensusEngine = NewConsensusEngine(req.ConsensusStrategy)
    consensus, err = consensusEngine.DetectConsensus(ctx, validResponses)
    if err != nil:
        return error("Consensus detection failed: " + err)

    // Phase 6: Handle consensus outcome
    if consensus.Status == ConsensusReached:
        logger.Info("Consensus reached on round 0")
        return EvaluationResult{
            ID: evaluationID,
            Topic: req.Topic,
            AgentResponses: validResponses,
            ConsensusResult: consensus,
            DiscussionRounds: 0,
            TotalTime: now() - startTime,
            Status: StatusConsensus,
        }

    // Phase 7: Initiate discussion if no consensus
    if req.MaxDiscussionRounds > 0:
        discussionMgr = NewDiscussionManager()
        discussionReq = DiscussionRequest{
            Topic: req.Topic,
            Agents: req.Agents,
            InitialResponses: validResponses,
            MaxRounds: req.MaxDiscussionRounds,
            ConsensusEngine: consensusEngine,
        }

        discussionResult, err = discussionMgr.FacilitateDiscussion(ctx, discussionReq)
        if err != nil:
            logger.Error("Discussion failed", err)
        } else if discussionResult.FinalConsensus.Status == ConsensusReached:
            logger.Info("Consensus reached after discussion")
            return EvaluationResult{
                ID: evaluationID,
                Topic: req.Topic,
                AgentResponses: discussionResult.Rounds[last].Responses,
                ConsensusResult: discussionResult.FinalConsensus,
                DiscussionRounds: discussionResult.TotalRounds,
                TotalTime: now() - startTime,
                Status: StatusConsensus,
            }

    // Phase 8: Generate clarification questions if no consensus
    clarificationQuestions = generateClarificationQuestions(consensus.DivergentPoints)

    return EvaluationResult{
        ID: evaluationID,
        Topic: req.Topic,
        AgentResponses: validResponses,
        ConsensusResult: consensus,
        DiscussionRounds: discussionResult.TotalRounds,
        TotalTime: now() - startTime,
        ClarificationNeeded: true,
        ClarificationQuestions: clarificationQuestions,
        Status: StatusDivergent,
    }
```

---

### AgentPool.ExecuteParallel (Auto-Approved)

**Location**: `pkg/core/pool.go`

**Status**: Auto-Approved (Hive Mode)

```pseudocode
function ExecuteParallel(ctx Context, topic string) -> ([]AgentResponse, error):
    // Phase 1: Create channels
    responseChan = make(chan AgentResponse, len(agents))
    errorChan = make(chan error, len(agents))

    // Phase 2: Launch goroutines for each agent
    for agent in agents:
        go func(agent Agent):
            // Create timeout context
            agentCtx, cancel = context.WithTimeout(ctx, agent.Timeout)
            defer cancel()

            startTime = now()

            // Get provider
            provider, err = providerFactory.GetProvider(agent.Provider)
            if err != nil:
                errorChan <- error("Provider not found: " + agent.Provider)
                return

            // Build completion request
            req = CompletionRequest{
                Prompt: topic,
                SystemPrompt: agent.SystemPrompt,
                Model: agent.Model,
                Temperature: agent.Temperature,
                ResponseSchema: agent.StructuredSchema,  // If structured output enabled
            }

            // Call provider
            resp, err = provider.Complete(agentCtx, req)
            if err != nil:
                // Log error but don't fail entire evaluation
                logger.Error("Agent failed", agent.Name, err)
                errorChan <- err
                return
            }

            // Build agent response
            agentResp = AgentResponse{
                AgentName: agent.Name,
                Provider: agent.Provider,
                Model: agent.Model,
                ResponseText: resp.Text,
                Timestamp: now(),
                ExecutionTime: now() - startTime,
                TokensUsed: resp.TokensUsed,
                StructuredData: resp.StructuredData,
            }

            responseChan <- agentResp
        }(agent)

    // Phase 3: Collect responses with timeout
    responses = []AgentResponse{}
    errors = []error{}

    for i in range(len(agents)):
        select {
            case resp = <-responseChan:
                responses.append(resp)
            case err = <-errorChan:
                errors.append(err)
            case <-ctx.Done():
                return nil, error("Context cancelled")
        }

    // Phase 4: Return results (allow partial success)
    if len(responses) == 0:
        return nil, error("All agents failed")

    if len(errors) > 0:
        logger.Warn("Some agents failed", len(errors))

    return responses, nil
```

---

### ConsensusEngine.DetectConsensus (Structured Output) (Auto-Approved)

**Location**: `pkg/consensus/structured.go`

**Status**: Auto-Approved (Hive Mode)

```pseudocode
function DetectConsensus(ctx Context, responses []AgentResponse) -> (ConsensusResult, error):
    // Phase 1: Extract structured data
    conclusions = []string{}
    confidences = []float64{}
    reasoningLists = [][]string{}

    for resp in responses:
        if resp.StructuredData == nil:
            return error("Structured data missing for agent: " + resp.AgentName)

        conclusions.append(resp.StructuredData.Conclusion)
        confidences.append(resp.StructuredData.Confidence)
        reasoningLists.append(resp.StructuredData.Reasoning)

    // Phase 2: Compare conclusions (exact match)
    conclusionCounts = map[string]int{}
    for conclusion in conclusions:
        conclusionCounts[normalize(conclusion)]++

    // Find majority conclusion
    maxCount = 0
    majorityConclusion = ""
    for conclusion, count in conclusionCounts:
        if count > maxCount:
            maxCount = count
            majorityConclusion = conclusion

    // Phase 3: Calculate consensus metrics
    agreementRatio = float64(maxCount) / float64(len(responses))
    avgConfidence = average(confidences)

    // Phase 4: Determine consensus status
    if agreementRatio >= threshold:
        status = ConsensusReached
    } else if agreementRatio >= threshold * 0.6:
        status = PartialConsensus
    } else {
        status = Divergent
    }

    // Phase 5: Identify agreement and divergent points
    agreementPoints = findCommonReasoningPoints(reasoningLists)
    divergentPoints = findUniqueReasoningPoints(reasoningLists)

    // Phase 6: Identify outliers
    outliers = []string{}
    for i, conclusion in conclusions:
        if normalize(conclusion) != majorityConclusion:
            outliers.append(responses[i].AgentName)

    // Phase 7: Generate reasoning explanation
    reasoning = formatConsensusReasoning(status, agreementRatio, avgConfidence, majorityConclusion)

    return ConsensusResult{
        Status: status,
        Confidence: agreementRatio * avgConfidence,
        MajorityPosition: majorityConclusion,
        AgreementPoints: agreementPoints,
        DivergentPoints: divergentPoints,
        OutlierAgents: outliers,
        Reasoning: reasoning,
    }

// Helper: Normalize conclusion text for comparison
function normalize(text string) -> string:
    // Convert to lowercase
    text = toLower(text)
    // Remove punctuation
    text = removePunctuation(text)
    // Trim whitespace
    text = trim(text)
    return text

// Helper: Find common reasoning points across all agents
function findCommonReasoningPoints(reasoningLists [][]string) -> []string:
    // Count occurrences of each reasoning point
    reasoningCounts = map[string]int{}
    for reasoningList in reasoningLists:
        for reasoning in reasoningList:
            normalizedReasoning = normalize(reasoning)
            reasoningCounts[normalizedReasoning]++

    // Filter points mentioned by majority
    threshold = len(reasoningLists) / 2
    commonPoints = []string{}
    for reasoning, count in reasoningCounts:
        if count > threshold:
            commonPoints.append(reasoning)

    return commonPoints
```

---

### LLM Judge Fallback (Auto-Approved)

**Location**: `pkg/consensus/judge.go`

**Status**: Auto-Approved (Hive Mode)

```pseudocode
function JudgeConsensus(ctx Context, responses []AgentResponse) -> (ConsensusResult, error):
    // This is used when structured output comparison is ambiguous

    // Phase 1: Construct judge prompt
    prompt = buildJudgePrompt(responses)

    // Phase 2: Use a meta-judge LLM (e.g., GPT-4)
    judgeProvider = providerFactory.GetProvider("openai")

    judgeReq = CompletionRequest{
        Prompt: prompt,
        SystemPrompt: "You are an impartial judge evaluating whether AI agents have reached consensus. Analyze their responses objectively.",
        Model: "gpt-4-turbo",
        Temperature: 0.1,
        ResponseSchema: judgeResponseSchema,  // Structured output for judge
    }

    judgeResp, err = judgeProvider.Complete(ctx, judgeReq)
    if err != nil:
        return nil, error("Judge LLM failed: " + err)

    // Phase 3: Parse judge verdict
    verdict = judgeResp.StructuredData

    // Phase 4: Map verdict to ConsensusResult
    return ConsensusResult{
        Status: mapVerdictToStatus(verdict.Status),
        Confidence: verdict.Confidence,
        MajorityPosition: verdict.MajorityPosition,
        AgreementPoints: verdict.AgreementPoints,
        DivergentPoints: verdict.DivergentPoints,
        OutlierAgents: verdict.OutlierAgents,
        Reasoning: verdict.Reasoning,
    }

function buildJudgePrompt(responses []AgentResponse) -> string:
    prompt = "Evaluate whether the following AI agents have reached consensus:\n\n"

    for i, resp in responses:
        prompt += "Agent " + (i+1) + " (" + resp.AgentName + "):\n"
        prompt += "Conclusion: " + resp.StructuredData.Conclusion + "\n"
        prompt += "Confidence: " + resp.StructuredData.Confidence + "\n"
        prompt += "Reasoning: " + join(resp.StructuredData.Reasoning, "; ") + "\n\n"

    prompt += "Determine:\n"
    prompt += "1. Have they reached consensus? (consensus_reached | partial_consensus | divergent)\n"
    prompt += "2. What is the majority position?\n"
    prompt += "3. What points do they agree on?\n"
    prompt += "4. What points do they disagree on?\n"
    prompt += "5. Which agents are outliers?\n"
    prompt += "6. Provide reasoning for your judgment.\n"

    return prompt
```

---

### DiscussionManager.FacilitateDiscussion (Auto-Approved)

**Location**: `pkg/discussion/manager.go`

**Status**: Auto-Approved (Hive Mode)

```pseudocode
function FacilitateDiscussion(ctx Context, req DiscussionRequest) -> (DiscussionResult, error):
    rounds = []DiscussionRound{}
    currentResponses = req.InitialResponses

    // Phase 1: Iterative discussion loop
    for roundNum in range(1, req.MaxRounds + 1):
        logger.Info("Starting discussion round", roundNum)

        // Phase 2: Build discussion context from previous responses
        discussionContext = buildDiscussionContext(currentResponses, req.Topic)

        // Phase 3: Re-evaluate with enriched context
        agentPool = NewAgentPool(req.Agents, timeout=defaultTimeout)
        newResponses, err = agentPool.ExecuteParallel(ctx, discussionContext)
        if err != nil:
            logger.Error("Discussion round failed", roundNum, err)
            break
        }

        // Phase 4: Detect consensus on new responses
        consensus, err = req.ConsensusEngine.DetectConsensus(ctx, newResponses)
        if err != nil:
            logger.Error("Consensus detection failed", roundNum, err)
            break
        }

        // Phase 5: Record round
        round = DiscussionRound{
            RoundNumber: roundNum,
            Responses: newResponses,
            Consensus: consensus,
        }
        rounds.append(round)

        // Phase 6: Check if consensus reached
        if consensus.Status == ConsensusReached:
            logger.Info("Consensus reached in round", roundNum)
            return DiscussionResult{
                Rounds: rounds,
                FinalConsensus: consensus,
                PositionChanges: trackPositionChanges(req.InitialResponses, newResponses),
                TotalRounds: roundNum,
            }
        }

        // Phase 7: Update current responses for next round
        currentResponses = newResponses

    // Phase 8: Max rounds reached without consensus
    finalConsensus = rounds[len(rounds)-1].Consensus
    return DiscussionResult{
        Rounds: rounds,
        FinalConsensus: finalConsensus,
        PositionChanges: trackPositionChanges(req.InitialResponses, currentResponses),
        TotalRounds: len(rounds),
    }

function buildDiscussionContext(responses []AgentResponse, originalTopic string) -> string:
    context = "Original topic: " + originalTopic + "\n\n"
    context += "Previous round responses:\n\n"

    for i, resp in responses:
        context += "Agent " + (i+1) + " (" + resp.AgentName + ") said:\n"
        context += resp.ResponseText + "\n\n"

    context += "Based on the above perspectives, provide your updated analysis and conclusion.\n"
    context += "Consider the other agents' viewpoints and refine your position if warranted.\n"

    return context

function trackPositionChanges(initial []AgentResponse, final []AgentResponse) -> map[string][]string:
    changes = map[string][]string{}

    for i in range(len(initial)):
        agentName = initial[i].AgentName
        initialConclusion = initial[i].StructuredData.Conclusion
        finalConclusion = final[i].StructuredData.Conclusion

        if normalize(initialConclusion) != normalize(finalConclusion):
            changes[agentName] = []string{initialConclusion, finalConclusion}

    return changes
```

---

## CLI Design (Cobra)

### Command Structure

**Location**: `internal/cli/commands/`

```go
// Root command
$ magi [flags]

// Evaluate command
$ magi eval "Should we adopt microservices architecture?" [flags]
  --config, -c      Config file path (default: ~/.magi/config.toml)
  --output, -o      Output format: text|json|markdown (default: text)
  --output-file     Save output to file
  --agents, -a      Override agent count (default: from config)
  --rounds, -r      Max discussion rounds (default: 3)
  --strategy        Consensus strategy: structured|judge (default: structured)
  --verbose, -v     Verbose output
  --no-color        Disable colored output

// Config commands
$ magi config validate              # Validate config file
$ magi config show                  # Display current config
$ magi config init                  # Initialize default config

// Version command
$ magi version                      # Show version info
```

---

## Web API Design (Gin + WebSocket)

### REST Endpoints

**Base URL**: `http://localhost:8080/api/v1`

#### POST /evaluate

Create a new evaluation.

**Request**:
```json
{
  "topic": "Should we adopt microservices?",
  "agents": [
    {
      "name": "agent1",
      "provider": "openai",
      "model": "gpt-4-turbo",
      "system_prompt": "...",
      "temperature": 0.5
    }
  ],
  "consensus_strategy": "structured",
  "max_discussion_rounds": 3
}
```

**Response** (202 Accepted):
```json
{
  "evaluation_id": "eval-123abc",
  "status": "pending",
  "websocket_url": "ws://localhost:8080/api/v1/ws/eval-123abc"
}
```

---

#### GET /status/:id

Get evaluation status.

**Response**:
```json
{
  "id": "eval-123abc",
  "status": "running",
  "start_time": "2026-02-16T10:00:00Z",
  "current_round": 0,
  "completed_agents": 2,
  "total_agents": 3
}
```

---

#### GET /result/:id

Get evaluation result (when complete).

**Response**:
```json
{
  "id": "eval-123abc",
  "topic": "Should we adopt microservices?",
  "agent_responses": [...],
  "consensus_result": {...},
  "discussion_rounds": 0,
  "total_time": "15.5s",
  "status": "consensus_reached"
}
```

---

### WebSocket Endpoint

**URL**: `ws://localhost:8080/api/v1/ws/:evaluation_id`

Real-time updates during evaluation.

**Message Format**:
```json
{
  "type": "agent_started" | "agent_completed" | "consensus_detected" | "round_completed" | "evaluation_completed",
  "timestamp": "2026-02-16T10:00:05Z",
  "data": {
    // Type-specific data
  }
}
```

**Example Messages**:

```json
// Agent started
{
  "type": "agent_started",
  "timestamp": "2026-02-16T10:00:05Z",
  "data": {
    "agent_name": "conservative_agent",
    "provider": "openai",
    "model": "gpt-4-turbo"
  }
}

// Agent completed
{
  "type": "agent_completed",
  "timestamp": "2026-02-16T10:00:15Z",
  "data": {
    "agent_name": "conservative_agent",
    "response_text": "...",
    "execution_time": "10.2s",
    "tokens_used": 450
  }
}

// Evaluation completed
{
  "type": "evaluation_completed",
  "timestamp": "2026-02-16T10:00:35Z",
  "data": {
    "evaluation_id": "eval-123abc",
    "status": "consensus_reached",
    "result": {...}
  }
}
```

---

## Provider Implementations

### OpenAI Provider

**Location**: `pkg/providers/openai.go`

```go
package providers

import (
    "context"
    "fmt"
    "github.com/sashabaranov/go-openai"
)

type OpenAIProvider struct {
    client *openai.Client
    apiKey string
}

func NewOpenAIProvider(apiKey string) *OpenAIProvider {
    return &OpenAIProvider{
        client: openai.NewClient(apiKey),
        apiKey: apiKey,
    }
}

// Pseudocode for Complete method (Auto-Approved):
//
// function Complete(ctx Context, req CompletionRequest) -> (CompletionResponse, error):
//     // Build OpenAI chat completion request
//     messages = []openai.ChatCompletionMessage{
//         {Role: "system", Content: req.SystemPrompt},
//         {Role: "user", Content: req.Prompt},
//     }
//
//     chatReq = openai.ChatCompletionRequest{
//         Model: req.Model,
//         Messages: messages,
//         Temperature: req.Temperature,
//         MaxTokens: req.MaxTokens,
//     }
//
//     // Add structured output if schema provided
//     if req.ResponseSchema != nil:
//         chatReq.ResponseFormat = openai.ResponseFormat{
//             Type: "json_schema",
//             JSONSchema: convertSchemaToOpenAI(req.ResponseSchema),
//         }
//
//     // Call OpenAI API
//     startTime = now()
//     resp, err = client.CreateChatCompletion(ctx, chatReq)
//     responseTime = now() - startTime
//
//     if err != nil:
//         return nil, wrapProviderError(err)
//
//     // Extract response
//     content = resp.Choices[0].Message.Content
//     tokensUsed = resp.Usage.TotalTokens
//
//     // Parse structured data if applicable
//     var structuredData interface{}
//     if req.ResponseSchema != nil:
//         structuredData, err = parseJSONResponse(content, req.ResponseSchema)
//         if err != nil:
//             return nil, fmt.Errorf("failed to parse structured response: %w", err)
//
//     return CompletionResponse{
//         Text: content,
//         Model: resp.Model,
//         TokensUsed: tokensUsed,
//         FinishReason: string(resp.Choices[0].FinishReason),
//         ResponseTime: responseTime,
//         StructuredData: structuredData,
//     }, nil
```

---

### Anthropic Provider

**Location**: `pkg/providers/anthropic.go`

```go
package providers

// Pseudocode for Complete method (Auto-Approved):
//
// function Complete(ctx Context, req CompletionRequest) -> (CompletionResponse, error):
//     // Build Anthropic messages API request
//     // Note: Anthropic uses different API structure than OpenAI
//
//     client = anthropic.NewClient(apiKey)
//
//     messages = []anthropic.Message{
//         {Role: "user", Content: req.Prompt},
//     }
//
//     apiReq = anthropic.MessagesRequest{
//         Model: req.Model,
//         Messages: messages,
//         SystemPrompt: req.SystemPrompt,
//         Temperature: req.Temperature,
//         MaxTokens: req.MaxTokens,
//     }
//
//     // Call Anthropic API
//     startTime = now()
//     resp, err = client.CreateMessage(ctx, apiReq)
//     responseTime = now() - startTime
//
//     if err != nil:
//         return nil, wrapProviderError(err)
//
//     // Extract response
//     content = resp.Content[0].Text
//     tokensUsed = resp.Usage.InputTokens + resp.Usage.OutputTokens
//
//     return CompletionResponse{
//         Text: content,
//         Model: resp.Model,
//         TokensUsed: tokensUsed,
//         FinishReason: string(resp.StopReason),
//         ResponseTime: responseTime,
//     }, nil
```

---

## Technical Decisions

### Decision 1: Go vs Python

**Choice**: Go 1.22+

**Rationale**:
- **Concurrency**: Native goroutines and channels for parallel agent execution
- **Performance**: Compiled language, faster than Python for I/O-heavy workloads
- **Deployment**: Single binary, easy distribution, no dependency hell
- **Type Safety**: Strong static typing reduces runtime errors
- **Unified Backend**: Same codebase for CLI and Web (no separate backend)

**Trade-offs**:
- Less mature AI SDK ecosystem compared to Python
- Steeper learning curve for AI developers
- Some providers lack official Go SDKs (need community libraries)

---

### Decision 2: Structured Output + LLM Judge

**Choice**: Hybrid consensus strategy

**Rationale**:
- **Structured Output (Primary)**: Fast, deterministic, low cost
  - Agents respond with JSON schema (conclusion, confidence, reasoning)
  - Exact comparison of structured fields
  - No additional API calls for consensus detection
- **LLM Judge (Fallback)**: Handles ambiguous cases
  - When structured comparison is inconclusive (e.g., 33% split)
  - Meta-judge LLM evaluates semantic similarity
  - More accurate but adds cost and latency

**Implementation**:
```go
if structuredConsensus.Confidence < 0.7 {
    // Fall back to LLM judge
    judgeConsensus = llmJudge.Evaluate(responses)
}
```

**Cost Analysis**:
- Structured only: $0 per consensus check
- LLM judge: ~$0.01 per check (GPT-4 with ~1K tokens)
- Hybrid: LLM judge used in ~10-20% of cases

---

### Decision 3: TOML Configuration

**Choice**: TOML with Viper

**Rationale**:
- **Human-Friendly**: More readable than JSON, simpler than YAML
- **Type Safety**: Clearer type distinctions (strings vs numbers)
- **Comments**: Native support for inline documentation
- **Viper Integration**: Hot-reload support, environment variable merging

**Alternative Considered**: YAML
- Rejected due to complexity (nested structures, indentation issues)

---

### Decision 4: Gin Web Framework

**Choice**: Gin for HTTP + WebSocket

**Rationale**:
- **Performance**: Fastest Go web framework (benchmarks)
- **WebSocket Support**: Native support via gorilla/websocket integration
- **Middleware**: Rich ecosystem (CORS, logging, auth, etc.)
- **Simplicity**: Minimal boilerplate, similar to Express.js

**Alternative Considered**: Fiber, Echo
- Gin chosen for maturity and community support

---

### Decision 5: Cobra + Viper for CLI

**Choice**: Cobra for commands, Viper for config

**Rationale**:
- **Industry Standard**: Used by kubectl, docker, gh CLI
- **Auto-Generated Help**: Commands and flags automatically documented
- **Config Binding**: Seamless integration with Viper
- **Subcommands**: Clean structure for `magi eval`, `magi config`, etc.

---

### Decision 6: Goroutines + Channels vs Worker Pool

**Choice**: Dynamic goroutine pool with channels

**Rationale**:
- **Simplicity**: One goroutine per agent, collected via channels
- **Scalability**: Go runtime handles scheduling efficiently
- **Timeout Handling**: Context cancellation works naturally
- **No Overhead**: No need for external worker pool library

**Implementation Pattern**:
```go
for _, agent := range agents {
    go func(a Agent) {
        resp, err := a.Execute(ctx, topic)
        responseChan <- resp
    }(agent)
}
```

---

## Error Handling Strategy

### Error Types

```go
package core

import "errors"

var (
    // Configuration errors
    ErrInvalidConfig       = errors.New("invalid configuration")
    ErrMissingAPIKey       = errors.New("API key not found")
    ErrUnsupportedProvider = errors.New("unsupported provider")

    // Execution errors
    ErrAgentTimeout        = errors.New("agent execution timeout")
    ErrInsufficientAgents  = errors.New("insufficient valid agent responses")
    ErrConsensusTimeout    = errors.New("consensus detection timeout")

    // Provider errors
    ErrRateLimitExceeded   = errors.New("provider rate limit exceeded")
    ErrInvalidModel        = errors.New("invalid model specified")
    ErrAPIError            = errors.New("provider API error")
)
```

### Graceful Degradation

```pseudocode
// Allow partial success: If 2/3 agents succeed, continue
if len(validResponses) >= minRequiredAgents:
    proceed_with_consensus(validResponses)
else:
    return error("Insufficient valid responses")

// Retry logic for transient failures
for attempt in range(maxRetries):
    resp, err = provider.Complete(ctx, req)
    if err == nil:
        return resp
    if isRetryable(err):
        wait(exponentialBackoff(attempt))
        continue
    else:
        return err
```

---

## Testing Strategy

### Unit Tests

**Coverage Target**: >= 80%

**Key Test Files**:
- `pkg/core/orchestrator_test.go` - Orchestrator logic
- `pkg/consensus/structured_test.go` - Consensus detection
- `pkg/providers/openai_test.go` - Provider implementations
- `pkg/discussion/manager_test.go` - Discussion orchestration

**Mocking Strategy**:
```go
// Mock provider for testing
type MockProvider struct {
    responses []*CompletionResponse
    errors    []error
    callCount int
}

func (m *MockProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
    if m.callCount >= len(m.responses) {
        return nil, m.errors[m.callCount]
    }
    resp := m.responses[m.callCount]
    m.callCount++
    return resp, nil
}
```

---

### Integration Tests

**Test Scenarios**:
1. End-to-end evaluation with mock providers
2. CLI command execution
3. Web API endpoint tests
4. WebSocket communication
5. Configuration loading and validation

**Test File**: `test/integration_test.go`

---

### Load Testing

**Tool**: `vegeta` (Go-based load testing)

**Scenarios**:
- 100 concurrent evaluations (3 agents each)
- Measure: latency, throughput, memory usage
- Target: < 30s per evaluation, < 1GB memory

---

## Development Roadmap

### Milestone 1: Core Foundation (Weeks 1-2)

**Goal**: Working orchestrator with provider abstraction

**Tasks**:
1. Project setup: `go mod init`, directory structure
2. Define core interfaces (Provider, Orchestrator, ConsensusEngine)
3. Implement data models (`models.go`)
4. Implement OpenAI provider
5. Implement Anthropic provider
6. Implement agent pool with goroutines
7. Implement basic orchestrator
8. Unit tests for core components

**Deliverables**:
- `pkg/core` package functional
- 2 providers working (OpenAI, Anthropic)
- Test coverage >= 70%

---

### Milestone 2: Consensus & Discussion (Week 3)

**Goal**: Consensus detection and discussion rounds

**Tasks**:
1. Implement structured output consensus engine
2. Implement LLM judge fallback
3. Implement discussion manager
4. Add Google Gemini provider
5. Add Ollama provider
6. Comprehensive testing

**Deliverables**:
- Full consensus detection working
- Discussion rounds functional
- 4 providers supported
- Test coverage >= 80%

---

### Milestone 3: CLI Tool (Week 4)

**Goal**: Production-ready CLI

**Tasks**:
1. Implement Cobra command structure
2. Implement Viper config loading
3. Implement output formatters (text, JSON, Markdown)
4. Add progress indicators
5. Add colored output (fatih/color)
6. Write CLI documentation
7. Integration tests

**Deliverables**:
- `magi eval` command working
- Config file support
- Multiple output formats
- User documentation

---

### Milestone 4: Web API (Week 5)

**Goal**: REST API + WebSocket support

**Tasks**:
1. Implement Gin server setup
2. Implement REST endpoints
3. Implement WebSocket handler
4. Add middleware (logging, CORS)
5. Add request validation
6. OpenAPI documentation
7. Integration tests

**Deliverables**:
- Web server running on port 8080
- All REST endpoints functional
- WebSocket real-time updates
- API documentation (OpenAPI spec)

---

### Milestone 5: Polish & Release (Week 6)

**Goal**: Production-ready v1.0

**Tasks**:
1. Comprehensive error handling
2. Security audit (API key handling, input validation)
3. Performance optimization
4. Load testing
5. Documentation polish
6. CI/CD setup (GitHub Actions)
7. Release v1.0 binary

**Deliverables**:
- Binary releases for Linux, macOS, Windows
- Full documentation
- CI/CD pipeline
- v1.0 release tag

---

## File Creation Plan

### Phase 1: Core Engine (21 files)

1. `go.mod` - Go module definition
2. `go.sum` - Dependency checksums
3. `Makefile` - Build automation
4. `pkg/core/models.go` - Core data types
5. `pkg/core/orchestrator.go` - Orchestrator implementation
6. `pkg/core/agent.go` - Agent definition
7. `pkg/core/pool.go` - Agent pool manager
8. `pkg/core/errors.go` - Custom errors
9. `pkg/providers/provider.go` - Provider interface
10. `pkg/providers/openai.go` - OpenAI implementation
11. `pkg/providers/anthropic.go` - Anthropic implementation
12. `pkg/providers/google.go` - Google Gemini implementation
13. `pkg/providers/ollama.go` - Ollama implementation
14. `pkg/providers/factory.go` - Provider factory
15. `pkg/consensus/engine.go` - Consensus interface
16. `pkg/consensus/structured.go` - Structured output strategy
17. `pkg/consensus/judge.go` - LLM judge strategy
18. `pkg/consensus/schema.go` - Response schemas
19. `pkg/discussion/manager.go` - Discussion manager
20. `pkg/discussion/context.go` - Context builder
21. `pkg/logger/logger.go` - Zap logger wrapper

---

### Phase 2: Configuration (5 files)

22. `pkg/config/config.go` - Config structures
23. `pkg/config/loader.go` - Viper-based loader
24. `pkg/config/validator.go` - Config validation
25. `config.example.toml` - Example configuration
26. `configs/development.toml` - Dev config

---

### Phase 3: CLI (7 files)

27. `cmd/cli/main.go` - CLI entry point
28. `internal/cli/commands/root.go` - Root command
29. `internal/cli/commands/eval.go` - Evaluate command
30. `internal/cli/commands/config.go` - Config commands
31. `internal/cli/output/text.go` - Text formatter
32. `internal/cli/output/json.go` - JSON formatter
33. `internal/cli/output/markdown.go` - Markdown formatter

---

### Phase 4: Web API (8 files)

34. `cmd/web/main.go` - Web server entry point
35. `internal/web/handlers/evaluate.go` - Evaluate handler
36. `internal/web/handlers/status.go` - Status handler
37. `internal/web/handlers/ws.go` - WebSocket handler
38. `internal/web/middleware/logging.go` - Request logging
39. `internal/web/models/requests.go` - Request models
40. `api/openapi.yaml` - OpenAPI spec
41. `api/schemas/agent_response.json` - Response schema

---

### Phase 5: Storage & Utilities (5 files)

42. `pkg/storage/cache.go` - Cache interface
43. `pkg/storage/memory.go` - In-memory cache
44. `pkg/storage/sqlite.go` - SQLite cache
45. `scripts/build.sh` - Build script
46. `scripts/test.sh` - Test script

---

### Phase 6: Testing & Documentation (5 files)

47. `test/integration_test.go` - Integration tests
48. `test/fixtures/sample_configs.toml` - Test fixtures
49. `README.md` - Project README
50. `docs/configuration.md` - Config guide
51. `docs/providers.md` - Provider guide

---

**Total Files**: 51 files (new project)

---

## Dependencies (go.mod)

```go
module github.com/yourusername/magi

go 1.22

require (
    github.com/spf13/cobra v1.8.0          // CLI framework
    github.com/spf13/viper v1.18.2         // Configuration management
    github.com/gin-gonic/gin v1.10.0       // Web framework
    github.com/gorilla/websocket v1.5.1    // WebSocket support
    github.com/sashabaranov/go-openai v1.20.4  // OpenAI SDK
    github.com/anthropics/anthropic-sdk-go v0.1.0  // Anthropic SDK (community)
    github.com/google/generative-ai-go v0.5.0  // Google Gemini SDK
    go.uber.org/zap v1.27.0                // Structured logging
    github.com/google/uuid v1.6.0          // UUID generation
    github.com/fatih/color v1.16.0         // Terminal colors
    github.com/stretchr/testify v1.9.0     // Testing utilities
    github.com/mattn/go-sqlite3 v1.14.22   // SQLite driver (optional)
)
```

---

## Security Considerations

### API Key Management

1. **Environment Variables**: Primary method
   ```bash
   export OPENAI_API_KEY="sk-..."
   export ANTHROPIC_API_KEY="sk-ant-..."
   ```

2. **Config File References**: Use `${VAR}` syntax, never store keys directly
   ```toml
   [providers]
   openai_api_key = "${OPENAI_API_KEY}"
   ```

3. **Validation**: Check keys are present before execution
   ```go
   if apiKey == "" {
       return ErrMissingAPIKey
   }
   ```

---

### Input Validation

1. **Prompt Injection Prevention**:
   ```go
   func sanitizeInput(input string) string {
       // Remove control characters
       // Limit length (e.g., 10,000 chars)
       // Escape special characters
       return sanitized
   }
   ```

2. **Config Validation**:
   ```go
   func validateConfig(cfg *Config) error {
       if len(cfg.Agents) < 2 {
           return errors.New("at least 2 agents required")
       }
       // Validate temperature range, timeout values, etc.
   }
   ```

---

### Rate Limiting

```go
// Implement token bucket for provider calls
type RateLimiter struct {
    tokens int
    maxTokens int
    refillRate time.Duration
}

func (r *RateLimiter) Acquire(ctx context.Context) error {
    if r.tokens > 0 {
        r.tokens--
        return nil
    }
    // Wait for refill or context cancellation
    select {
    case <-time.After(r.refillRate):
        r.tokens = r.maxTokens
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

---

## Performance Optimization

### Goroutine Pool Sizing

```go
// Limit concurrent agents to prevent resource exhaustion
const maxConcurrentAgents = 10

func (p *AgentPool) ExecuteParallel(ctx context.Context, topic string) ([]AgentResponse, error) {
    sem := make(chan struct{}, maxConcurrentAgents)
    // Use semaphore to limit concurrency
    for _, agent := range p.agents {
        sem <- struct{}{} // Acquire
        go func(a Agent) {
            defer func() { <-sem }() // Release
            // Execute agent
        }(agent)
    }
}
```

---

### Response Caching

```go
// Cache agent responses to avoid redundant API calls
type Cache interface {
    Get(key string) (*CompletionResponse, error)
    Set(key string, resp *CompletionResponse, ttl time.Duration) error
}

// Cache key: hash(prompt + model + temperature)
cacheKey := generateCacheKey(req.Prompt, req.Model, req.Temperature)
if cached, err := cache.Get(cacheKey); err == nil {
    return cached, nil
}
```

---

### Memory Management

```go
// Use sync.Pool for temporary objects
var responsePool = sync.Pool{
    New: func() interface{} {
        return &CompletionResponse{}
    },
}

func getResponse() *CompletionResponse {
    return responsePool.Get().(*CompletionResponse)
}

func putResponse(resp *CompletionResponse) {
    responsePool.Put(resp)
}
```

---

## Monitoring & Observability

### Structured Logging (Zap)

```go
logger.Info("Agent execution started",
    zap.String("agent_name", agent.Name),
    zap.String("provider", agent.Provider),
    zap.String("model", agent.Model),
    zap.String("evaluation_id", evalID),
)

logger.Error("Agent execution failed",
    zap.String("agent_name", agent.Name),
    zap.Error(err),
    zap.Duration("elapsed", time.Since(startTime)),
)
```

---

### Metrics Collection

```go
type Metrics struct {
    TotalEvaluations   int64
    SuccessfulEvaluations int64
    FailedEvaluations  int64
    AverageResponseTime time.Duration
    TotalTokensUsed    int64
    TotalCost         float64
}

// Track per-provider metrics
type ProviderMetrics struct {
    Provider        string
    CallCount       int64
    FailureCount    int64
    AverageLatency  time.Duration
    TotalTokens     int64
}
```

---

### Cost Tracking

```go
// Track token usage and estimate costs
type CostTracker struct {
    pricing map[string]float64 // model -> cost per 1K tokens
}

func (c *CostTracker) CalculateCost(model string, tokens int) float64 {
    pricePerK := c.pricing[model]
    return float64(tokens) / 1000.0 * pricePerK
}

// Example pricing
var defaultPricing = map[string]float64{
    "gpt-4-turbo":                0.01,  // $0.01 per 1K tokens
    "claude-3-5-sonnet-20241022": 0.003, // $0.003 per 1K tokens
    "gemini-pro":                 0.0005, // $0.0005 per 1K tokens
}
```

---

## Risk Assessment

| Risk | Impact | Mitigation | Status |
|------|--------|-----------|--------|
| API rate limits during parallel execution | High | Implement rate limiter, queue system | Auto-Approved |
| Token costs exceed budget | Medium | Cost tracking, usage alerts, local model fallback | Auto-Approved |
| Goroutine leaks cause memory issues | High | Proper context cancellation, timeout handling | Auto-Approved |
| Provider API changes break adapters | Medium | Version pin dependencies, integration tests | Auto-Approved |
| Consensus algorithm false positives | High | Configurable strategies, LLM judge fallback | Auto-Approved |
| Security: API key leakage | Critical | Environment variables only, input validation | Auto-Approved |
| Structured output parsing failures | Medium | Schema validation, fallback to text parsing | Auto-Approved |

---

## Success Criteria

### Functional Requirements

- Successfully run 3-agent evaluation end-to-end
- Detect consensus using structured output
- Handle agent failures gracefully (partial success)
- Support 4+ providers (OpenAI, Anthropic, Google, Ollama)
- CLI: `magi eval "topic"` works with default config
- Web: POST /evaluate returns evaluation ID
- WebSocket: Real-time status updates

---

### Non-Functional Requirements

- **Performance**:
  - CLI startup: < 500ms
  - Evaluation: < 30s for 3 agents (provider-dependent)
  - Memory: < 100MB baseline, < 500MB during evaluation
  - Concurrent evaluations: 100+ (web mode)

- **Reliability**:
  - Test coverage: >= 80%
  - Graceful degradation: 2/3 agents sufficient
  - Retry logic: Exponential backoff for transient failures

- **Security**:
  - No API keys in config files
  - Input sanitization
  - Rate limiting per provider

---

### User Experience

- **CLI**:
  - Installation: Single binary download
  - First run: < 5 minutes with example config
  - Clear error messages
  - Progress indicators for long-running evaluations

- **Web**:
  - API response: < 100ms (non-blocking)
  - WebSocket latency: < 100ms
  - OpenAPI documentation

---

## Next Steps

**Phase**: Auto-Approved (Hive Mode)

1. **User Confirmation**: Review and approve this architecture
2. **Execution**: Proceed with Milestone 1 (Core Foundation)
3. **Agent Selection**: Use @dev agent for implementation

**Recommended Execution Agent**: @dev (or @tdd for test-driven approach)

**Input for Execution Agent**:
- Requirements: `.agents/outputs/pm.md`
- Architecture: `.agents/outputs/arch.md` (this file)
- Start with: Milestone 1 - Core Foundation

---

**Generated by**: @arch autonomous architecture design (Go implementation)
**Status**: Auto-Approved (Hive Mode)
**Date**: 2026-02-16

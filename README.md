# MAGI - Multi-Agent Consensus Evaluation System

MAGI is a multi-agent consensus evaluation system that calls N agents (default 3) simultaneously to evaluate a topic. Each agent can have different provider, model, and prompt. Agents must reach consensus before reporting a conclusion.

## Architecture

- **Language**: Go 1.22+
- **Module**: `magi`
- **Concurrency**: Goroutines + Channels
- **Consensus**: Structured Output + LLM Judge
- **Providers**: OpenAI, Anthropic, Google, Ollama

## Project Status

**Current Milestone**: 3.5 - Core Enhancements ✅ **COMPLETE**

### Milestone 1: Core Foundation ✅ (Stages 7/7)

- ✅ **Stage 1**: Project Setup + Core Types
  - Go module initialized
  - Core data models (EvaluationRequest, EvaluationResult, AgentConfig, etc.)
  - Custom error types
  - 12/12 tests passing

- ✅ **Stage 2**: Provider Interface + Factory
  - Provider interface defined
  - Factory pattern with registry
  - Thread-safe provider management
  - 6/6 tests passing

- ✅ **Stage 3**: OpenAI Provider Adapter
  - REST API implementation (no SDK)
  - Structured output support
  - Error handling and timeouts
  - 4/4 tests passing

- ✅ **Stage 4**: Anthropic Provider Adapter
  - REST API implementation
  - Structured output via system prompt
  - Comprehensive error handling
  - 4/4 tests passing

- ✅ **Stage 5**: Config Management
  - TOML-based configuration
  - Config validation
  - Default config support
  - 11/11 tests passing

- ✅ **Stage 6**: Logger
  - Zap wrapper with structured logging
  - Development vs production mode
  - Global logger instance
  - 7/7 tests passing

- ✅ **Stage 7**: Agent Pool + Orchestrator
  - Parallel agent execution with goroutines + channels
  - Orchestrator interface implementation
  - Evaluation lifecycle management
  - GetStatus() and Cancel() support
  - 12/12 tests passing

**Milestone 1 Total**: 52 tests passing | 82.8% average coverage

### Milestone 2: Consensus & Discussion ✅ (Stages 5/5)

- ✅ **Stage 1**: Structured Consensus Engine
  - Similarity-based consensus detection
  - Confidence scoring and thresholds
  - Agreement/divergent point identification
  - 12/12 tests passing

- ✅ **Stage 2**: LLM Judge Fallback
  - Provider-agnostic LLM-based judging
  - Structured prompt engineering
  - Error handling and retries
  - 9/9 tests passing

- ✅ **Stage 3**: Hybrid Consensus Engine
  - Structured first, judge fallback
  - Cost-optimized strategy
  - Combined reasoning
  - 7/7 tests passing

- ✅ **Stage 4**: Discussion Manager
  - Multi-round discussion orchestration
  - Context building for agents
  - Clarification question generation
  - 12/12 tests passing

- ✅ **Stage 5**: Orchestrator Integration
  - Complete evaluation flow (Phases 1-7)
  - End-to-end integration tests
  - Import cycle resolution via DI
  - 6/6 tests passing

**Milestone 2 Total**: 45 new tests | 91.4% consensus, 88.0% discussion coverage

**Milestone 3**: CLI Tool ✅ (Stages 6/6)

- ✅ **Stage 1**: Cobra CLI Foundation
  - Root command with global flags
  - Viper configuration integration
  - Logger initialization
  - 7/7 tests passing

- ✅ **Stage 2**: Eval Command
  - Topic evaluation via CLI
  - Flag-based configuration override
  - Orchestrator integration
  - 7/7 tests passing

- ✅ **Stage 3**: Output Formatters
  - Text formatter (with colors)
  - JSON formatter (pretty-print)
  - Markdown formatter
  - 17/17 tests passing

- ✅ **Stage 4**: Config & Providers Commands
  - config init/validate/show
  - providers list/test
  - 6/6 tests passing

- ✅ **Stage 5**: Integration Tests
  - CLI build verification
  - Help command tests
  - Config initialization tests
  - 3/3 tests passing

- ✅ **Stage 6**: Documentation
  - CLI user guide (docs/cli.md)
  - README updates
  - Usage examples

**Milestone 3 Total**: 40 new tests | CLI fully functional

### Milestone 3.5: Core Enhancements ✅ (Stages 3/3)

- ✅ **Stage 1**: Observability Layer
  - Per-agent, per-round observation tracking (`ObservationTimeline`)
  - Position change detection and convergence metrics
  - Automatic recording during orchestration
  - 13/13 tests passing

- ✅ **Stage 2**: Divergence Continuation
  - Auto-trigger extra discussion rounds on divergent consensus
  - Minority position analysis and confidence spread tracking
  - Stalling detection (stops if convergence plateaus)
  - Opt-in via `ContinuationConfig` (nil = disabled, backward compatible)
  - 19/19 tests passing

- ✅ **Stage 3**: Per-Agent Enriched Context
  - Personalized discussion prompts per agent with history and peer analysis
  - Outlier awareness: agents who diverge from majority get tailored guidance
  - Template-driven context rendering with adaptive guidance sections
  - Auto-activates when observation timeline exists
  - 16/16 tests passing + integration tests

**Milestone 3.5 Total**: 48+ new tests | All enhancements backward-compatible

**Project Total**: 185+ tests passing | Full CLI + Core Enhancements

### Next Milestone

**Milestone 4**: Web API (Planned)
- REST API with Gin framework
- WebSocket support for real-time updates
- OpenAPI documentation
- Web UI integration

## Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/magi.git
cd magi

# Build CLI
go build -o magi ./cmd/cli

# Or install globally
go install ./cmd/cli

# Run tests
go test ./...
```

## Quick Start (CLI)

1. **Initialize configuration**:

```bash
magi config init
```

2. **Set API keys**:

```bash
export OPENAI_API_KEY="sk-..."
export ANTHROPIC_API_KEY="sk-ant-..."
```

3. **Validate configuration**:

```bash
magi config validate
```

4. **Run your first evaluation**:

```bash
magi eval "Should we adopt microservices architecture?"
```

For detailed CLI documentation, see [docs/cli.md](docs/cli.md).

### Using Ollama (Local LLM)

MAGI supports Ollama for running local LLMs without API keys:

1. **Install and start Ollama**:

```bash
# Install Ollama (see https://ollama.ai)
curl https://ollama.ai/install.sh | sh

# Pull a model
ollama pull llama3.2

# Ollama runs on http://localhost:11434 by default
```

2. **Configure Ollama in config.toml**:

```toml
[[agents]]
name = "local_agent"
provider = "ollama"
model = "llama3.2"
system_prompt = "You are a helpful local AI assistant."
temperature = 0.7

[providers]
ollama_base_url = "http://localhost:11434"  # Optional, this is the default
```

3. **Run evaluation with Ollama**:

```bash
magi eval "What is the capital of France?"
```

**Supported Ollama Models**: llama3.2, mistral, qwen2.5, gemma2

**Note**: Ollama provider requires Ollama 0.1.0+ for JSON mode support.

## CLI Usage

### Basic Evaluation

```bash
# Text output (default)
magi eval "What database should we use for our app?"

# JSON output
magi eval "Security best practices" --format json

# Markdown output
magi eval "Architecture recommendations" --format markdown > report.md
```

### Advanced Options

```bash
# Custom consensus threshold
magi eval "Critical decision" --consensus-threshold 0.95

# Limit discussion rounds
magi eval "Quick decision" --max-rounds 1

# Use fewer agents for faster response
magi eval "Simple question" --agents 2

# JSON output with full observability data
magi eval "Architecture decision" --format json --detail
```

### Configuration Management

```bash
# List available providers
magi providers list

# Test provider connectivity
magi providers test ollama  # or openai, anthropic, gemini

# Show current configuration
magi config show
```

## Testing

Run all tests:

```bash
go test ./...
```

Run tests with coverage:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Project Structure

```
magi/
├── pkg/
│   ├── core/          # Core business logic (pool, orchestrator, models, errors)
│   │   ├── observation.go   # M3.5: Observation data structures
│   │   ├── observer.go      # M3.5: ObservationRecorder
│   │   └── divergence.go    # M3.5: DivergenceAnalyzer, DivergenceContinuator
│   ├── providers/     # AI provider adapters (OpenAI, Anthropic, Gemini)
│   ├── config/        # Configuration management (TOML + Viper)
│   ├── logger/        # Structured logging (Zap wrapper)
│   ├── consensus/     # Consensus detection (structured, judge, hybrid)
│   └── discussion/    # Discussion management (manager, context, enriched_context)
├── cmd/
│   ├── cli/          # CLI application
│   └── web/          # Web server (Milestone 4 - Planned)
├── internal/
│   ├── cli/          # CLI-specific logic
│   └── web/          # Web-specific logic
├── config.example.toml
├── MILESTONE1_SUMMARY.md
├── MILESTONE2_SUMMARY.md
└── README.md
```

## Development

### TDD Workflow

This project follows Test-Driven Development:

1. **Red**: Write failing tests
2. **Green**: Write minimal implementation to pass tests
3. **Refactor**: Improve code quality while keeping tests green

### Running Individual Package Tests

```bash
# Test core package
go test ./pkg/core/... -v

# Test providers
go test ./pkg/providers/... -v

# Test config
go test ./pkg/config/... -v

# Test logger
go test ./pkg/logger/... -v
```

## License

MIT License

## Contributing

Contributions are welcome! Please ensure all tests pass before submitting a PR.

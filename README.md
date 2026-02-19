# MAGI - Multi-Agent Consensus Evaluation System

MAGI is a multi-agent consensus evaluation system that calls N agents (default 3) simultaneously to evaluate a topic. Each agent can have different provider, model, and prompt. Agents must reach consensus before reporting a conclusion.

## Architecture

- **Language**: Go 1.22+
- **Module**: `magi`
- **Concurrency**: Goroutines + Channels
- **Consensus**: Structured Output + LLM Judge
- **Providers**: OpenAI, Anthropic, Google, Ollama

## Project Status

**Current Milestone**: 2 - Consensus & Discussion ✅ **COMPLETE**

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

**Project Total**: 97 tests passing | 85.8% average coverage

### Next Milestone

**Milestone 3**: CLI Tool (In Progress)
- Cobra-based command-line interface
- Interactive evaluation mode
- Multiple output formats (text, JSON, markdown)
- Configuration management commands

## Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/magi.git
cd magi

# Build
go build -o magi ./cmd/cli

# Run tests
go test ./...
```

## Configuration

Copy `config.example.toml` to `config.toml` and configure:

```bash
cp config.example.toml config.toml
```

Set required environment variables:

```bash
export OPENAI_API_KEY="sk-..."
export ANTHROPIC_API_KEY="sk-ant-..."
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
│   ├── providers/     # AI provider adapters (OpenAI, Anthropic)
│   ├── config/        # Configuration management (TOML + Viper)
│   ├── logger/        # Structured logging (Zap wrapper)
│   ├── consensus/     # Consensus detection ✅ (structured, judge, hybrid)
│   └── discussion/    # Discussion management ✅ (manager, context)
├── cmd/
│   ├── cli/          # CLI application (Milestone 3 - In Progress)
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

# MAGI - Multi-Agent Consensus Evaluation System

MAGI is a multi-agent consensus evaluation system that calls N agents (default 3) simultaneously to evaluate a topic. Each agent can have different provider, model, and prompt. Agents must reach consensus before reporting a conclusion.

## Architecture

- **Language**: Go 1.22+
- **Module**: `magi`
- **Concurrency**: Goroutines + Channels
- **Consensus**: Structured Output + LLM Judge
- **Providers**: OpenAI, Anthropic, Google, Ollama

## Project Status

**Current Milestone**: 1 - Core Foundation

### Completed Stages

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

### Next Stages

- ⏳ **Stage 6**: Logger (Zap wrapper)
- ⏳ **Stage 7**: Agent Pool + Orchestrator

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
│   ├── core/          # Core business logic (models, errors)
│   ├── providers/     # AI provider adapters (OpenAI, Anthropic)
│   ├── config/        # Configuration management
│   ├── consensus/     # Consensus detection (coming soon)
│   ├── discussion/    # Discussion management (coming soon)
│   └── logger/        # Logging (coming soon)
├── cmd/
│   ├── cli/          # CLI application (coming soon)
│   └── web/          # Web server (coming soon)
├── config.example.toml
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
```

## License

MIT License

## Contributing

Contributions are welcome! Please ensure all tests pass before submitting a PR.

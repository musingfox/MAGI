# MAGI - Multi-Agent Consensus Evaluation System

MAGI is a multi-agent consensus evaluation system that calls N agents (default 3) simultaneously to evaluate a topic. Each agent can have different provider, model, and prompt. Agents must reach consensus before reporting a conclusion.

## Architecture

- **Language**: Go 1.22+
- **Module**: `magi`
- **Concurrency**: Goroutines + Channels
- **Consensus**: LLM Judge (default) | Structured | Hybrid
- **Providers**: OpenAI, Anthropic, Google, Ollama

## Project Status

| Milestone | Description | Status |
|-----------|-------------|--------|
| M1 | Core Foundation (types, providers, pool, orchestrator) | Complete |
| M2 | Consensus & Discussion (structured, judge, hybrid, discussion manager) | Complete |
| M3 | CLI Tool (eval, config, providers, formatters) | Complete |
| M3.5 | Core Enhancements (observability, divergence continuation, enriched context) | Complete |
| P3 | REPL Interface (interactive eval, continue, status, timeline) | Complete |
| P5 | Ollama Provider (local LLM support) | Complete |
| M4 | Web API (REST, WebSocket, OpenAPI) | Planned |

**Total**: 185+ tests passing | ~84% average coverage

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

### Interactive Mode (REPL)

```bash
magi interactive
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
│   ├── providers/     # AI provider adapters (OpenAI, Anthropic, Gemini, Ollama)
│   ├── config/        # Configuration management (TOML + Viper)
│   ├── logger/        # Structured logging (Zap wrapper)
│   ├── consensus/     # Consensus detection (structured, judge, hybrid)
│   └── discussion/    # Discussion management (manager, context, enriched_context)
├── cmd/
│   ├── cli/          # CLI application
│   └── web/          # Web server (Milestone 4 - Planned)
├── internal/
│   ├── cli/          # CLI-specific logic (commands, output, repl, state)
│   └── web/          # Web-specific logic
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

# Test consensus
go test ./pkg/consensus/... -v
```

## License

MIT License

## Contributing

Contributions are welcome! Please ensure all tests pass before submitting a PR.

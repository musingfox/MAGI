## MAGI CLI Documentation

### Installation

Build from source:

```bash
cd cmd/cli
go build -o magi
```

Or install globally:

```bash
go install ./cmd/cli
```

### Quick Start

1. **Initialize configuration**:

```bash
magi config init
```

This creates `config.toml` with default settings.

2. **Configure API keys** (choose one method):

Environment variables:
```bash
export OPENAI_API_KEY="sk-..."
export ANTHROPIC_API_KEY="sk-ant-..."
```

Or edit `config.toml`:
```toml
[providers]
openai_api_key = "${OPENAI_API_KEY}"
anthropic_api_key = "${ANTHROPIC_API_KEY}"
```

3. **Validate configuration**:

```bash
magi config validate
```

4. **Run an evaluation**:

```bash
magi eval "Should we adopt microservices architecture?"
```

### Commands

#### `magi eval`

Evaluate a topic using multiple AI agents:

```bash
# Basic usage
magi eval "Your question here"

# With flags
magi eval "Your question" \
  --format json \
  --max-rounds 5 \
  --consensus-threshold 0.9
```

**Flags**:
- `--topic, -t`: Topic to evaluate (alternative to positional arg)
- `--agents, -a`: Number of agents to use (default: all from config)
- `--consensus-threshold`: Consensus threshold 0.0-1.0 (default: 0.85)
- `--max-rounds, -r`: Maximum discussion rounds (default: 3)
- `--timeout`: Timeout per agent (default: 60s)
- `--format`: Output format: text|json|markdown (default: text)

**Examples**:

```bash
# Text output (default)
magi eval "Should we use GraphQL or REST?"

# JSON output
magi eval "What database should we use?" --format json

# Markdown output for documentation
magi eval "System architecture recommendations" --format markdown > report.md

# Custom threshold
magi eval "Security best practices" --consensus-threshold 0.95

# Fewer agents for faster response
magi eval "Quick decision needed" --agents 2
```

#### `magi config`

Manage configuration files:

```bash
# Initialize new config
magi config init

# Specify output location
magi config init --output ~/.magi/config.toml

# Validate existing config
magi config validate

# Show current config
magi config show
```

#### `magi providers`

Manage AI providers:

```bash
# List available providers
magi providers list

# Test provider connectivity
magi providers test openai
magi providers test anthropic
```

### Configuration File

Example `config.toml`:

```toml
[general]
version = "1.0"
environment = "development"

[[agents]]
name = "conservative_analyst"
provider = "openai"
model = "gpt-4-turbo"
system_prompt = "You are a conservative analyst. Prioritize risk assessment."
temperature = 0.3

[[agents]]
name = "creative_thinker"
provider = "anthropic"
model = "claude-3-5-sonnet-20241022"
system_prompt = "You are a creative thinker. Explore innovative solutions."
temperature = 0.9

[[agents]]
name = "balanced_evaluator"
provider = "openai"
model = "gpt-4-turbo"
system_prompt = "You are a balanced evaluator. Consider all perspectives."
temperature = 0.6

[consensus]
strategy = "structured"
threshold = 0.85
max_discussion_rounds = 3
enable_llm_judge = true

[execution]
timeout_per_agent = 60
parallel = true

[providers]
openai_api_key = "${OPENAI_API_KEY}"
anthropic_api_key = "${ANTHROPIC_API_KEY}"

[continuation]
# Opt-in: auto-continue discussion when divergence is detected
enable_divergence_handling = false
max_extra_rounds = 3
min_convergence_delta = 0.05
focus_on_outliers = true

[logging]
level = "info"

[cli]
default_output_format = "text"
colorize = true
```

> **Note**: The `[continuation]` config section is reserved for future CLI integration. Currently, divergence continuation is only available through the Go API via `ContinuationConfig`.

### Global Flags

Available on all commands:

- `--config`: Config file path (default: `$HOME/.magi/config.toml`)
- `--log-level`: Log level: debug|info|warn|error (default: info)
- `--format`: Output format: text|json|markdown (default: text)
- `--no-color`: Disable colored output

### Output Formats

#### Text (default)

Human-readable output with optional colors:

```
=== Evaluation Result ===
Topic: Should we adopt microservices?
Status: consensus_reached
...
```

#### JSON

Machine-readable output for integration:

```json
{
  "id": "eval-123",
  "topic": "Should we adopt microservices?",
  "status": "consensus_reached",
  ...
}
```

#### Markdown

Documentation-friendly output:

```markdown
# Evaluation Result

## Overview
| Field | Value |
|-------|-------|
| **Topic** | Should we adopt microservices? |
...
```

### Troubleshooting

**Config file not found**:
```bash
# Specify config location
magi eval "topic" --config /path/to/config.toml
```

**Provider authentication failure**:
```bash
# Test provider connectivity
magi providers test openai

# Check API key
echo $OPENAI_API_KEY
```

**Validation errors**:
```bash
# Validate config
magi config validate

# Show current config
magi config show
```

### M3.5 Core Enhancements

MAGI 3.5 adds three core enhancements that improve agent discussion quality and provide deeper evaluation insights. These features are **backward-compatible** — existing workflows continue to work without changes.

#### 1. Observability (Automatic)

Every evaluation now records a per-agent, per-round observation timeline. When using `--format json`, the output includes:

```json
{
  "timeline": {
    "observations": [
      {
        "round": 0,
        "agent_name": "conservative_analyst",
        "conclusion": "Use PostgreSQL",
        "confidence": 0.85,
        "reasoning": ["ACID compliance", "Mature ecosystem"],
        "concerns": ["Scaling complexity"],
        "timestamp": "2026-02-21T10:00:00Z"
      }
    ],
    "position_changes": [
      {
        "agent_name": "creative_thinker",
        "from_conclusion": "Use MongoDB",
        "to_conclusion": "Use PostgreSQL",
        "from_round": 0,
        "to_round": 1,
        "confidence_delta": 0.15
      }
    ],
    "convergence_metrics": {
      "initial_agreement_ratio": 0.33,
      "final_agreement_ratio": 1.0,
      "convergence_trend": "improving",
      "rounds_to_consensus": 2
    }
  },
  "round_history": [
    {
      "round_number": 1,
      "responses": [...],
      "consensus_result": {...}
    }
  ]
}
```

Key observability data:
- **`timeline.observations`**: What each agent concluded in each round, with reasoning and concerns
- **`timeline.position_changes`**: Which agents changed their position and when
- **`timeline.convergence_metrics`**: How quickly agents converged (or didn't)
- **`round_history`**: Full snapshot of each discussion round

#### 2. Divergence Continuation (Programmatic)

When consensus is not reached, MAGI can automatically run additional focused discussion rounds targeting the divergence points. This is opt-in via `ContinuationConfig` in the evaluation request.

**Note**: This feature is currently available through the Go API only. CLI flags are planned for a future release.

```go
req := core.EvaluationRequest{
    Topic:  "Should we adopt microservices?",
    Agents: agents,
    ContinuationConfig: &core.ContinuationConfig{
        EnableDivergenceHandling: true,
        MaxExtraRounds:           3,     // up to 3 additional rounds
        MinConvergenceDelta:      0.05,  // stop if improvement < 5%
        FocusOnOutliers:          true,  // target outlier agents specifically
    },
}
```

Configuration fields:
- **`EnableDivergenceHandling`**: Master switch (must be `true` to activate)
- **`MaxExtraRounds`**: Maximum additional rounds after initial discussion (default: 0)
- **`MinConvergenceDelta`**: Minimum agreement ratio improvement per round; if improvement falls below this, continuation stops (stalling detection)
- **`FocusOnOutliers`**: When `true`, generate focused context highlighting what outlier agents should reconsider

When active, the consensus result includes divergence analysis:

```json
{
  "consensus_result": {
    "divergence_analysis": {
      "minority_positions": [
        {
          "position": "Keep monolith",
          "agent_names": ["conservative_analyst"],
          "concerns": ["Team too small", "Migration cost"]
        }
      ],
      "agreement_ratio": 0.667,
      "confidence_spread": 0.15,
      "suggested_focus": [
        "Clarify team size requirements",
        "Evaluate operational complexity"
      ]
    }
  }
}
```

#### 3. Per-Agent Enriched Context (Automatic)

During multi-round discussions, each agent now receives personalized context that includes:

- **Their own previous analysis**: conclusion, confidence, reasoning, concerns
- **Outlier awareness**: agents who diverged from the majority are notified
- **Peer perspectives**: majority position, agreement/divergent points, minority positions
- **Adaptive guidance**: different prompts for partial consensus vs. divergent states

This activates automatically when the observation timeline exists (i.e., always in multi-round discussions). No configuration needed.

### Advanced Usage

**Custom configuration locations**:

```bash
# Development config
magi --config configs/development.toml eval "topic"

# Production config
magi --config configs/production.toml eval "topic"
```

**Debugging**:

```bash
# Enable debug logging
magi --log-level debug eval "topic"
```

**Scripting**:

```bash
# JSON output for parsing
result=$(magi eval "topic" --format json)
echo $result | jq '.consensus_result.majority_position'

# Extract observability data (M3.5)
echo $result | jq '.timeline.convergence_metrics'
echo $result | jq '.timeline.position_changes'

# Check if divergence analysis exists
echo $result | jq '.consensus_result.divergence_analysis.minority_positions'

# Get full round-by-round history
echo $result | jq '.round_history[] | {round: .round_number, status: .consensus_result.status}'
```

### Exit Codes

- `0`: Success
- `1`: Error (configuration, execution, or validation)

### Environment Variables

- `MAGI_OPENAI_API_KEY`: OpenAI API key
- `MAGI_ANTHROPIC_API_KEY`: Anthropic API key
- `MAGI_LOG_LEVEL`: Override log level
- `MAGI_CONFIG`: Override config file path

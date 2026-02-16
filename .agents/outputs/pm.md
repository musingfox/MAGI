# MAGI System - Requirements Analysis

**Status**: Auto-Approved (Hive Mode)
**Generated**: 2026-02-16
**Phase**: Requirements Definition

---

## Executive Summary

MAGI is a multi-agent consensus system that evaluates topics through parallel agent deliberation. The system coordinates N agents (default: 3) with configurable providers, models, and prompts to reach consensus before delivering conclusions.

**Project Scope**: Long-term initiative starting with CLI tool, evolving to web interface
**Current Phase**: Planning, architecture design, and roadmap development

---

## User Stories

### Epic 1: Core Multi-Agent Consensus Engine

#### US-1.1: Multi-Agent Configuration
**As a** system user
**I want** to configure multiple agents with different AI providers, models, and prompts
**So that** I can leverage diverse perspectives and capabilities for evaluation

**Acceptance Criteria**:
- Configure agent count (default: 3, customizable to N)
- Set unique provider per agent (OpenAI, Anthropic, Google, local models, etc.)
- Set unique model per agent (GPT-4, Claude, Gemini, etc.)
- Set custom system prompt per agent
- Validate configuration before agent execution
- Support configuration via file (YAML/JSON) and CLI arguments

#### US-1.2: Parallel Agent Evaluation
**As a** system user
**I want** agents to evaluate a topic simultaneously
**So that** I can receive diverse independent analyses without sequential bias

**Acceptance Criteria**:
- Execute all N agents in parallel
- Each agent receives the same input topic/question
- Agents operate independently (no inter-agent communication during evaluation)
- Collect all agent responses
- Track evaluation time per agent
- Handle agent failures gracefully (timeout, API errors)

#### US-1.3: Consensus Detection
**As a** system user
**I want** the system to automatically detect when agents reach consensus
**So that** I can trust the conclusion is well-supported

**Acceptance Criteria**:
- Define consensus threshold (e.g., 2/3 agreement, unanimous, etc.)
- Compare agent responses using semantic similarity
- Identify key agreement points
- Identify disagreement areas
- Report consensus status (CONSENSUS_REACHED | DIVERGENT | PARTIAL_CONSENSUS)

[DECISION NEEDED: Consensus Algorithm]
- Options: Exact match, semantic similarity (embeddings), LLM-based comparison, voting mechanism
- Trade-offs: Accuracy vs computational cost, false positives vs false negatives

#### US-1.4: Iterative Discussion
**As a** system user
**I want** agents to continue discussion when consensus is not reached
**So that** deeper analysis emerges through deliberation

**Acceptance Criteria**:
- Trigger discussion round when consensus fails
- Share agent responses with all agents in discussion context
- Allow agents to revise positions based on peer input
- Limit discussion rounds (e.g., max 3 rounds)
- Track position changes across rounds

[DECISION NEEDED: Discussion Protocol]
- Options: Sequential discussion (round-robin), parallel with feedback, moderator-guided
- Trade-offs: Token cost, discussion depth, time to conclusion

#### US-1.5: Clarification Requests
**As a** system user
**I want** the system to request more details when agents cannot reach consensus
**So that** I can provide context to guide better evaluation

**Acceptance Criteria**:
- Detect when additional context would resolve disagreement
- Generate specific clarification questions
- Accept user input for clarification
- Re-run evaluation with enriched context
- Track clarification history

---

### Epic 2: CLI Tool (Phase 1)

#### US-2.1: Basic CLI Interface
**As a** CLI user
**I want** a simple command-line interface to run MAGI evaluations
**So that** I can integrate it into my workflow

**Acceptance Criteria**:
- Install via package manager (npm, pip, cargo, etc.)
- Run evaluation with single command: `magi "topic to evaluate"`
- Display real-time agent status (evaluating, completed, failed)
- Display consensus result or divergence summary
- Support verbose mode for detailed output
- Exit with appropriate status codes

[DECISION NEEDED: CLI Technology Stack]
- Options: Node.js (Commander), Python (Click/Typer), Rust (Clap), Go (Cobra)
- Trade-offs: Dependency footprint, cross-platform support, performance, ecosystem

#### US-2.2: Configuration Management
**As a** CLI user
**I want** to manage agent configurations via config files
**So that** I can reuse setups across evaluations

**Acceptance Criteria**:
- Support config file: `~/.magi/config.yaml` or `./magi.config.yaml`
- Override config via CLI flags
- List available configurations
- Validate configuration before execution
- Support multiple named profiles (e.g., `--profile conservative`)

#### US-2.3: Output Formats
**As a** CLI user
**I want** multiple output formats
**So that** I can integrate MAGI into different workflows

**Acceptance Criteria**:
- Human-readable text output (default)
- JSON output (`--output json`)
- Markdown output (`--output md`)
- Include agent responses, consensus status, timestamps
- Support file output (`--output-file result.json`)

---

### Epic 3: Web Interface (Phase 2 - Future)

#### US-3.1: Web-Based Evaluation
**As a** web user
**I want** a web interface to submit topics for evaluation
**So that** I can use MAGI without CLI access

**Acceptance Criteria**:
- Submit topic via web form
- View real-time agent evaluation progress
- View agent responses in structured format
- View consensus result
- Access evaluation history

[DECISION NEEDED: Web Framework]
- Options: Next.js, SvelteKit, Django, FastAPI + React
- Trade-offs: Development speed, deployment complexity, real-time capabilities

#### US-3.2: Configuration UI
**As a** web user
**I want** to configure agents via GUI
**So that** I can customize evaluation without editing config files

**Acceptance Criteria**:
- Add/remove agents
- Select provider and model from dropdowns
- Edit agent prompts in text editor
- Test configuration before saving
- Save configuration profiles

---

## Scope Definition

### In Scope (Phase 1 - CLI)
- Multi-agent configuration and execution
- Consensus detection mechanism
- Iterative discussion protocol
- Clarification request generation
- CLI interface with config file support
- Output in text, JSON, and Markdown
- Error handling and logging
- Basic documentation

### In Scope (Phase 2 - Web)
- Web interface for evaluation submission
- Real-time progress tracking
- Evaluation history
- Configuration management UI
- User authentication (if multi-user)

### Out of Scope (Initial Phases)
- Agent training or fine-tuning
- Custom model hosting
- Multi-language support (English only initially)
- Mobile applications
- Enterprise features (SSO, audit logs, role-based access)
- Integration with external systems (Slack, Discord, etc.)

---

## Decision Points Summary

These require user input before proceeding:

### 1. Consensus Algorithm
**Question**: How should the system determine if agents have reached consensus?

**Options**:
- A) Exact string matching (simple, fast, may miss semantic agreement)
- B) Semantic similarity via embeddings (moderate cost, good accuracy)
- C) LLM-based comparison (expensive, most accurate, adds latency)
- D) Voting mechanism (simple, requires structured responses)

**Recommendation**: Start with B (embeddings) for balance, allow configuration

---

### 2. Discussion Protocol
**Question**: How should agents interact during iterative discussion?

**Options**:
- A) Sequential (each agent responds to previous agent in order)
- B) Parallel with feedback (all see all responses, revise simultaneously)
- C) Moderator-guided (meta-agent facilitates discussion)

**Recommendation**: Start with B (parallel feedback) for efficiency

---

### 3. CLI Technology Stack
**Question**: What technology should power the CLI tool?

**Options**:
- A) Node.js (TypeScript + Commander) - fast development, large ecosystem
- B) Python (Click/Typer) - AI-native ecosystem, easy distribution
- C) Rust (Clap) - performance, single binary, steeper learning curve
- D) Go (Cobra) - performance, simple deployment, strong concurrency

**Recommendation**: B (Python) for CLI due to AI library ecosystem, consider Rust for later optimization

---

### 4. Web Framework (Phase 2)
**Question**: What framework for the web interface?

**Options**:
- A) Next.js + FastAPI backend (modern, good DX, flexible)
- B) SvelteKit (lightweight, fast, all-in-one)
- C) Django (monolithic, admin panel, less modern DX)

**Recommendation**: A (Next.js + FastAPI) for flexibility and ecosystem

---

### 5. Provider Priority
**Question**: Which AI providers should we support first?

**Suggestions**:
- Must-have: OpenAI, Anthropic (most commonly used)
- Should-have: Google (Gemini), local models via Ollama
- Nice-to-have: Cohere, Mistral, Together AI

---

## Non-Functional Requirements

### Performance
- Agent evaluation: < 30s per agent (depending on model)
- Consensus detection: < 5s
- CLI startup: < 1s

### Reliability
- Handle API failures gracefully (retry with exponential backoff)
- Timeout agents after configurable period (default: 60s)
- Validate configuration before execution

### Security
- Secure API key storage (environment variables, OS keychain)
- No API keys in config files (reference only)
- Validate input to prevent prompt injection

### Maintainability
- Comprehensive test coverage (>= 80%)
- Clear separation: core engine, CLI, web (future)
- Modular provider architecture (easy to add new providers)

### Observability
- Structured logging
- Execution metrics (timing, token usage)
- Error reporting with context

---

## Constraints

- API rate limits (provider-dependent)
- Token costs (budget management needed)
- Model availability (not all models available in all regions)
- Response time variability (depends on model and provider)

---

## Success Metrics

### Phase 1 (CLI)
- Successfully run 3-agent evaluation on sample topics
- Achieve consensus on 70%+ of clear-cut questions
- CLI installation and first run < 5 minutes
- User satisfaction (qualitative feedback)

### Phase 2 (Web)
- Support 100+ concurrent evaluations
- Web interface response time < 2s
- User retention (weekly active users)

---

**Generated by**: @hive autonomous planning
**Next Step**: Architecture design (@arch)

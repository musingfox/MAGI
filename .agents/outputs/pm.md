# PM Analysis: MAGI CLI Enhancement Proposals

**Date**: 2026-02-21
**Status**: Analysis Complete
**Scope**: Three CLI improvement proposals for MAGI Multi-Agent Consensus System

---

## Executive Summary

MAGI CLI currently operates in **one-shot mode** (`magi eval` runs and exits). When consensus detection results in `partial_consensus` or `divergent` status, users have no mechanism to:
- Continue the discussion
- Provide additional context or information
- Observe per-agent, per-round dynamics in real-time

Three enhancement proposals aim to address this limitation:

1. **Resume Flag** - Add `--resume` flag to continue previous evaluation
2. **Interactive CLI** - Persistent CLI session with REPL-style interaction
3. **TUI** - Terminal UI for real-time multi-round visualization

**Key Finding**: These proposals are **progressive enhancements**, not mutually exclusive. Recommended order: Resume Flag → Interactive CLI → TUI.

---

## Proposal 1: Resume Flag

### User Value

**Pain Points Solved**:
- User receives `divergent` result but has no way to add clarifying information
- ContinuationConfig exists (Go API) but not exposed to CLI users
- No state persistence between CLI invocations

**Use Cases**:
1. **Iterative Refinement**: User runs `magi eval "ambiguous question"`, gets divergent result, then runs `magi eval --resume --context "additional clarification"` to continue
2. **Divergence Investigation**: User wants to manually trigger continuation after reviewing divergence analysis
3. **Interrupted Evaluations**: Resume evaluation that was cancelled or timed out

**User Value Score**: **HIGH**
- Immediate practical benefit
- Minimal UX friction (single flag)
- Enables power users to leverage existing ContinuationConfig

### Implementation Complexity

**Technical Constraints**:
- Requires **state persistence** - must save EvaluationResult to disk
- State format: JSON file in `.magi/state/` directory
- State includes: Topic, Agents, ObservationTimeline, ConsensusResult, current round count

**File Changes Required**:
1. `internal/cli/commands/eval.go` - Add `--resume` flag and state management
2. `internal/cli/state/` (NEW) - State persistence module
   - `state.go` - SaveState, LoadState, ClearState functions
   - `state_test.go` - Unit tests for state management
3. `pkg/core/models.go` - Add `ResumeContext` field to EvaluationRequest
4. `pkg/core/orchestrator.go` - Handle resume logic in Evaluate() (Phase 0.5: Resume Detection)

**Dependencies**:
- ObservationTimeline (already exists, M3.5 Stage 1)
- ContinuationConfig (already exists, M3.5 Stage 2)
- No external dependencies

**Estimated Complexity**: **MEDIUM**
- Fibonacci complexity: **5** (state persistence + orchestrator integration)
- Test coverage needed: State serialization, resume logic, error handling
- Edge cases: State corruption, version mismatch, concurrent access

### Trade-offs

**Pros**:
- Minimal CLI UX change - single flag
- Leverages existing ContinuationConfig infrastructure
- Enables manual continuation control
- State persistence useful for future features (audit log, replay)

**Cons**:
- **State management burden** - need to handle stale state, cleanup
- **Single-threaded assumption** - concurrent `magi eval` calls will conflict
- **Still requires re-running command** - not truly interactive
- **Limited UX feedback** - no indication of saved state until next run

### Integration with Existing Features

**ContinuationConfig Integration**:
- Resume mode should **override** ContinuationConfig.EnableDivergenceHandling
- User explicitly chooses to continue → respect that choice
- Proposed flag syntax: `magi eval --resume [--max-extra-rounds 3]`

**ObservationTimeline Integration**:
- Timeline must be serialized/deserialized in state
- Resume should append to existing timeline, not replace
- Convergence metrics should track pre-resume vs post-resume progress

**Example Flow**:
```bash
# First run
magi eval "Should we use microservices?"
# Output: Status: divergent (3 rounds)
# Saves state to .magi/state/latest.json

# User reviews divergence analysis, decides to add context
magi eval --resume --context "Team has 3 developers, monolith experience"
# Loads state, continues from round 4
```

---

## Proposal 2: Interactive CLI

### User Value

**Pain Points Solved**:
- No need to re-type command to continue
- Real-time feedback during multi-round discussion
- Simpler mental model - "stay in the session"

**Use Cases**:
1. **Exploratory Discussion**: User explores a topic through multiple refinement rounds without exiting
2. **Live Observation**: User sees "Agent A is thinking..." status updates
3. **Multi-Topic Session**: Evaluate multiple related topics in one session

**User Value Score**: **VERY HIGH**
- Significantly improved UX for iterative workflows
- Enables natural conversation flow
- Reduces context switching

### Implementation Complexity

**Technical Constraints**:
- Requires **REPL (Read-Eval-Print Loop)** architecture
- Session state management (in-memory + optional persistence)
- Graceful signal handling (Ctrl+C, SIGTERM)
- Output streaming vs batch display

**File Changes Required**:
1. `internal/cli/commands/interactive.go` (NEW) - Interactive session controller
   - REPL loop, command parser, session state
2. `internal/cli/session/` (NEW) - Session management module
   - `session.go` - Session, SessionState, Command types
   - `parser.go` - Command parsing (eval, continue, status, exit)
   - `session_test.go`
3. `internal/cli/output/streaming.go` (NEW) - Streaming output formatter
4. `internal/cli/commands/eval.go` - Refactor to support both one-shot and interactive modes
5. `cmd/cli/main.go` - Add `magi interactive` command

**Dependencies**:
- REPL library: Consider `chzyer/readline` (no external deps) or `peterh/liner`
- Signal handling: `os/signal`, `syscall`

**Estimated Complexity**: **HIGH**
- Fibonacci complexity: **8** (REPL infra + session management + refactoring)
- Architectural shift: One-shot → Session-based
- Test coverage: Session lifecycle, command parsing, error recovery
- Edge cases: Signal handling mid-evaluation, session timeout

### Trade-offs

**Pros**:
- **Superior UX** for iterative workflows
- **Eliminates Resume Flag complexity** - state is in-memory
- **Streaming output** - see agent progress in real-time
- **Extensible** - easy to add new commands (help, history, export)

**Cons**:
- **Higher complexity** - REPL infrastructure, session management
- **Breaks existing scripts** - `magi eval` in scripts should remain one-shot
- **Resource management** - long-running sessions may accumulate memory
- **State loss on crash** - unless persistence is added

### Integration with Existing Features

**Dual-Mode Architecture**:
- `magi eval` - One-shot mode (existing behavior, backward compatible)
- `magi interactive` - Session mode (new command)

**ContinuationConfig Integration**:
- In interactive mode, continuation is user-driven via `continue` command
- Auto-continuation (ContinuationConfig) could prompt user: "Divergence detected. Continue? (y/n)"

**ObservationTimeline Integration**:
- Timeline displayed incrementally as discussion proceeds
- Command: `status` shows current round snapshot
- Command: `timeline` shows full history

**Example Session**:
```bash
$ magi interactive
MAGI Interactive Session v1.0.0
Type 'help' for commands, 'exit' to quit

> eval "Should we use microservices?"
Consulting agents (5)...
Round 1/3: ▓▓▓▓░ (Agent-A responded, Agent-B thinking...)

Status: partial_consensus (confidence: 0.72)
Majority: "Use modular monolith initially"
Outliers: Agent-D (suggests microservices)

> continue
Round 4/6: Continuing discussion...
Status: consensus_reached (confidence: 0.87)

> timeline
[Shows ObservationTimeline summary]

> exit
Session saved to .magi/sessions/2026-02-21-153045.json
```

---

## Proposal 3: TUI (Terminal UI)

### User Value

**Pain Points Solved**:
- Difficult to track multiple agents across multiple rounds in text output
- No visual distinction between rounds
- Cannot see parallel agent activity

**Use Cases**:
1. **Multi-Agent Monitoring**: See all 5 agents' status simultaneously
2. **Round Comparison**: Visually compare Agent-A's position in Round 1 vs Round 3
3. **Divergence Visualization**: See consensus confidence trend over time
4. **Live Dashboard**: Real-time agent activity during evaluation

**User Value Score**: **MEDIUM-HIGH**
- Excellent UX for visualization and monitoring
- Less critical for functionality (text output is sufficient)
- High "delight factor" but not essential for core workflow

### Implementation Complexity

**Technical Constraints**:
- Requires **TUI framework** (bubbletea, tview, or termui)
- Complex layout management (panels, scrolling, updates)
- Terminal compatibility (ANSI, colors, resize handling)
- Performance: Rendering updates at ~30fps without blocking evaluation

**File Changes Required**:
1. `internal/cli/tui/` (NEW) - TUI module
   - `app.go` - Main TUI application (bubbletea Model)
   - `views/` - Different views (overview, timeline, agent-detail)
   - `components/` - Reusable UI components (progress bar, table, chart)
   - `events.go` - Event handling (keyboard, eval updates)
   - `tui_test.go`
2. `internal/cli/commands/tui.go` (NEW) - TUI command entry point
3. `pkg/core/orchestrator.go` - Add event streaming for TUI updates
4. `pkg/core/events.go` (NEW) - Event types (AgentStarted, AgentResponded, RoundComplete)

**Dependencies**:
- TUI framework: `charmbracelet/bubbletea` (recommended, modern, well-maintained)
- Components: `charmbracelet/bubbles` (spinners, tables, progress)
- Styling: `charmbracelet/lipgloss` (colors, layout)

**Estimated Complexity**: **VERY HIGH**
- Fibonacci complexity: **13** (full TUI framework, event streaming, multiple views)
- Significant architectural change: Add event-driven layer to orchestrator
- Test coverage: UI tests (difficult), event stream tests, integration tests
- Edge cases: Terminal resize, color support detection, slow terminals

### Trade-offs

**Pros**:
- **Best visualization experience** for multi-agent, multi-round evaluations
- **Engaging UX** - feels like a modern tool
- **Information density** - show more data in less space
- **Future-proof** - foundation for more advanced visualizations

**Cons**:
- **Very high implementation cost** - TUI frameworks have learning curve
- **Accessibility concerns** - screen readers, terminal compatibility
- **Maintenance burden** - TUI code is complex and fragile
- **Diminishing returns** - text output is "good enough" for most users
- **CI/CD incompatible** - cannot use in scripts or pipelines

### Integration with Existing Features

**Event Streaming Architecture**:
- Orchestrator emits events: `AgentStarted`, `AgentResponded`, `ConsensusDetected`, `RoundComplete`
- TUI subscribes to event stream via channel
- Events include full context: AgentObservation, ConsensusResult

**ObservationTimeline Integration**:
- Timeline is the data source for TUI views
- TUI renders timeline in multiple formats:
  - Table view (all agents, all rounds)
  - Timeline view (chronological)
  - Agent-focused view (single agent's evolution)
  - Consensus trend chart (ASCII or braille plot)

**Example TUI Layout**:
```
┌─────────────────────────────────────────────────────────────┐
│ MAGI Multi-Agent Consensus Evaluation                      │
│ Topic: Should we use microservices?                         │
│ Round: 3/3  Status: partial_consensus  Confidence: 0.72     │
├─────────────────────────────────────────────────────────────┤
│ Agent          │ R1      │ R2      │ R3      │ Status       │
├────────────────┼─────────┼─────────┼─────────┼──────────────┤
│ Claude-A       │ 0.85 ✓  │ 0.90 ✓  │ 0.92 ✓  │ ✓ Converged  │
│ GPT4-B         │ 0.78 ✓  │ 0.82 ✓  │ 0.88 ✓  │ ✓ Converged  │
│ Gemini-C       │ 0.70 ~  │ 0.75 ~  │ 0.80 ~  │ ~ Partial    │
│ Claude-D       │ 0.45 ✗  │ 0.50 ✗  │ 0.55 ✗  │ ✗ Outlier    │
│ GPT4-E         │ 0.88 ✓  │ 0.85 ✓  │ 0.90 ✓  │ ✓ Converged  │
├─────────────────────────────────────────────────────────────┤
│ Consensus Trend:  0.65 ─> 0.70 ─> 0.72  (↗ Improving)      │
│ Divergent Points: ["Scalability concerns", "Team size"]    │
├─────────────────────────────────────────────────────────────┤
│ [c]ontinue  [d]etails  [t]imeline  [q]uit                  │
└─────────────────────────────────────────────────────────────┘
```

---

## Comparative Analysis

| Aspect                 | Resume Flag | Interactive CLI | TUI         |
|------------------------|-------------|-----------------|-------------|
| **User Value**         | High        | Very High       | Medium-High |
| **Implementation**     | Medium (5)  | High (8)        | Very High (13) |
| **UX Improvement**     | Moderate    | Significant     | Excellent   |
| **Backward Compat**    | ✓ Yes       | ✓ Yes (dual)    | ✓ Yes (opt-in) |
| **Script/CI Friendly** | ✓ Yes       | ~ Partial       | ✗ No        |
| **State Management**   | Disk-based  | In-memory       | Event-driven |
| **Maintenance Cost**   | Low         | Medium          | High        |
| **Time to MVP**        | 1-2 weeks   | 3-4 weeks       | 6-8 weeks   |

---

## Integration Matrix

### ContinuationConfig Exposure

All three proposals expose ContinuationConfig to CLI users, but differently:

| Feature            | Resume Flag | Interactive CLI | TUI |
|--------------------|-------------|-----------------|-----|
| **Manual Trigger** | `--resume`  | `continue` cmd  | `[c]` key |
| **Auto-Continue**  | Flag override | Prompt "Continue? (y/n)" | Modal dialog |
| **Max Rounds**     | `--max-extra-rounds` | Session config | Settings panel |
| **Focus Outliers** | `--focus-outliers` | `continue --outliers` | Checkbox |

### ObservationTimeline Utilization

| Feature            | Resume Flag | Interactive CLI | TUI |
|--------------------|-------------|-----------------|-----|
| **Display**        | JSON output | `timeline` cmd  | Live table |
| **Persistence**    | Saved in state | Session history | Event log |
| **Access**         | `--detail` flag | `status` / `timeline` | Always visible |
| **Granularity**    | Full timeline | Per-round | Real-time |

---

## Recommended Implementation Order

### Phase 1: Resume Flag (Priority 1)
**Why First**:
- Lowest complexity, highest immediate value
- Enables power users to leverage ContinuationConfig
- State persistence infrastructure useful for Phase 2
- Quick win (1-2 weeks)

**Milestone**: M3.6 or M4.1

**Acceptance Criteria**:
- `magi eval --resume` continues previous evaluation
- State saved to `.magi/state/latest.json`
- `--max-extra-rounds` flag works
- `--resume --topic "new topic"` starts fresh (clears state)
- Error handling: corrupted state, no previous evaluation

### Phase 2: Interactive CLI (Priority 2)
**Why Second**:
- Builds on state management from Phase 1
- Significant UX improvement for iterative workflows
- Foundation for TUI (event streaming concepts)
- Addresses 80% of user pain points

**Milestone**: M4.2 or M5

**Acceptance Criteria**:
- `magi interactive` launches REPL session
- Commands: `eval`, `continue`, `status`, `timeline`, `help`, `exit`
- Streaming output during evaluation
- Session persistence optional (exit saves state)
- Graceful signal handling (Ctrl+C)

### Phase 3: TUI (Priority 3 - Optional)
**Why Last**:
- Highest complexity, diminishing returns
- Requires event-driven architecture (major change)
- Nice-to-have, not essential
- Consider after M5 based on user feedback

**Milestone**: Post-M5 (if demand exists)

**Acceptance Criteria**:
- `magi tui` launches TUI
- Multi-panel layout: agents, timeline, consensus trend
- Keyboard navigation, real-time updates
- Graceful degradation (fallback to text if terminal unsupported)

---

## Risk Assessment

### Resume Flag Risks
- **Medium Risk**: State file corruption (mitigation: JSON validation, version field)
- **Low Risk**: Concurrent access (mitigation: file locking or warn user)
- **Low Risk**: Stale state accumulation (mitigation: auto-cleanup after 7 days)

### Interactive CLI Risks
- **Medium Risk**: Session memory leaks (mitigation: session timeout, max history)
- **Medium Risk**: Signal handling bugs (mitigation: thorough testing, cleanup handlers)
- **Low Risk**: Breaking scripts (mitigation: keep `magi eval` one-shot, add `magi interactive`)

### TUI Risks
- **High Risk**: Terminal compatibility issues (mitigation: detect and fallback)
- **High Risk**: Complex event-driven architecture (mitigation: incremental refactor)
- **Medium Risk**: Performance degradation (mitigation: throttle updates, efficient rendering)

---

## Dependencies and Prerequisites

### All Proposals Require
- ObservationTimeline (✓ Complete, M3.5 Stage 1)
- ContinuationConfig (✓ Complete, M3.5 Stage 2)
- Per-agent enriched context (✓ Complete, M3.5 Stage 3)

### Resume Flag Requires
- State persistence module (NEW)
- Resume detection in orchestrator (NEW)

### Interactive CLI Requires
- All Resume Flag dependencies
- REPL infrastructure (NEW)
- Session management (NEW)
- Command parser (NEW)

### TUI Requires
- All Interactive CLI dependencies
- Event streaming architecture (NEW)
- TUI framework integration (NEW)
- Multiple view components (NEW)

---

## Success Metrics

### Resume Flag
- **Adoption**: >30% of evaluations use `--resume` within 1 month
- **Effectiveness**: Resumed evaluations reach consensus >50% of the time
- **Performance**: State save/load <100ms (p95)

### Interactive CLI
- **Adoption**: >60% of power users prefer `magi interactive` over one-shot
- **Engagement**: Average session includes 2.5+ evaluations or continuations
- **Retention**: Users continue using interactive mode after 2 weeks

### TUI
- **Delight**: User feedback score >4.5/5
- **Performance**: UI updates <16ms (60fps) even with 10 agents
- **Compatibility**: Works on >95% of terminal emulators tested

---

## Conclusion

The three proposals are **complementary and progressive**:

1. **Resume Flag** is the **foundation** - enables state persistence and manual continuation
2. **Interactive CLI** is the **core UX improvement** - eliminates command re-typing, enables natural workflow
3. **TUI** is the **polish** - excellent visualization but not essential

**Recommendation**:
- **Implement Phase 1 (Resume Flag) immediately** as part of M3.6 or M4.1
- **Plan Phase 2 (Interactive CLI) for M4.2 or M5** after gathering user feedback
- **Defer Phase 3 (TUI) until post-M5** unless user demand is very high

**Total Investment**:
- Phase 1: 1-2 weeks (Fibonacci 5)
- Phase 2: 3-4 weeks (Fibonacci 8)
- Phase 3: 6-8 weeks (Fibonacci 13) - OPTIONAL

**ROI**: Phase 1 + Phase 2 deliver 90% of user value with 60% of total effort compared to implementing all three.

---

**Next Steps**:
1. User review and approval of this analysis
2. If approved, proceed to architecture design for Phase 1 (Resume Flag)
3. Create implementation tasks in Linear/GitHub
4. Consider user research: survey existing users about Interactive vs TUI preference

**Questions for User**:
- Do you agree with the phased approach?
- Should we prioritize Interactive CLI over Resume Flag if resources allow?
- Is TUI a hard requirement or nice-to-have?

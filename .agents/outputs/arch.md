# Architecture Design: Phase 1 - Resume Flag

**Date**: 2026-02-21
**Status**: Design Complete
**Complexity**: Fibonacci 5 (Medium)

---

## Executive Summary

This architecture implements state persistence and resume functionality for MAGI CLI evaluations. The design follows Contract-First principles with clear separation of concerns across three new modules:

1. **State Persistence Layer** (`internal/cli/state/`)
2. **Resume Logic in Orchestrator** (`pkg/core/orchestrator.go`)
3. **CLI Flag Extensions** (`internal/cli/commands/eval.go`)

### Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| State Format | JSON | Human-readable, debuggable, standard |
| State Location | `~/.magi/state/` | Configurable via StorageConfig, user-scoped |
| State Lifecycle | Auto-save on divergent | No user intervention needed |
| Resume Strategy | Inject ResumeContext into orchestrator | Minimal invasive change |
| Backward Compat | New optional flags | Zero breaking changes |

---

## 1. API Contracts

### 1.1 State Persistence Module

**Location**: `internal/cli/state/state.go`

```go
// EvaluationState represents persisted evaluation state
type EvaluationState struct {
    Version             string                       `json:"version"`              // "1.0"
    SavedAt             time.Time                    `json:"saved_at"`
    Topic               string                       `json:"topic"`
    Agents              []core.AgentConfig           `json:"agents"`
    ConsensusStrategy   string                       `json:"consensus_strategy"`
    ConsensusThreshold  float64                      `json:"consensus_threshold"`
    MaxDiscussionRounds int                          `json:"max_discussion_rounds"`
    Timeout             time.Duration                `json:"timeout"`

    // Evaluation results
    LastResult          *core.EvaluationResult       `json:"last_result"`
    Timeline            *core.ObservationTimeline    `json:"timeline"`
    RoundHistory        []core.DiscussionRoundSnapshot `json:"round_history"`

    // Resume context (optional)
    AdditionalContext   string                       `json:"additional_context,omitempty"`
}

// StateManager handles state persistence operations
type StateManager interface {
    // SaveState persists evaluation state to disk
    SaveState(state *EvaluationState) error

    // LoadState retrieves the latest evaluation state
    LoadState() (*EvaluationState, error)

    // ClearState deletes persisted state
    ClearState() error

    // HasState checks if valid state exists
    HasState() bool

    // ValidateState checks state integrity
    ValidateState(state *EvaluationState) error
}

// FileStateManager implements StateManager using JSON files
type FileStateManager struct {
    stateDir  string
    stateFile string
}

// NewFileStateManager creates a new file-based state manager
// stateDir: directory for state files (default: ~/.magi/state/)
// Returns: StateManager instance
func NewFileStateManager(stateDir string) StateManager
```

**Contract Lock**:
- Input: `EvaluationState` struct with complete evaluation context
- Output: Error if save/load fails, nil on success
- Side effects: Creates `~/.magi/state/latest.json`
- Error conditions:
  - Directory not writable → return PermissionError
  - JSON marshal fails → return SerializationError
  - State version mismatch → return VersionError
  - Corrupted JSON → return CorruptedStateError

---

### 1.2 Resume Context in Core Models

**Location**: `pkg/core/models.go`

**Contract**: Add new field to `EvaluationRequest`:

```go
type EvaluationRequest struct {
    // ... existing fields ...

    // ResumeContext (NEW): Optional context for resuming evaluation
    ResumeContext       *ResumeContext      `json:"resume_context,omitempty"`
}

// ResumeContext provides state for resuming an evaluation
type ResumeContext struct {
    // PreviousResult: the last evaluation result (must be divergent)
    PreviousResult      *EvaluationResult   `json:"previous_result"`

    // PreviousTimeline: observation history from previous run
    PreviousTimeline    *ObservationTimeline `json:"previous_timeline"`

    // PreviousRounds: discussion round snapshots
    PreviousRounds      []DiscussionRoundSnapshot `json:"previous_rounds"`

    // AdditionalContext: user-provided clarification for agents
    AdditionalContext   string              `json:"additional_context,omitempty"`
}
```

**Contract Lock**:
- Input: `ResumeContext` with previous state
- Output: Orchestrator uses this to continue evaluation
- Validation:
  - `PreviousResult.Status` must be `StatusDivergent` or `StatusConsensus` (partial)
  - `PreviousTimeline` must not be nil
  - At least one round in `PreviousRounds`

---

### 1.3 CLI Command Extensions

**Location**: `internal/cli/commands/eval.go`

**New Flags**:

```go
var (
    // Existing flags...

    // Resume flags (NEW)
    evalResume              bool
    evalResumeContext       string

    // ContinuationConfig flags (NEW)
    evalEnableContinuation  bool
    evalMaxExtraRounds      int
    evalMinConvergenceDelta float64
    evalFocusOutliers       bool
)
```

**Contract**:
- `--resume`: Load state and continue evaluation (boolean)
- `--context`: Additional user context for resumed evaluation (string)
- `--enable-continuation`: Enable automatic divergence handling (boolean)
- `--max-extra-rounds`: Maximum extra rounds beyond MaxDiscussionRounds (int, default: 3)
- `--min-convergence-delta`: Minimum improvement to continue (float64, default: 0.05)
- `--focus-outliers`: Prioritize outlier concerns in continuation (boolean)

**Mutual Exclusivity**:
- If `--resume` is provided with `--topic`, clear state and start fresh
- If `--resume` is provided without existing state, return error
- `--context` requires `--resume`, otherwise ignored with warning

---

## 2. Architecture Diagram

```mermaid
graph TB
    CLI[CLI eval command]
    SM[StateManager]
    Orch[Orchestrator]
    State[(State File<br/>~/.magi/state/latest.json)]

    CLI -->|1. Check --resume flag| SM
    SM -->|2a. LoadState if resume| State
    SM -->|2b. Return EvaluationState| CLI
    CLI -->|3. Build EvaluationRequest<br/>with ResumeContext| Orch
    Orch -->|4. Phase 0.5: Resume Detection| ResumeHandler{Has ResumeContext?}
    ResumeHandler -->|Yes| ContinueEval[Continue from<br/>previous round]
    ResumeHandler -->|No| NormalEval[Normal evaluation<br/>from scratch]
    ContinueEval -->|5. Execute with<br/>focused context| AgentPool
    NormalEval -->|5. Execute initial| AgentPool
    AgentPool -->|6. Responses| Consensus[Consensus Detection]
    Consensus -->|7. Result| Orch
    Orch -->|8. Return EvaluationResult| CLI
    CLI -->|9a. SaveState if divergent| SM
    SM -->|9b. Persist| State
    CLI -->|10. Format output| User

    style ResumeHandler fill:#ff9,stroke:#f66,stroke-width:2px
    style State fill:#9cf,stroke:#06f,stroke-width:2px
```

---

## 3. Technical Decisions

### 3.1 State File Location

**Decision**: `~/.magi/state/latest.json` (configurable via `StorageConfig.StatePath`)

**Trade-offs**:
- ✅ User-scoped, no permission issues
- ✅ Easy to inspect and debug
- ✅ Configurable for CI/testing
- ❌ Single state file (concurrent evals will conflict)
- ❌ No history tracking (future enhancement)

**Mitigation**:
- Phase 1: Single state file, document limitation
- Future: Implement state history with `{timestamp}.json` files

---

### 3.2 State Auto-Save Trigger

**Decision**: Auto-save when `Status == StatusDivergent`

**Rationale**:
- User gets value immediately without manual save
- Consensus-reached evals don't need resume
- Failed evals should not save (incomplete data)

**Logic**:
```
After orchestrator.Evaluate():
  if result.Status == StatusDivergent:
      stateManager.SaveState(buildStateFromResult(result))
```

---

### 3.3 Resume Context Injection Point

**Decision**: Add `Phase 0.5: Resume Detection` in `orchestrator.Evaluate()`

**Location**: Before Phase 2 (Validate configuration)

**Pseudocode** (L2):
```
// Phase 0.5: Resume Detection (NEW)
if req.ResumeContext != nil {
    logger.Info("Resume mode detected",
        zap.String("topic", req.Topic),
        zap.Int("previous_rounds", len(req.ResumeContext.PreviousRounds)))

    // Validate resume context
    if err := validateResumeContext(req.ResumeContext); err != nil {
        return nil, fmt.Errorf("invalid resume context: %w", err)
    }

    // Initialize recorder with previous timeline
    recorder = NewObservationRecorder()
    recorder.RestoreTimeline(req.ResumeContext.PreviousTimeline)

    // Build focused context for agents
    focusedTopic := buildResumedTopic(req.Topic, req.ResumeContext)

    // Override topic with focused context
    req.Topic = focusedTopic

    logger.Info("Resume context applied",
        zap.Int("previous_rounds", len(req.ResumeContext.PreviousRounds)),
        zap.String("additional_context", req.ResumeContext.AdditionalContext))
}
```

**Status**: Auto-Approved (Hive Mode)

---

### 3.4 ContinuationConfig CLI Exposure

**Decision**: Add flags for all `ContinuationConfig` fields

**Mapping**:
| CLI Flag | ContinuationConfig Field | Default |
|----------|-------------------------|---------|
| `--enable-continuation` | `EnableDivergenceHandling` | `false` |
| `--max-extra-rounds` | `MaxExtraRounds` | `3` |
| `--min-convergence-delta` | `MinConvergenceDelta` | `0.05` |
| `--focus-outliers` | `FocusOnOutliers` | `false` |

**Construction**:
```go
// In buildEvaluationRequest():
if evalEnableContinuation || evalResume {
    req.ContinuationConfig = &core.ContinuationConfig{
        EnableDivergenceHandling: evalEnableContinuation || evalResume,
        MaxExtraRounds:           evalMaxExtraRounds,
        MinConvergenceDelta:      evalMinConvergenceDelta,
        FocusOnOutliers:          evalFocusOutliers,
    }
}
```

---

### 3.5 Error Handling Strategy

**Error Types** (new):

```go
// ErrNoState: no state file exists
var ErrNoState = errors.New("no evaluation state found")

// ErrCorruptedState: state file is invalid JSON
var ErrCorruptedState = errors.New("state file is corrupted")

// ErrVersionMismatch: state version incompatible
var ErrVersionMismatch = errors.New("state version mismatch")

// ErrInvalidResumeContext: resume context validation failed
var ErrInvalidResumeContext = errors.New("invalid resume context")
```

**User-Facing Messages**:
```
magi eval --resume

Error: No evaluation state found
Hint: Run 'magi eval "topic"' first to create an evaluation

---

Error: State file is corrupted
Hint: Delete ~/.magi/state/latest.json and start fresh

---

Error: Cannot resume - previous evaluation already reached consensus
Hint: Use 'magi eval "new topic"' to start a new evaluation
```

---

## 4. Pseudocode (L2 - Auto-Approved)

### 4.1 StateManager.SaveState

**Status**: Auto-Approved (Hive Mode)

```
FUNCTION SaveState(state: EvaluationState) -> error:
    // 1. Validate state
    IF state.Version == "" THEN
        state.Version = "1.0"
    END IF

    state.SavedAt = time.Now()

    // 2. Validate required fields
    IF state.Topic == "" OR len(state.Agents) == 0 THEN
        RETURN ErrInvalidState
    END IF

    // 3. Ensure directory exists
    IF !directoryExists(stateDir) THEN
        createDirectory(stateDir)
    END IF

    // 4. Marshal to JSON
    jsonBytes, err = json.MarshalIndent(state, "", "  ")
    IF err != nil THEN
        RETURN wrap("failed to serialize state", err)
    END IF

    // 5. Write atomically (tmp file + rename)
    tmpFile = stateFile + ".tmp"
    writeFile(tmpFile, jsonBytes)
    renameFile(tmpFile, stateFile)

    logger.Info("State saved", zap.String("file", stateFile))
    RETURN nil
END FUNCTION
```

---

### 4.2 StateManager.LoadState

**Status**: Auto-Approved (Hive Mode)

```
FUNCTION LoadState() -> (*EvaluationState, error):
    // 1. Check file exists
    IF !fileExists(stateFile) THEN
        RETURN nil, ErrNoState
    END IF

    // 2. Read file
    jsonBytes, err = readFile(stateFile)
    IF err != nil THEN
        RETURN nil, wrap("failed to read state file", err)
    END IF

    // 3. Unmarshal JSON
    state = &EvaluationState{}
    err = json.Unmarshal(jsonBytes, state)
    IF err != nil THEN
        RETURN nil, ErrCorruptedState
    END IF

    // 4. Validate state
    err = ValidateState(state)
    IF err != nil THEN
        RETURN nil, err
    END IF

    logger.Info("State loaded",
        zap.String("topic", state.Topic),
        zap.Time("saved_at", state.SavedAt))

    RETURN state, nil
END FUNCTION
```

---

### 4.3 BuildResumeContext (CLI)

**Status**: Auto-Approved (Hive Mode)

```
FUNCTION BuildResumeContext(state: EvaluationState, additionalContext: string) -> *ResumeContext:
    // 1. Validate state can be resumed
    IF state.LastResult == nil THEN
        RETURN nil, ErrInvalidState
    END IF

    IF state.LastResult.Status == StatusConsensus THEN
        // Already reached consensus, cannot resume
        RETURN nil, ErrCannotResumeConsensus
    END IF

    // 2. Build resume context
    resumeCtx = &ResumeContext{
        PreviousResult:    state.LastResult,
        PreviousTimeline:  state.Timeline,
        PreviousRounds:    state.RoundHistory,
        AdditionalContext: additionalContext,
    }

    RETURN resumeCtx
END FUNCTION
```

---

### 4.4 BuildResumedTopic (Orchestrator)

**Status**: Auto-Approved (Hive Mode)

```
FUNCTION BuildResumedTopic(originalTopic: string, resumeCtx: ResumeContext) -> string:
    sb = new StringBuilder

    sb.WriteString("=== RESUMED EVALUATION ===\n\n")
    sb.WriteString(fmt.Sprintf("Original topic: %s\n\n", originalTopic))

    // Include consensus status from previous run
    IF resumeCtx.PreviousResult != nil AND resumeCtx.PreviousResult.ConsensusResult != nil THEN
        consensus = resumeCtx.PreviousResult.ConsensusResult
        sb.WriteString(fmt.Sprintf("Previous status: %s (confidence: %.0f%%)\n",
            consensus.Status, consensus.Confidence * 100))

        IF consensus.MajorityPosition != "" THEN
            sb.WriteString(fmt.Sprintf("Majority position: %s\n", consensus.MajorityPosition))
        END IF

        IF len(consensus.DivergentPoints) > 0 THEN
            sb.WriteString("\nDivergent points:\n")
            FOR EACH point IN consensus.DivergentPoints DO
                sb.WriteString(fmt.Sprintf("- %s\n", point))
            END FOR
        END IF
    END IF

    // Include user's additional context
    IF resumeCtx.AdditionalContext != "" THEN
        sb.WriteString(fmt.Sprintf("\n=== ADDITIONAL CONTEXT ===\n\n%s\n\n",
            resumeCtx.AdditionalContext))
    END IF

    sb.WriteString("\nPlease reconsider the topic with the above context.\n")

    RETURN sb.String()
END FUNCTION
```

---

## 5. File Plan

### Files to Create (3 new files)

#### 5.1 `internal/cli/state/state.go`
**Purpose**: State persistence implementation
**Exports**:
- `type EvaluationState struct`
- `type StateManager interface`
- `type FileStateManager struct`
- `func NewFileStateManager(stateDir string) StateManager`

**Dependencies**:
- `pkg/core` (for types)
- `encoding/json`
- `os`, `path/filepath`

**Complexity**: Fibonacci 2 (Simple file I/O)

---

#### 5.2 `internal/cli/state/state_test.go`
**Purpose**: Unit tests for state manager
**Test Cases**:
- `TestSaveState_Success`
- `TestSaveState_InvalidState`
- `TestLoadState_Success`
- `TestLoadState_NoFile`
- `TestLoadState_CorruptedJSON`
- `TestClearState`
- `TestHasState`
- `TestValidateState`
- `TestAtomicWrite` (tmp file + rename)

**Coverage Target**: >90%

---

#### 5.3 `internal/cli/state/errors.go`
**Purpose**: State-specific error types
**Exports**:
- `var ErrNoState`
- `var ErrCorruptedState`
- `var ErrVersionMismatch`
- `var ErrInvalidState`

---

### Files to Modify (3 existing files)

#### 5.4 `pkg/core/models.go`
**Changes**:
- Add `ResumeContext` struct (lines 30-42, after `EvaluationRequest`)
- Add `ResumeContext *ResumeContext` field to `EvaluationRequest` struct

**Impact**: Low (additive only, backward compatible)

---

#### 5.5 `pkg/core/orchestrator.go`
**Changes**:
- Add `Phase 0.5: Resume Detection` in `Evaluate()` (after line 100)
- Add helper functions:
  - `validateResumeContext(ctx *ResumeContext) error`
  - `buildResumedTopic(topic string, ctx *ResumeContext) string`

**Impact**: Medium (new logic path, must not break existing flow)

**Test Coverage**: Add tests for resume path

---

#### 5.6 `internal/cli/commands/eval.go`
**Changes**:
- Add new flag variables (lines 20-27)
- Register new flags in `NewEvalCmd()` (after line 49)
- Add resume logic in `runEval()`:
  - Check `--resume` flag
  - Load state via `StateManager`
  - Build `ResumeContext`
  - Inject into `EvaluationRequest`
- Add state save logic after orchestrator.Evaluate() (after line 114)
- Add `buildStateFromResult()` helper function

**Impact**: Medium (CLI behavior change, must preserve backward compat)

**Test Coverage**:
- `TestEvalCmd_Resume`
- `TestEvalCmd_ResumeWithContext`
- `TestEvalCmd_ResumeNoState`
- `TestEvalCmd_ResumeClearsOnNewTopic`

---

## 6. Integration Points

### 6.1 Config System Integration

**Modification**: `pkg/config/config.go`

Add state path to `StorageConfig`:

```go
type StorageConfig struct {
    // ... existing fields ...

    // StatePath: directory for evaluation state files
    // Default: ~/.magi/state/
    StatePath    string `toml:"state_path" mapstructure:"state_path"`
}
```

**Default Value** (in `config/loader.go`):
```go
if cfg.Storage.StatePath == "" {
    homeDir, _ := os.UserHomeDir()
    cfg.Storage.StatePath = filepath.Join(homeDir, ".magi", "state")
}
```

---

### 6.2 ObservationRecorder Integration

**Requirement**: `pkg/core/observer.go` must support timeline restoration

**New Method** (check if exists, add if not):

```go
// RestoreTimeline loads a previously saved timeline
func (r *ObservationRecorder) RestoreTimeline(timeline *ObservationTimeline) {
    if timeline == nil {
        return
    }

    r.mu.Lock()
    defer r.mu.Unlock()

    r.observations = timeline.Observations
    r.consensusEvolution = timeline.ConsensusHistory
    r.positionChanges = timeline.PositionChanges
    r.initialAgreementRatio = timeline.ConvergenceMetrics.InitialAgreementRatio
}
```

**Impact**: Low (additive only)

---

## 7. Testing Strategy

### 7.1 Unit Tests

| Component | Test File | Key Test Cases |
|-----------|-----------|----------------|
| StateManager | `state_test.go` | Save, Load, Validate, Errors, Atomic write |
| Resume Logic | `orchestrator_test.go` | Resume detection, Context building, Validation |
| CLI Flags | `eval_test.go` | Flag parsing, Resume flow, Error handling |

**Target Coverage**: >85% for new code

---

### 7.2 Integration Tests

**Test Scenario 1**: Full resume flow
```
1. Run `magi eval "ambiguous topic"` → Status: divergent
2. Check state file exists at ~/.magi/state/latest.json
3. Run `magi eval --resume --context "clarification"` → Status: consensus_reached
4. Verify state updated with new result
```

**Test Scenario 2**: Error handling
```
1. Run `magi eval --resume` without state → Error message
2. Corrupt state file → Error message
3. Resume after consensus → Error message
```

**Test Scenario 3**: Flag interactions
```
1. `--resume` + `--topic "new"` → Clear state, fresh eval
2. `--context` without `--resume` → Warning + ignored
3. `--enable-continuation` + `--resume` → Both work together
```

---

### 7.3 Manual Testing Checklist

- [ ] Save state on divergent evaluation
- [ ] Load and resume with `--resume`
- [ ] Additional context appears in agent prompts
- [ ] ContinuationConfig flags work
- [ ] Error messages are clear and actionable
- [ ] State file is human-readable JSON
- [ ] Backward compat: existing eval command unchanged
- [ ] State persists across terminal sessions

---

## 8. Risks and Mitigations

### Risk 1: Concurrent Evaluations

**Risk**: Multiple `magi eval` processes overwrite state file

**Impact**: HIGH (data loss)

**Mitigation**:
- Phase 1: Document limitation in README
- Phase 1.5: Add file locking (flock)
- Phase 2: Multi-state files with timestamp (`{id}.json`)

**Decision**: Accept limitation for Phase 1, document clearly

---

### Risk 2: State Schema Evolution

**Risk**: Future changes break old state files

**Impact**: MEDIUM (user frustration)

**Mitigation**:
- Include `version` field in `EvaluationState`
- Implement schema migration in `LoadState()`
- For Phase 1: If version mismatch, clear state and warn user

**Code**:
```go
if state.Version != "1.0" {
    logger.Warn("State version mismatch, clearing state",
        zap.String("found", state.Version),
        zap.String("expected", "1.0"))
    ClearState()
    return nil, ErrVersionMismatch
}
```

---

### Risk 3: Large State Files

**Risk**: Timeline with many rounds → large JSON file

**Impact**: LOW (performance degradation)

**Mitigation**:
- Monitor state file size in logs
- If size > 1MB, warn user
- Future: Implement state compression or pruning

**Decision**: Monitor in Phase 1, optimize in Phase 2 if needed

---

## 9. Non-Functional Requirements

### Performance

- State save/load: <100ms (p95)
- JSON serialization: <50ms
- No impact on existing eval performance (resume is opt-in)

### Security

- State file permissions: 0600 (user read/write only)
- No sensitive data in state (API keys excluded)
- Validate all loaded state fields

### Usability

- Clear error messages with hints
- State file is inspectable JSON
- `--help` text explains resume workflow

---

## 10. Future Enhancements (Out of Scope)

**Not in Phase 1**, but architecturally supported:

1. **State History**: Save multiple states with timestamps
2. **State Listing**: `magi state list` command
3. **State Inspection**: `magi state show` command
4. **State Cleanup**: Auto-delete old states after 7 days
5. **State Locking**: File locks for concurrent protection
6. **State Compression**: gzip for large timelines
7. **Remote State**: Cloud storage for team sharing

---

## 11. Implementation Order (TDD Stages)

### Stage 1: State Persistence Module
**Scope**: Create `internal/cli/state/` with save/load logic
**Files**: `state.go`, `errors.go`, `state_test.go`
**Tests**:
- TestSaveState_Success
- TestLoadState_Success
- TestLoadState_NoFile
- TestLoadState_CorruptedJSON
**Gate**: All tests pass

---

### Stage 2: Core Models Extension
**Scope**: Add `ResumeContext` to `pkg/core/models.go`
**Files**: `models.go`, `models_test.go`
**Tests**:
- TestResumeContext_Validation
**Gate**: All tests pass

---

### Stage 3: Orchestrator Resume Logic
**Scope**: Add Phase 0.5 to orchestrator
**Files**: `orchestrator.go`, `orchestrator_test.go`
**Tests**:
- TestOrchestrator_ResumeDetection
- TestOrchestrator_ResumedTopic
- TestOrchestrator_InvalidResumeContext
**Gate**: All tests pass, including existing orchestrator tests

---

### Stage 4: CLI Integration
**Scope**: Add flags and wire state manager
**Files**: `eval.go`, `eval_test.go`
**Tests**:
- TestEvalCmd_Resume
- TestEvalCmd_ResumeWithContext
- TestEvalCmd_ResumeNoState
- TestEvalCmd_ContinuationFlags
**Gate**: All tests pass, manual testing complete

---

### Stage 5: Integration Testing
**Scope**: End-to-end resume flow
**Files**: `eval_integration_test.go` (new)
**Tests**:
- TestIntegration_ResumeFlow
- TestIntegration_ErrorHandling
**Gate**: All integration tests pass

---

## 12. Success Criteria

- ✅ All acceptance criteria from PM analysis met
- ✅ Test coverage >85% for new code
- ✅ Zero breaking changes (backward compatible)
- ✅ State file human-readable and debuggable
- ✅ Clear error messages for all failure modes
- ✅ Performance: state save/load <100ms
- ✅ Documentation: README updated with resume workflow

---

## 13. Open Questions for User

1. **State retention policy**: Auto-delete old state after X days? (Default: keep indefinitely)
2. **Multi-state support**: Priority for Phase 2? (Allows parallel evaluations)
3. **State file location**: OK with `~/.magi/state/`? Alternative: `./.magi/state/` (project-local)

---

## Appendix: Example State File

```json
{
  "version": "1.0",
  "saved_at": "2026-02-21T15:30:45Z",
  "topic": "Should we use microservices?",
  "agents": [
    {
      "name": "Claude-Sonnet",
      "provider": "anthropic",
      "model": "claude-sonnet-4.5",
      "system_prompt": "You are an expert system architect...",
      "temperature": 0.7
    }
  ],
  "consensus_strategy": "structured",
  "consensus_threshold": 0.85,
  "max_discussion_rounds": 3,
  "timeout": 60000000000,
  "last_result": {
    "id": "eval-12345",
    "topic": "Should we use microservices?",
    "status": "divergent",
    "discussion_rounds": 3,
    "consensus_result": {
      "status": "partial_consensus",
      "confidence": 0.72,
      "majority_position": "Use modular monolith initially",
      "divergent_points": ["Scalability concerns", "Team size"]
    }
  },
  "timeline": {
    "observations": [...],
    "consensus_history": [...],
    "convergence_metrics": {...}
  },
  "round_history": [...]
}
```

---

**Next Step**: Proceed to implementation (@dev) following TDD stages.

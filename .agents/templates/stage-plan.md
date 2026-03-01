# Stage Plan Template

**Purpose**: Define implementation stages with explicit scope, change budgets, and test gates.

**When to use**: Before starting any multi-file implementation or significant logic changes.

---

## Development Plan: [Feature Name]

**Milestone**: [e.g., M4, Phase 2]
**Total Stages**: [N]
**Current Stage**: [X] of [N]
**Status**: [Planning | In Progress | Stage X Complete | All Stages Complete]

---

## Stage 1: [Descriptive Name]

### Scope
**What this stage covers**: [End-to-end functional slice description]

**Example**: "Implement ObservationRecorder basic recording functionality: create AgentObservation struct, RecordObservation method, and basic in-memory storage. NO orchestrator integration yet."

### Change Budget

| Metric | Limit | Rationale |
|--------|-------|-----------|
| Max Files | 3-5 | Keep blast radius small |
| Max Implementation Lines | <300 | Single concern, testable unit |
| Max Test Lines | <400 | Comprehensive but focused |
| Complexity (Fibonacci) | 3-5 | Order-of-magnitude estimate |

**Budget Exceeded?**: Re-plan and split into smaller stages.

### Files to Create/Modify

**Create**:
- `pkg/core/observation.go` (~60 lines) - Data structures
- `pkg/core/observer.go` (~150 lines) - Recording logic
- `pkg/core/observer_test.go` (~200 lines) - Unit tests

**Modify**:
- `pkg/core/models.go` (+15 lines) - Add ObservationTimeline field to EvaluationResult

**Freeze** (DO NOT touch):
- `pkg/core/orchestrator.go` - Deferred to Stage 2
- `pkg/consensus/*.go` - Out of scope

### Tests (Specific, Executable)

Each test MUST be executable - no `TODO` stubs, no `.skip()`, no `@pytest.mark.skip`.

**Unit Tests** (pkg/core/observer_test.go):
1. `TestRecordObservation_Success` - Record single observation
2. `TestRecordObservation_MultipleAgents` - Record concurrent observations
3. `TestGetTimeline_Empty` - Get timeline when no observations
4. `TestGetTimeline_Ordered` - Verify chronological ordering
5. `TestCalculateConvergence_TwoRounds` - Basic convergence calculation

**Integration Tests**: None (deferred to Stage 2)

**Test Gate**: ALL project tests PASS before advancing to Stage 2.

### Not in Scope

**Explicitly excluded** (to avoid scope creep):
- Orchestrator integration (Stage 2)
- Persistence layer (Stage 3)
- CLI output formatting (Stage 4)
- Performance optimization (Future)

### Success Criteria

**Stage complete when**:
- [ ] All listed files created/modified within budget
- [ ] All 5 unit tests pass
- [ ] All existing project tests still pass
- [ ] Code coverage >= 80% for new code
- [ ] No contract changes required
- [ ] Ready for @reviewer

---

## Stage 2: [Descriptive Name]

[Same structure as Stage 1]

---

## Stage N: [Descriptive Name]

[Same structure as Stage 1]

---

## ACS (Agentic Complexity Score)

**Pre-Implementation Assessment**:

Before starting L3 implementation, score each unresolved human decision:

| Decision | Scope Score | Description |
|----------|-------------|-------------|
| [Example: Error message format] | 1 | Single file decision |
| [Example: State management approach] | 10 | Cross-module decision |
| [Total ACS] | **0** | **Target: 0 (all decisions resolved)** |

**Verdict**:
- ACS = 0: Plan complete, proceed to L3
- ACS < 10: Quick clarification needed
- ACS 10-99: Cross-module decisions unresolved, iterate L1/L2
- ACS 100+: Architectural decisions unresolved, DO NOT start implementation

---

## Post-Implementation Review

**Estimated vs Actual** (fill after each stage):

| Stage | Est. Lines | Actual Lines | Est. Time | Actual Time | Deviations |
|-------|------------|--------------|-----------|-------------|------------|
| 1 | 300 | [TBD] | 2h | [TBD] | [TBD] |
| 2 | 250 | [TBD] | 1.5h | [TBD] | [TBD] |

**Write to MEMORY**: Record ACS and intervention count for future calibration.

---

## Notes

- **Vertical Slicing**: Each stage should be end-to-end testable, not horizontal layers.
- **Blind Box Context**: Read ONLY current stage context during implementation.
- **Test Gate**: No bypassing - fix or remove failing tests.
- **Change Budget**: If exceeded by >20%, escalate for re-planning.

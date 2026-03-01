# Vertical Slicing Guide

**Purpose**: Break large features into end-to-end functional slices, not horizontal layers.

**Goal**: Each stage delivers a working feature subset, testable and demoable independently.

---

## Principle: End-to-End Feature Slices

### Wrong: Horizontal Layering

**Anti-Pattern**: Organize stages by technical layers.

```
Stage 1: All data structures
Stage 2: All business logic
Stage 3: All integrations
```

**Problems**:
- No stage is independently testable (need all 3 stages to demo)
- Large blast radius (all files change in each stage)
- Late integration issues (discover incompatibilities in Stage 3)

### Right: Vertical Slicing

**Pattern**: Each stage delivers one end-to-end feature slice.

```
Stage 1: Basic recording (data + logic + simple integration)
Stage 2: Metrics calculation (extend data + add logic + integrate)
Stage 3: Persistence (extend storage + add CLI output)
```

**Benefits**:
- Each stage is testable (can demo after Stage 1)
- Small blast radius (only touch files related to this slice)
- Early integration validation (integration happens every stage)

---

## How to Slice: The 3-Question Test

For each proposed stage, ask:

1. **Can I demo this independently?**
   - Yes → Good slice (end-to-end feature)
   - No → Probably horizontal layer, re-slice

2. **Does this touch >5 files or >300 lines?**
   - No → Good size
   - Yes → Too big, split further

3. **Is there a clear NOT in scope?**
   - Yes → Good boundaries
   - No → Scope creep risk, clarify

---

## Example 1: Observability Layer (M3.5 Stage 1)

### Original (Horizontal - Bad)

**Stage 1**: Observability Layer (7 files, 1045 lines)
- Create all 7 types (AgentObservation, PositionChange, ConvergenceMetrics, ...)
- Implement ObservationRecorder
- Integrate into orchestrator (4 injection points)
- Add CLI snapshot conversion

**Problems**:
- Cannot demo until all 4 sub-features complete
- Orchestrator integration tightly coupled to data structures
- If CLI fails, must rollback entire stage

### Refactored (Vertical - Good)

**Stage 1a**: Basic Observation Recording (3 files, ~200 lines)
- Create: `AgentObservation` struct
- Create: `ObservationRecorder.RecordObservation()` method
- Integrate: 1 orchestrator injection point (discussion start only)
- Demo: Can record observations and retrieve timeline

**Stage 1b**: Convergence Metrics (2 files, ~150 lines)
- Create: `ConvergenceMetrics` struct
- Extend: `ObservationRecorder.CalculateConvergence()` method
- Integrate: 1 orchestrator injection point (round end)
- Demo: Can calculate position changes between rounds

**Stage 1c**: Full Orchestrator Integration (2 files, ~100 lines)
- Integrate: Remaining 2 orchestrator injection points
- Extend: `EvaluationResult` with Timeline field
- Demo: Full evaluation produces timeline

**Stage 1d**: CLI Snapshot Output (2 files, ~100 lines)
- Create: Snapshot conversion logic
- Integrate: CLI --show-timeline flag
- Demo: `magi eval --show-timeline` displays observations

**Result**: 4 stages, each <200 lines, each independently testable.

---

## Example 2: Divergence Continuation (M3.5 Stage 2)

### Original (Horizontal - Bad)

**Stage 2**: Divergence Continuation (6 files, 1149 lines)
- Create all types (ContinuationConfig, DivergenceAnalysis, MinorityPosition, ...)
- Implement DivergenceAnalyzer
- Implement DivergenceContinuator
- Integrate into orchestrator Phase 8.5
- Integrate into consensus engine Phase 7.5

**Problems**:
- Analyzer and Continuator tightly coupled (cannot test separately)
- Two integration points (orchestrator + consensus) in one stage
- Unclear which component caused failures during testing

### Refactored (Vertical - Good)

**Stage 2a**: Divergence Detection (2 files, ~200 lines)
- Create: `DivergenceAnalysis` struct
- Implement: `DivergenceAnalyzer.Analyze()` (detection only, no continuation)
- No integration yet (pure analysis function)
- Demo: Can analyze agent positions and identify divergence

**Stage 2b**: Focused Context Building (2 files, ~150 lines)
- Create: `BuildFocusedContext()` function
- Test: Generates minority-friendly context from analysis
- No orchestrator integration yet
- Demo: Given divergence analysis, produces focused context

**Stage 2c**: Orchestrator Continuation Loop (2 files, ~150 lines)
- Create: `DivergenceContinuator` (uses analyzer + context builder)
- Integrate: Orchestrator Phase 8.5 (continuation loop only)
- Demo: Orchestrator detects stalling and triggers continuation

**Stage 2d**: Consensus Engine Integration (1 file, ~50 lines)
- Integrate: Consensus engine Phase 7.5 (accept continuation rounds)
- Test: Full flow from detection → continuation → convergence
- Demo: End-to-end consensus with automatic continuation

**Result**: 4 stages, each <200 lines, clear dependency chain.

---

## Example 3: Enriched Context (M3.5 Stage 3)

### Original (Horizontal - Bad)

**Stage 3**: Enriched Context (9 files, 1473 lines)
- Create template system
- Implement EnrichedContextBuilder
- Extend pool with ExecuteParallelWithContextMap
- Implement BuildEnrichedContextPerAgent
- Auto-detection in DiscussionManager

**Problems**:
- Template system + pool extension + context builder all in one stage
- Cannot test template rendering without pool changes
- Pool changes affect all parallel execution paths (high risk)

### Refactored (Vertical - Good)

**Stage 3a**: Template Rendering (2 files, ~150 lines)
- Create: Template definitions + `safeIndex` helper
- Implement: `EnrichedContextBuilder.Render()` (template only)
- Test: Render enriched context for single agent
- Demo: Template rendering with sample data

**Stage 3b**: Per-Agent Context Map (2 files, ~200 lines)
- Implement: `BuildEnrichedContextPerAgent()` logic
- Test: Generate context map for multiple agents
- No pool integration yet (test with mock agents)
- Demo: Given timeline, produces per-agent enriched contexts

**Stage 3c**: Pool Context Map Support (2 files, ~150 lines)
- Extend: `ExecuteParallelWithContextMap()` in pool
- Integrate: Pass context map to parallel execution
- Test: Pool executes with per-agent contexts
- Demo: Parallel execution uses enriched contexts

**Stage 3d**: Auto-Detection (1 file, ~50 lines)
- Implement: DiscussionManager detects timeline availability
- Auto-switch: Use enriched context if timeline exists, else standard
- Test: Automatic mode switching
- Demo: Full discussion with auto-enriched context

**Result**: 4 stages, each <200 lines, isolated testing.

---

## Slicing Heuristics

### Size Targets

| Metric | Target | Hard Limit |
|--------|--------|------------|
| Implementation Lines | <200 | 300 |
| Test Lines | <200 | 400 |
| Files Changed | 2-3 | 5 |
| New Types | 1-2 | 3 |
| Integration Points | 1 | 2 |

### Slicing Strategies

**1. By Feature Subset**
- Stage 1: Read-only operations
- Stage 2: Write operations
- Stage 3: Delete operations

**2. By Complexity**
- Stage 1: Happy path only
- Stage 2: Error handling
- Stage 3: Edge cases

**3. By Integration**
- Stage 1: Core logic (no integration)
- Stage 2: First integration point
- Stage 3: Second integration point

**4. By Data Flow**
- Stage 1: Input processing
- Stage 2: Business logic
- Stage 3: Output formatting

### Red Flags (Indicates horizontal slicing)

- [ ] Stage description starts with "All data structures..."
- [ ] Stage description starts with "All business logic..."
- [ ] Stage description starts with "All integrations..."
- [ ] Cannot demo this stage without later stages
- [ ] Changes >5 files or >300 lines
- [ ] No clear NOT in scope boundary

---

## Vertical Slice Checklist

For each proposed stage, verify:

- [ ] **End-to-End**: Delivers a working feature subset
- [ ] **Testable**: Can write and run tests for this slice alone
- [ ] **Demoable**: Can show working functionality after this stage
- [ ] **Isolated**: Changes are localized to this feature slice
- [ ] **Sized**: <300 implementation lines, <5 files
- [ ] **Bounded**: Clear NOT in scope list
- [ ] **Sequential**: Builds on previous stage without rework

If any checkbox fails, re-slice.

---

## Change Budget Template

For each vertical slice, define:

```markdown
## Stage [N]: [Slice Name]

**Change Budget**:
- Max Files: 3 (list specific files)
- Max Implementation Lines: 200
- Max Test Lines: 200
- Complexity: Fibonacci 3

**Budget Rationale**: [Why this slice is this size]

**Scope**:
- Feature: [What works after this stage]
- Integration: [Which systems connected]
- Tests: [What can be tested]

**NOT in Scope**:
- [Deferred features]
- [Other integration points]
- [Performance optimization]
```

---

## Case Study: Before/After

### Before (Horizontal)

```
M3.5 Stage 1: Observability (7 files, 1045 lines)
  - Problem: Too large, late integration issues
```

### After (Vertical)

```
M3.5 Stage 1a: Basic Recording (3 files, 200 lines) ✓
M3.5 Stage 1b: Metrics (2 files, 150 lines) ✓
M3.5 Stage 1c: Orchestrator (2 files, 100 lines) ✓
M3.5 Stage 1d: CLI Output (2 files, 100 lines) ✓
  - Result: 4 smaller stages, early integration validation
```

**Improvement**:
- Average lines per stage: 1045 → 137 (87% reduction)
- Files per stage: 7 → 2.25 (68% reduction)
- Integration risk: Late → Early (detected in Stage 1a)

---

## Summary

**Key Principle**: Slice features vertically (end-to-end), not horizontally (by layer).

**Benefits**:
- Early integration validation
- Smaller blast radius per stage
- Independent testing and demo
- Easier rollback on failures

**3-Question Test**:
1. Can I demo this independently? (Yes = good slice)
2. Does this touch >5 files or >300 lines? (No = good size)
3. Is there a clear NOT in scope? (Yes = good boundaries)

**Remember**: Each stage should deliver a working feature subset, not a technical layer.

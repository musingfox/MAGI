# OMT State Management Issue Report

**Date**: 2026-02-19
**Reporter**: Claude (during MAGI M1-M3 development)
**Severity**: Medium — Functional workflow continues but state tracking is broken

---

## Summary

During MAGI development (M1 through M3), the `.agents/` workspace state files were never updated after the initial @hive dispatch. All agent outputs and milestone reports were written to the project root instead of `.agents/outputs/`, and state tracking files remained at their initial values.

---

## Root Cause Chain

### 1. @hive Rate Limit Interruption

The initial @hive dispatch completed Phases 1-3 (init, @pm, @arch) and presented consensus to the user. When resumed for Phase 5 (execution), @hive hit a rate limit and could not continue.

### 2. Manual @dev Dispatch Bypassed @hive

To unblock development, @dev was dispatched directly (not through @hive). This broke the state management chain because:

- @hive is the only agent that writes to `hive-state.json`
- @hive is responsible for updating `state.json` after each task
- @dev has no knowledge of `.agents/` state contracts

### 3. No Fallback State Management

When @hive is bypassed, no other agent or process maintains the `.agents/` state. The orchestrating agent (main conversation) manually tracked progress but did not update `.agents/` files.

---

## Affected Files

### `state.json` — Never Updated

```json
// CURRENT (stale)
{
  "workspaceStatus": "initialized",
  "taskCount": 0,
  "completedTasks": 0,
  "lastUpdated": "2026-02-16T14:16:00Z",
  "hiveStatus": null
}

// EXPECTED
{
  "workspaceStatus": "active",
  "taskCount": 15,
  "completedTasks": 15,
  "lastUpdated": "2026-02-19T...",
  "hiveStatus": "executing",
  "currentMilestone": "M3",
  "milestonesCompleted": ["M1", "M2", "M3"]
}
```

### `hive-state.json` — Stuck at Consensus Phase

```json
// CURRENT (stale)
{
  "phase": "consensus",
  "consensus": { "status": "pending" },
  "execution": { "tasks_total": 0, "tasks_completed": 0 }
}

// EXPECTED
{
  "phase": "execution",
  "consensus": { "status": "approved" },
  "execution": { "tasks_total": 17, "tasks_completed": 17 }
}
```

### `goal.md` — Not Updated for Current Phase

Still says "從整體專案規劃、系統架構、開發 roadmap 開始" instead of reflecting M3 completion and M4 readiness.

### `outputs/dev.md` — Only M1 Content

Should contain cumulative dev reports for M1, M2, and M3. Currently only has M1 Stage 1-5 report (written by first @dev invocation).

### `outputs/hive.md` — Missing

Should exist as the @hive completion report. Never created because @hive never reached Phase 6.

---

## Symptoms

1. `.agents/` state shows "just initialized" despite 3 milestones completed
2. Milestone reports scattered in project root (`MILESTONE1_SUMMARY.md`, etc.) instead of `.agents/outputs/`
3. No single source of truth for project progress within the agent workspace
4. `hive-state.json` shows consensus "pending" when it was approved sessions ago

---

## Design Issues Exposed

### Issue 1: @hive is a Single Point of Failure for State

**Problem**: Only @hive writes to state files. If @hive is interrupted (rate limit, context overflow, crash), state is permanently stale until @hive resumes.

**Impact**: All subsequent work happens outside the tracked state.

### Issue 2: @dev Has No State Awareness

**Problem**: @dev writes reports to arbitrary paths (project root) because it has no contract requiring it to update `.agents/outputs/dev.md` or signal completion to `state.json`.

**Impact**: Outputs are scattered; no unified tracking.

### Issue 3: No Recovery Protocol for @hive Interruption

**Problem**: When @hive cannot resume (rate limit, context loss), there is no documented fallback for:
- Updating `hive-state.json` to reflect actual phase
- Transitioning from @hive-managed to manually-managed execution
- Ensuring @dev writes to the correct output paths

**Impact**: Manual dispatch works for code delivery but breaks state tracking.

### Issue 4: State Updates Are Not Atomic

**Problem**: State updates happen at the end of agent execution, not incrementally. If an agent completes 80% of work before failing, 0% is recorded.

**Impact**: No partial progress tracking.

---

## Recommended Fixes

### Short-Term (Immediate)

1. **Sync current state** — Update all `.agents/` files to reflect actual M1-M3 completion
2. **Consolidate outputs** — Move or merge project-root summaries into `.agents/outputs/`
3. **Clean up root** — Remove redundant `MILESTONE*` and `EXECUTION_SUMMARY` files from project root after merging

### Medium-Term (OMT Plugin Improvement)

1. **State update hooks** — @dev should update `state.json` after each stage/milestone
2. **@hive recovery** — Define a protocol for resuming state when @hive is interrupted:
   - Read `hive-state.json` to determine last known phase
   - Allow manual state advancement
   - Support `@hive resume` with explicit phase override
3. **Output path contract** — @dev prompt should include explicit instructions for writing to `.agents/outputs/dev.md`

### Long-Term (Architecture)

1. **State middleware** — A shared function/contract that any agent can call to update state
2. **Event-driven state** — State updates triggered by file writes (e.g., writing `dev.md` automatically updates `state.json`)
3. **State validation** — A validation command (`/omt:validate-state`) that checks consistency between actual project state and `.agents/` state

---

## Actual Project State (for Manual Sync)

```
Milestones:
  M1 - Core Foundation:        COMPLETE (commits c981555, 95f2120)
  M2 - Consensus & Discussion: COMPLETE (commit da88c5c)
  M3 - CLI Tool:               COMPLETE (commit 1b7fee2)
  M4 - Web API:                NOT STARTED
  M5 - Polish & Release:       NOT STARTED

Tests: 137+ passing
Coverage: 85.8% average
Packages: 9 (config, consensus, core, discussion, logger, providers, cli/commands, cli/output, cmd/cli)
```

---

## Files to Sync

| File | Action |
|------|--------|
| `.agents/.state/state.json` | Update with current milestone/task counts |
| `.agents/.state/hive-state.json` | Update phase to "execution", consensus to "approved" |
| `.agents/goal.md` | Update current phase to M4 |
| `.agents/outputs/dev.md` | Replace with cumulative M1-M3 report |
| `.agents/outputs/hive.md` | Create with current status summary |

---

**End of Report**

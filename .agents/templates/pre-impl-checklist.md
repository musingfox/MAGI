# Pre-Implementation Checklist

**Purpose**: Verify all planning prerequisites are complete before starting implementation.

**When to use**: After L1/L2 planning, before L3 implementation begins.

---

## STOP - Do Not Implement Until ALL Checkboxes Pass

Implementation should be **fully mechanical translation of approved plans**, not design work.

If any checkbox fails, return to planning phase.

---

## 1. Stage Plan Completeness

- [ ] **Stage plan exists** at `.plan-guard/plan.md` or equivalent
- [ ] **All stages defined** with clear scope boundaries
- [ ] **Change budgets set** for each stage (<300 impl lines, <5 files)
- [ ] **Tests specified** - each test is executable (no TODOs or stubs)
- [ ] **NOT in scope defined** - explicit exclusions for each stage
- [ ] **Success criteria clear** - know when stage is complete
- [ ] **Vertical slicing verified** - each stage is end-to-end testable

**If fails**: Create or revise stage plan using `.agents/templates/stage-plan.md`.

---

## 2. Interface Lock Approved

- [ ] **All interfaces defined** with exact signatures
- [ ] **Input contracts specified** - validation rules for all parameters
- [ ] **Output contracts specified** - return types and error conditions
- [ ] **Data structures complete** - no TBD or placeholder types
- [ ] **Dependency graph verified** - no circular dependencies
- [ ] **Human approval obtained** - contracts reviewed and frozen
- [ ] **Contract freeze file created** (optional) - e.g., `.plan-guard/contracts.go`

**If fails**: Complete interface lock using `.agents/templates/interface-lock.md`.

---

## 3. ACS = 0 (All Decisions Resolved)

**Agentic Complexity Score** must be zero before implementation.

- [ ] **No unresolved single-file decisions** (score 1 each)
- [ ] **No unresolved cross-module decisions** (score 10 each)
- [ ] **No unresolved architectural decisions** (score 100 each)
- [ ] **Total ACS = 0**

**Decision Audit**:

| Decision Type | Examples | Resolved? |
|---------------|----------|-----------|
| Implementation details | Error messages, timeout values, logging format | ✓ All in pseudocode |
| Cross-module | Data flow, state management, interface contracts | ✓ All in arch.md |
| Architecture | Framework, database, auth strategy, deployment | ✓ All in tech decisions |

**If fails**: Return to L1 (architecture) or L2 (pseudocode) to resolve decisions.

---

## 4. Change Budget Validation

For the current stage:

- [ ] **Max files ≤ 5** (hard limit)
- [ ] **Estimated impl lines ≤ 300** (hard limit)
- [ ] **Estimated test lines ≤ 400** (hard limit)
- [ ] **Complexity ≤ Fibonacci 5** (order-of-magnitude estimate)

**If exceeds**: Re-slice the stage using vertical slicing principles.

**Budget Breakdown**:

| Metric | Estimated | Limit | Status |
|--------|-----------|-------|--------|
| Files to create | [N] | ≤3 | [✓/✗] |
| Files to modify | [N] | ≤2 | [✓/✗] |
| Implementation lines | [N] | ≤300 | [✓/✗] |
| Test lines | [N] | ≤400 | [✓/✗] |

---

## 5. Test Specification

- [ ] **All test cases listed** in stage plan
- [ ] **Each test is executable** - no `TODO`, `.skip()`, `@pytest.mark.skip`
- [ ] **Test names are descriptive** - clear what each test validates
- [ ] **Test coverage target set** (typically ≥80% for new code)
- [ ] **Test gate defined** - ALL tests must pass before next stage

**Test Inventory** (for current stage):

| Test Name | Type | Purpose | Status |
|-----------|------|---------|--------|
| `Test[Feature]_Success` | Unit | Happy path | [Planned] |
| `Test[Feature]_ErrorCase` | Unit | Error handling | [Planned] |
| `Test[Feature]_Integration` | Integration | End-to-end | [Planned] |

**If fails**: Add specific test cases to stage plan.

---

## 6. Scope Boundaries Clear

- [ ] **IN scope listed** - what this stage implements
- [ ] **NOT in scope listed** - what is explicitly deferred
- [ ] **Integration points defined** - which systems/modules connect
- [ ] **Deferred items tracked** - where excluded items will be implemented

**Scope Clarity Check**:

| Item | In Scope? | If NO, when? |
|------|-----------|--------------|
| [Feature A] | Yes | N/A |
| [Feature B] | No | Stage 2 |
| [Integration X] | Yes | N/A |
| [Integration Y] | No | Stage 3 |

**If fails**: Refine scope definition in stage plan.

---

## 7. Pseudocode Approved (L2)

- [ ] **Pseudocode exists** for complex functions (in arch.md Section 4)
- [ ] **Pseudocode approved** by human or auto-approved in hive mode
- [ ] **Pseudocode is detailed** - implementation can follow mechanically
- [ ] **Edge cases covered** in pseudocode
- [ ] **Error handling specified** in pseudocode

**If fails**: Return to @arch to generate or refine pseudocode.

---

## 8. Dependencies Available

- [ ] **Required packages installed** (if new dependencies needed)
- [ ] **External services accessible** (if integrations required)
- [ ] **Test fixtures prepared** (if tests need sample data)
- [ ] **Dev environment configured** (linter, formatter, test runner)

**If fails**: Install dependencies or prepare environment first.

---

## 9. Artifact Structure Ready

- [ ] **Output directories exist**: `.agents/outputs/dev/`, `.agents/outputs/reviews/`
- [ ] **Dev report template ready** for current stage
- [ ] **Review report template ready** for current stage
- [ ] **Hive state tracking** (if using @hive workflow)

**Expected Artifacts** (post-implementation):

- Dev Report: `.agents/outputs/dev/[stage-id].md`
- Review Report: `.agents/outputs/reviews/[stage-id].md`
- Git Commit: With `Stage: [stage-id]` trailer

**If fails**: Create output directories or templates.

---

## 10. Previous Stage Complete (if not Stage 1)

- [ ] **Previous stage committed** (if multi-stage plan)
- [ ] **All tests passing** from previous stage
- [ ] **Review approved** for previous stage
- [ ] **No uncommitted changes** from previous stage

**If fails**: Complete previous stage before starting this one.

---

## Final Go/No-Go Decision

**All 10 sections passed?**

- [ ] **YES** - Proceed to L3 implementation
  - Stage plan complete ✓
  - Interfaces locked ✓
  - ACS = 0 ✓
  - Budget validated ✓
  - Tests specified ✓
  - Scope clear ✓
  - Pseudocode approved ✓
  - Dependencies ready ✓
  - Artifacts ready ✓
  - Previous stage complete ✓

- [ ] **NO** - Return to planning
  - Identify which section(s) failed
  - Complete missing prerequisites
  - Re-run this checklist

---

## Usage Pattern

### For @hive workflow:

```
Phase 4.5: Pre-Implementation Gate (NEW)
  - Extract stage plan from arch.md
  - Verify interface lock approval
  - Calculate ACS (must be 0)
  - Validate change budgets
  - If all pass → proceed to Phase 5 (Execution)
  - If any fail → escalate to user
```

### For manual workflow:

```bash
# Before starting implementation, verify:
$ cat .plan-guard/plan.md        # Stage plan exists?
$ cat .plan-guard/contracts.go   # Interfaces locked?
$ go test ./...                  # Previous stage passing?

# If all checks pass:
$ # Start implementation
```

---

## Anti-Patterns (Red Flags)

**Do NOT proceed if**:

- [ ] "I'll figure out the interface as I code" (NO - lock interfaces first)
- [ ] "I'll write tests after implementation" (NO - specify tests in plan)
- [ ] "This stage is big but it's all related" (NO - use vertical slicing)
- [ ] "I have a few unresolved decisions but they're small" (NO - ACS must be 0)
- [ ] "I don't need pseudocode for this, it's simple" (NO - if complex, need pseudocode)

**If any of these thoughts arise, STOP and return to planning.**

---

## Example: Resume Flag Feature

### Checklist Status

1. Stage Plan Completeness: ✓ (4 stages defined in plan.md)
2. Interface Lock Approved: ✓ (StateManager interface frozen)
3. ACS = 0: ✓ (All decisions: storage location, format, error handling resolved)
4. Change Budget: ✓ (Stage 1: 3 files, 250 lines)
5. Test Specification: ✓ (5 unit tests specified)
6. Scope Boundaries: ✓ (Stage 1: save/load only, NO resume UI yet)
7. Pseudocode Approved: ✓ (SaveState/LoadState pseudocode in arch.md)
8. Dependencies: ✓ (No new dependencies)
9. Artifacts Ready: ✓ (dev/, reviews/ directories exist)
10. Previous Stage: N/A (this is Stage 1)

**Decision**: GO - Proceed to implementation

---

## Summary

**Pre-implementation checklist ensures**:

- All planning is complete (no design work during implementation)
- Interfaces are frozen (no contract changes mid-implementation)
- Scope is clear (no scope creep)
- Tests are specified (TDD from the start)
- Change budgets are reasonable (stages are small)

**Remember**: Implementation should be **mechanical translation**, not creative design.

**If unsure**: Return to planning. It's cheaper to iterate on plans than on code.

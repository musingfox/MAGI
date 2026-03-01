# MAGI Project Configuration

## Task Management System

**System**: Local
**Location**: `.agents/.state/tasks/`

Tasks are tracked locally in the agent workspace for this project.

## Agent Workspace

Location: `.agents/`

### Structure

```
.agents/
├── .gitignore          # Ignores .state/
├── goal.md             # Human-defined goal
├── templates/          # SDD workflow templates
│   ├── stage-plan.md          # Stage planning template
│   ├── interface-lock.md      # Interface lock checklist
│   ├── vertical-slicing.md    # Vertical slicing guide
│   └── pre-impl-checklist.md  # Pre-implementation gate
├── outputs/            # Agent output files
│   ├── pm.md           # @pm requirements analysis
│   ├── arch.md         # @arch architecture design
│   ├── dev/            # @dev per-stage execution reports
│   ├── reviews/        # @reviewer per-stage review reports
│   └── hive.md         # @hive completion report
└── .state/             # Infrastructure (gitignored)
    ├── config.json     # Workspace configuration
    ├── state.json      # Task state tracking
    └── tasks/          # Task tracking data
```

### Workflow Commands

- `/omt "goal"` — Launch autonomous Agent-First workflow
- `/omt:help` — View command reference
- `TaskList` — View all tasks
- `TaskGet <id>` — Get task details

## SDD Enforcement Rules

**CRITICAL**: All development MUST follow Skeleton-Driven Development (SDD) methodology.

### Mandatory Gates

**1. Stage Plan Gate**
- **Template**: `.agents/templates/stage-plan.md`
- **Requirement**: ALL stages defined with change budgets BEFORE implementation
- **Change Budget Limits**:
  - Max implementation lines: **300 per stage** (hard limit)
  - Max files modified: **5 per stage** (hard limit)
  - Max test lines: 400 per stage
  - Complexity: Fibonacci ≤ 5
- **Vertical Slicing**: Each stage MUST be end-to-end testable (see `.agents/templates/vertical-slicing.md`)
- **Violation Handling**: If budget exceeded by >20%, STOP and re-plan

**2. Interface Lock Gate**
- **Template**: `.agents/templates/interface-lock.md`
- **Requirement**: ALL interfaces frozen BEFORE implementation
- **Contents**:
  - Input contracts (exact types, validation rules)
  - Output contracts (return types, error conditions)
  - Package dependency graph (no circular dependencies)
  - Human approval checkpoint
- **Contract Change Protocol**: If contract change needed during implementation:
  1. STOP implementation
  2. Document change request
  3. Return to @arch for re-design
  4. Get human approval
  5. Re-freeze and resume
- **NO silent contract changes allowed**

**3. Pre-Implementation Checklist Gate**
- **Template**: `.agents/templates/pre-impl-checklist.md`
- **Requirement**: ALL 10 sections MUST pass before L3 implementation
- **Key Checks**:
  - [ ] Stage plan complete with budgets
  - [ ] Interfaces locked and approved
  - [ ] ACS = 0 (no unresolved decisions)
  - [ ] Change budget validated
  - [ ] Tests specified (all executable, no TODOs)
  - [ ] Scope boundaries clear
  - [ ] Pseudocode approved (for complex logic)
  - [ ] Dependencies ready
  - [ ] Artifact structure ready
  - [ ] Previous stage complete (if multi-stage)
- **Violation Handling**: If ANY check fails, return to planning

### Workflow Artifacts

**Per-Stage Reporting** (mandatory for all stages):

```
.agents/outputs/dev/[stage-id].md     # Dev execution report
.agents/outputs/reviews/[stage-id].md # Review report with approval
```

**Report Contents**:
- Dev Report: Changes, tests, deviations from pseudocode, duration
- Review Report: Verification checklist, findings, approval decision, commit hash

**Git Commit Format**:
```
<type>: <description> (<milestone> <stage>)

[Body]

Agent-Workflow: @arch → @dev → @reviewer
Reviewed-By: @reviewer
Stage: <milestone>-<stage-number>/<total-stages>

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>
```

### ACS (Agentic Complexity Score)

**Before ANY implementation**, assess unresolved decisions:

| Score | Scope | Example |
|-------|-------|---------|
| 1 | Single file / local | Error message, timeout value |
| 10 | Cross-module / multi-file | Data flow, shared interface |
| 100 | Architecture / tech stack | Framework, database, auth strategy |

**Formula**: `ACS = Σ (each unresolved decision × scope score)`

**Verdict**:
- ACS = 0: Proceed to L3
- ACS < 10: Quick clarification needed
- ACS 10-99: Return to L1/L2 planning
- ACS ≥ 100: DO NOT start implementation

### Stage Size Metrics (Historical Data)

**Target** (from user's global CLAUDE.md and project retrospective):

| Metric | Target | Hard Limit | M3.5 Actual (Before) | P1 Target (After) |
|--------|--------|------------|---------------------|-------------------|
| Implementation Lines | <200 | 300 | ~600 avg | <200 |
| Test Lines | <200 | 400 | ~570 avg | <200 |
| Files Modified | 2-3 | 5 | ~7 avg | 2-3 |
| New Types/Stage | 1-2 | 3 | ~6 avg | 1-2 |
| Complexity | Fibonacci 3-5 | 8 | Fibonacci 8-13 | Fibonacci 3-5 |

**Post-Implementation**: Record estimated vs actual in MEMORY for calibration.

### Enforcement Mechanism

**@hive workflow** (autonomous):
- Phase 4.2: Extract and verify interface contracts
- Phase 4.3: Ask for Interface Lock approval
- Phase 4.5: Run pre-implementation checklist (NEW gate)
- Phase 5: Per-stage execution with budget tracking
- Escalation: If budget exceeded by >20%, pause and notify user

**Manual workflow**:
- Use templates in `.agents/templates/` to guide planning
- Run pre-implementation checklist before coding
- Generate per-stage reports in `.agents/outputs/dev/` and `.agents/outputs/reviews/`

### Anti-Patterns (Forbidden)

- [ ] Starting implementation without stage plan
- [ ] Modifying contracts during implementation without re-approval
- [ ] Stage >300 implementation lines (must re-slice)
- [ ] Horizontal layering (all data structures → all logic → all integrations)
- [ ] Test stubs with `TODO`, `.skip()`, `@pytest.mark.skip` (all tests must be executable)
- [ ] Suppressing linter warnings with pragmas (`#[allow]`, `// eslint-disable`, `# noqa`)
- [ ] Bypassing test gate with `--skip` or partial test runs

### References

- Stage Planning: `.agents/templates/stage-plan.md`
- Interface Lock: `.agents/templates/interface-lock.md`
- Vertical Slicing: `.agents/templates/vertical-slicing.md`
- Pre-Impl Checklist: `.agents/templates/pre-impl-checklist.md`
- Retrospective (M3.5): `.agents/outputs/retrospective.md`

## Project Notes

- Initialized on 2026-02-16 with local task management system
- SDD enforcement rules added on 2026-03-02 (P1 improvement)

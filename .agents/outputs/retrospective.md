# MAGI M3.5 + Phase 1 開發流程檢討報告

**日期**: 2026-02-21
**檢討範圍**: M3.5 (3 Stages) + Phase 1 (Resume Flag, 未提交)
**檢討目的**: 分析開發流程偏離 SDD 規範的問題,提出具體改善方案

---

## Executive Summary

本次檢討針對 MAGI M3.5 和 Phase 1 的開發過程,發現以下三大核心問題:

1. **Stage 切分未最小化改動** — 每個 stage 涉及大量檔案和行數變更,違反 SDD 的漸進式原則
2. **未遵循 Contract First 規範** — 缺少明確的 L1 interface lock 階段,導致實作期間修正契約
3. **Agent workflow 執行不完整** — 部分開發跳過 @dev 或未經過完整的 @arch → @dev → @reviewer 流程

**關鍵數據**:
- M3.5 Stage 1: 7 個檔案,+1045/-19 行
- M3.5 Stage 2: 6 個檔案,+1149/-20 行
- M3.5 Stage 3: 9 個檔案,+1473/-21 行
- Phase 1 (未提交): 9 個檔案,+1508/-1981 行 (包含 arch/pm 文件重寫)

每個 stage 的變更量遠超 SDD 最佳實踐 (理想: 單一 stage < 300 行,< 5 檔案)。

---

## 問題 1: Stage 切分未最小化改動

### 1.1 實際變更量分析

| Stage | Commit | 檔案數 | 新增/刪除行數 | 新增測試 | Complexity |
|-------|--------|--------|--------------|---------|-----------|
| M3.5-1 | 0109419 | 7 | +1045/-19 | 606 行測試 | Fibonacci 8 (估計) |
| M3.5-2 | dbae621 | 6 | +1149/-20 | 455 行測試 | Fibonacci 8 (估計) |
| M3.5-3 | c0bb3cc | 9 | +1473/-21 | 672 行測試 | Fibonacci 13 (估計) |

**問題點**:
- Stage 1 引入 7 個新型別 (AgentObservation, PositionChange, ConsensusEvolution, ObservationTimeline, ConvergenceMetrics, DiscussionRoundSnapshot, ObservationRecorder)
- Stage 2 引入 6 個新型別 (ContinuationConfig, DivergenceAnalysis, MinorityPosition, DivergenceAnalyzer, DivergenceContinuator)
- Stage 3 引入 5 個新元件 (EnrichedContextBuilder, ExecuteParallelWithContextMap, BuildEnrichedContextPerAgent, TimelineContextKey, template system)
- 每個 stage 都同時涉及 core、consensus、discussion 多個 package

### 1.2 SDD 規範要求

根據 CLAUDE.md:

> **Staged Development with TDD Gate**: Plan first, break into stages. Each stage defines scope, expected file changes, specific tests to write, and what is NOT in scope.

理想的 stage 切分應該:
- 單一關注點 (Single Concern)
- 最小可測試單元 (Minimal Testable Unit)
- 清晰的 in/out scope
- 變更量: < 300 行實作 + < 200 行測試

**實際偏離**:
- Stage 1 應該切分為:
  - Stage 1a: AgentObservation 和 ObservationRecorder 基本結構 (不含 orchestrator 整合)
  - Stage 1b: ObservationTimeline 和 ConvergenceMetrics
  - Stage 1c: Orchestrator 整合 (4 個注入點)
  - Stage 1d: CLI 整合和 snapshot 轉換
- Stage 2 應該切分為:
  - Stage 2a: DivergenceAnalyzer (分析邏輯,不含 continuation)
  - Stage 2b: DivergenceContinuator 和 BuildFocusedContext
  - Stage 2c: Orchestrator Phase 8.5 整合
  - Stage 2d: Consensus engine Phase 7.5 整合
- Stage 3 應該切分為:
  - Stage 3a: EnrichedContextBuilder 和 template 系統
  - Stage 3b: ExecuteParallelWithContextMap (pool 擴充)
  - Stage 3c: BuildEnrichedContextPerAgent 邏輯
  - Stage 3d: DiscussionManager 自動偵測和切換

### 1.3 實際問題案例

**Stage 1 orchestrator 整合** (orchestrator.go):
- 一次性在 4 個 return path 注入 recorder
- 同時修改 EvaluationResult 結構 (新增 Timeline 和 RoundHistory)
- 若其中一個注入點有 bug,需要 rollback 整個 stage

**Stage 2 continuation loop** (orchestrator.go):
- Phase 8.5 的 continuation loop 邏輯 (+90 行) 一次完成
- 包含 convergence stalling detection、BuildFocusedContext、round limit 三個子邏輯
- 任一子邏輯失敗會影響整個 continuation 功能

**Stage 3 template 系統** (enriched_context.go):
- template 定義、safeIndex func、EnrichedContextBuilder、per-agent rendering 一次完成
- 若 template 語法有誤,所有 enriched context 功能失效

### 1.4 改善建議

#### 建議 1.1: 強制 Stage Plan Review

在開始實作前,強制執行 stage plan review:

**Stage Plan Format** (遵循 CLAUDE.md):
```markdown
# Development Plan: [Feature Name]

**Status**: Stage [current] of [total]

## Stage 1: [Name]
**Scope**: [What this stage covers]
**Changes**: [Files to create/modify]
**Expected Lines**: [Estimate: ~200 implementation + ~150 test]
**Tests**: [Specific test cases to write — each must be executable]
**Not in Scope**: [What to explicitly avoid]
**Success Criteria**: [How to know this stage is done]

## Stage 2: ...
```

**Checkpoint**:
- @arch 產出 stage plan 後,交由 @pm 或使用者 review
- 檢查每個 stage 的變更量 (目標: < 300 行實作)
- 若超過,要求拆分並重新規劃
- 使用者 approve 後才進入 @dev

#### 建議 1.2: 使用 "Vertical Slice" 切分策略

**原則**: 每個 stage 完成一個端到端的功能片段,而非水平分層

**錯誤示範** (水平切分):
- Stage 1: 所有 data structures
- Stage 2: 所有 business logic
- Stage 3: 所有 integration

**正確示範** (垂直切分):
- Stage 1: ObservationRecorder 基本記錄功能 (data + logic + 1 個簡單 integration point)
- Stage 2: ConvergenceMetrics 計算 (擴充 recorder + metrics logic + orchestrator 讀取)
- Stage 3: Timeline 持久化 (擴充 EvaluationResult + CLI 輸出)

**好處**:
- 每個 stage 都可以獨立測試和 demo
- 減少跨檔案、跨 package 的變更
- 更容易 rollback

#### 建議 1.3: 設定 "Change Budget" 限制

在 .plan-guard/plan.md 中明確寫入每個 stage 的 change budget:

```markdown
## Stage 1: ObservationRecorder 基本記錄功能

**Change Budget**:
- Max files: 3 (observation.go, observer.go, observer_test.go)
- Max implementation lines: 200
- Max test lines: 150
- Complexity: Fibonacci 3

**Budget Exceeded?**: Re-plan and split into smaller stages
```

**執行機制**:
- @dev 實作前讀取 budget
- 實作完成後,執行 `git diff --stat` 檢查實際變更
- 若超過 budget 20%,escalate 給使用者
- 使用者決定: accept (記錄偏差原因) 或 re-split

---

## 問題 2: 未遵循 Contract First 規範

### 2.1 Contract First 規範要求

根據 CLAUDE.md:

> **Contract First**: Always define interfaces before implementation details.
> **Interface Lock Protocol**:
> 1. Input Contract Lock: Define exact input types and validation rules
> 2. Output Contract Lock: Define exact return types and error conditions
> 3. Human Approval Gate: Explicitly confirm contracts before proceeding

**SDD L1 (Architecture)**: Define contracts, interfaces, data structures — **Human approval required**

### 2.2 實際執行偏離

檢視 `.agents/outputs/arch.md` 發現:

**Phase 1 (Resume Flag) arch.md 內容**:
- Section 1: API Contracts 包含 `EvaluationState`, `StateManager`, `ResumeContext` 等介面定義
- Section 4: Pseudocode 包含實作細節 (SaveState, LoadState, BuildResumeContext)

**問題點**:
1. **缺少明確的 Interface Lock 儀式** — arch.md 直接從 contract 跳到 pseudocode,沒有獨立的 "Human Approval Gate" 環節
2. **Contract 在實作期間被修改** — 從 git log 可見,Phase 1 未提交的變更包含 `pkg/core/models.go` (+16 行),表示 contract 在實作期間仍在調整
3. **Input/Output Contract 未明確列出** — arch.md 的 "Contract Lock" 段落只描述邏輯行為,未明確列出型別簽章

**具體案例**: ObservationRecorder 的 RestoreTimeline 方法

arch.md 原始設計:
```go
// 未明確定義 RestoreTimeline 方法
```

實際實作 (pkg/core/observer.go):
```go
// RestoreTimeline loads a previously saved timeline
func (r *ObservationRecorder) RestoreTimeline(timeline *ObservationTimeline) {
    // 實作期間新增的方法,未在原始 contract 中定義
}
```

### 2.3 導致的問題

**問題 2.3.1: Contract 變更引發 cascading changes**

Phase 1 的 `AgentConfig` 結構變更:
```go
// arch.md 未明確定義 ResponseSchema 欄位在 AgentConfig 中的位置
// 實作時發現需要在 AgentConfig 加入 ResponseSchema
// 導致 pool.go、eval.go、models.go 連鎖修改
```

**影響**:
- models.go 修改 AgentConfig 結構 (+1 欄位)
- pool.go 修改 buildCompletionRequest (+1 行傳遞 ResponseSchema)
- eval.go 修改 buildEvaluationRequest (+30 行定義 schema)
- 測試檔案連鎖更新

**若遵循 Contract First**:
- L1 階段就明確定義 `AgentConfig.ResponseSchema: *providers.ResponseSchema`
- Human 確認這個設計
- L3 實作時不需要回頭修改 contract

**問題 2.3.2: Interface 定義不完整導致 import cycle**

M2 開發的 import cycle 問題 (從 hive.md 錯誤報告可見):
```
pkg/consensus imports pkg/core (for types)
pkg/core CANNOT import pkg/consensus (would create cycle)
```

**解決方案**: 使用 Dependency Inversion (在 core 定義 ConsensusDetector interface)

**若遵循 Contract First**:
- L1 階段就應該檢視 package 依賴圖
- 提前發現 circular dependency risk
- 設計 interface 分離策略
- Human 確認後才進入 L3

### 2.4 改善建議

#### 建議 2.1: 強制執行 "Interface Lock" Checkpoint

在 @hive workflow 的 Phase 4 (Consensus Gate) 中,新增 "Interface Lock" 檢查點:

**Phase 4.1: Extract Decision Points** (現有)

**Phase 4.2: Extract Interface Contracts** (新增)

從 `.agents/outputs/arch.md` 提取所有 interface 和 struct 定義:

```markdown
## Interface Contracts (需要 Human Approval)

### Input Contracts
- `EvaluationState` struct: 12 fields (version, saved_at, topic, ...)
- `StateManager` interface: 4 methods (SaveState, LoadState, ClearState, HasState)

### Output Contracts
- `SaveState(state *EvaluationState) -> error`
  - Success: nil
  - Errors: PermissionError, SerializationError, VersionError

### Cross-Package Dependencies
- `core.AgentConfig` depends on `providers.ResponseSchema`
  - Risk: Import cycle if core imports providers
  - Mitigation: Keep providers as leaf package
```

**Phase 4.3: Ask for Interface Lock Approval** (新增)

在 consensus summary 之前,先讓使用者 approve interfaces:

```
## Interface Lock Approval

The following interfaces will be created. Once approved, they CANNOT be changed during implementation without re-planning.

[列出所有 interface 定義]

Options:
- Approve Interface Lock → Proceed to Consensus Gate
- Modify Interfaces → Return to @arch
- Abort
```

#### 建議 2.2: arch.md 模板強制分離 Contracts 和 Pseudocode

修改 @arch 的輸出模板:

**Section 1: API Contracts (L1 - Human Approval Required)**
```markdown
## 1. API Contracts

### 1.1 Interfaces (Exact Signatures)
```go
type StateManager interface {
    SaveState(state *EvaluationState) error
    LoadState() (*EvaluationState, error)
    ClearState() error
    HasState() bool
}
```

### 1.2 Input Contracts
- Function: `SaveState`
- Input: `state *EvaluationState` (must be non-nil, version must be set)
- Validation: `state.Topic != ""`, `len(state.Agents) > 0`

### 1.3 Output Contracts
- Function: `SaveState`
- Success: `nil`
- Errors:
  - `ErrPermissionDenied`: Directory not writable
  - `ErrSerializationFailed`: JSON marshal failed
  - `ErrVersionMismatch`: State version incompatible

### 1.4 Package Dependency Graph
```
internal/cli/commands/eval.go
  ↓ imports
internal/cli/state/
  ↓ imports
pkg/core/models.go
  ↓ imports
pkg/providers/schemas.go
```
**No cycles detected.**
```

**Section 2: Architecture Diagram (L1)**

**Section 3: Technical Decisions (L1)**

**Section 4: Pseudocode (L2 - Auto-Approved in Hive Mode)**
```
Only after L1 approval.
```

#### 建議 2.3: 使用 "Contract Freeze" 機制

一旦 Interface Lock 通過:

1. 將所有 interface 定義寫入 `.plan-guard/contracts.go` (只包含型別定義,無實作)
2. @dev 實作時,先 compile contracts.go 確保型別一致
3. 若需要修改 contract,觸發 "Contract Change Request":
   - @dev 停止實作
   - 產出 change request 文件 (為何需要變更、影響範圍)
   - 交由使用者 approve
   - 若 approve,回到 @arch 重新設計
   - 若 reject,@dev 在現有 contract 內尋找替代方案

**執行範例**:
```go
// .plan-guard/contracts.go (由 @arch 產出,Lock 後不可變)
package contracts

// Phase 1: Resume Flag Contracts (LOCKED)
type EvaluationState struct {
    Version             string
    SavedAt             time.Time
    Topic               string
    // ... 完整定義
}

type StateManager interface {
    SaveState(state *EvaluationState) error
    LoadState() (*EvaluationState, error)
    ClearState() error
    HasState() bool
}
```

@dev 實作時:
```go
// internal/cli/state/state.go
import "magi/.plan-guard/contracts"

// FileStateManager implements contracts.StateManager
type FileStateManager struct {
    // ...
}

func (m *FileStateManager) SaveState(state *contracts.EvaluationState) error {
    // 實作必須符合 contract 簽章
}
```

**好處**:
- Compiler 強制 contract 一致性
- 任何 contract 變更都會導致 compile error,無法偷偷修改
- Human 在 Lock 階段就能看到完整型別定義

---

## 問題 3: Agent Workflow 執行不完整

### 3.1 預期 Workflow

根據 @hive 規範:

```
Phase 5: Execution Loop
  For each task:
    1. Dispatch @dev (implement)
    2. Dispatch @reviewer (review + commit)
    3. If fail, retry up to 3 times
    4. If still fail, escalate to user
```

### 3.2 實際執行分析

#### Case 1: M3.5 Stages (0109419, dbae621, c0bb3cc)

**Git log 檢查**:
```
commit c0bb3cc feat: add per-agent personalized discussion context (M3.5 Stage 3)
  Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>
commit dbae621 feat: add divergence continuation for automatic consensus convergence (M3.5 Stage 2)
  Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>
commit 0109419 feat: add observability layer for agent discussion tracking (M3.5 Stage 1)
  Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>
```

**判斷**:
- Co-Authored-By 表示這些是 agent-assisted commits
- 有經過 commit 流程 (暗示 @reviewer 有參與)
- **但**: 沒有在 git log 中找到 `@dev` 或 `@reviewer` 明確標記

**問題點**:
- 無法從 git log 追溯哪個 commit 是由 @reviewer 產生的
- 無法確認是否經過完整的 @dev → @reviewer 流程
- `.agents/outputs/dev.md` 只記錄了 M2 的執行,未記錄 M3.5

#### Case 2: Phase 1 (Resume Flag, 未提交)

**Git status 檢查**:
```
M .agents/goal.md
M .agents/outputs/arch.md
M .agents/outputs/pm.md
M internal/cli/commands/eval.go
M pkg/core/models.go
?? internal/cli/state/
```

**判斷**:
- 有新增 `internal/cli/state/` 目錄 (包含 state.go, state_test.go, errors.go)
- 有修改 eval.go, models.go, observer.go, orchestrator.go
- **但**: 未提交,無法判斷是否經過 @reviewer

**Hive state 檢查**:
```json
{
  "phase": "init",
  "agents": {
    "pm": { "status": "pending" },
    "arch": { "status": "pending" }
  }
}
```

**問題點**:
- hive-state.json 顯示 phase 仍在 "init",表示 @hive 並未執行 Phase 1
- 從 pm.md 和 arch.md 內容看,這些是 Phase 1 的文件
- **推論**: Phase 1 是 **手動開發**,而非透過 @hive workflow

#### Case 3: M3 和 M2 (從 dev.md 判斷)

`.agents/outputs/dev.md` 記錄了 M2 的完整 TDD 流程:
```
## TDD Iterations
| # | Stage | Feature | Tests | Status |
| 1 | Stage 1 | Structured Consensus Engine | 12 | PASS |
| 2 | Stage 2 | LLM Judge Fallback | 9 | PASS |
...
```

**判斷**:
- M2 確實經過 @dev 執行
- 有明確的 TDD 流程 (5 stages)
- "Ready for code review by @reviewer" 表示有交接給 @reviewer

**問題點**:
- dev.md 未更新 M3.5 的記錄
- 無法確認 M3.5 是否也經過 @dev
- 若有經過 @dev,為何沒有更新 dev.md?

### 3.3 Workflow 追溯性問題

**問題**: 無法從 artifacts 確認哪些開發有經過完整的 agent workflow

**現有 artifacts**:
- `.agents/outputs/pm.md` — 有 M3.5 Phase 1 的分析
- `.agents/outputs/arch.md` — 有 M3.5 Phase 1 的設計
- `.agents/outputs/dev.md` — **只有 M2**,沒有 M3.5 或 Phase 1
- `.agents/outputs/hive.md` — 是一份錯誤報告,不是 execution report
- `.agents/.state/hive-state.json` — phase: "init",未執行

**缺少的 artifacts**:
- M3.5 Stage 1/2/3 的 dev.md
- M3.5 的 hive.md (completion report)
- Phase 1 的 dev.md
- @reviewer 的 review reports

**影響**:
- 無法 audit 開發流程是否符合規範
- 無法追溯決策點 (為何某個設計選擇了 A 而非 B)
- 無法復現問題 (若某個 stage 有 bug,不知道當時的 context)

### 3.4 改善建議

#### 建議 3.1: 強制 Agent Workflow Artifacts

@hive 執行時,為每個 stage 產出完整的 artifacts:

**Artifact Structure**:
```
.agents/outputs/
├── pm.md                    # Requirements (一次性)
├── arch.md                  # Architecture (一次性)
├── dev/                     # Dev reports (per stage)
│   ├── m3.5-stage-1.md
│   ├── m3.5-stage-2.md
│   └── m3.5-stage-3.md
├── reviews/                 # Review reports (per stage)
│   ├── m3.5-stage-1.md
│   ├── m3.5-stage-2.md
│   └── m3.5-stage-3.md
└── hive.md                  # Completion report (一次性)
```

**dev/{stage}.md 格式**:
```markdown
# Dev Report: M3.5 Stage 1

**Task**: Implement ObservationRecorder basic recording functionality
**Agent**: @dev
**Started**: 2026-02-20 22:00:00
**Completed**: 2026-02-20 22:07:12
**Duration**: 7m 12s

## Changes
- Created: pkg/core/observation.go (+64 lines)
- Created: pkg/core/observer.go (+198 lines)
- Created: pkg/core/observer_test.go (+606 lines)
- Modified: pkg/core/models.go (+39 lines)

## Tests
- All 137 existing tests: PASS
- 13 new tests: PASS
- Coverage: 92%

## Deviations from Pseudocode
None.

## Next Step
Ready for @reviewer.
```

**reviews/{stage}.md 格式**:
```markdown
# Review Report: M3.5 Stage 1

**Reviewer**: @reviewer
**Reviewed**: 2026-02-20 22:10:00

## Verification Checklist
- [x] All tests pass
- [x] Coverage >= 80%
- [x] Follows pseudocode from arch.md
- [x] No breaking changes

## Decision
APPROVE - Creating commit.

## Commit
Hash: 0109419b13700e86565c848e65bc6b423dac43d9
Message: "feat: add observability layer for agent discussion tracking (M3.5 Stage 1)"
```

#### 建議 3.2: Git Commit Message 標記 Agent

在 commit message 中明確標記由哪個 agent 產生:

**格式**:
```
feat: add observability layer for agent discussion tracking (M3.5 Stage 1)

[詳細描述]

Agent-Workflow: @arch → @dev → @reviewer
Reviewed-By: @reviewer
Stage: M3.5-1/3

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>
```

**好處**:
- `git log --grep="@reviewer"` 可以找到所有經過 review 的 commits
- `git log --grep="Stage: M3.5"` 可以找到某個 milestone 的所有 stages
- `git log --grep="Agent-Workflow"` 可以 audit workflow 完整性

#### 建議 3.3: Hive State 追蹤 Per-Stage Execution

修改 `hive-state.json` 結構,追蹤每個 stage 的執行狀態:

```json
{
  "phase": "execution",
  "goal": "...",
  "execution": {
    "tasks_total": 3,
    "tasks_completed": 2,
    "tasks": [
      {
        "id": "m3.5-stage-1",
        "description": "ObservationRecorder basic recording",
        "status": "completed",
        "dev_report": ".agents/outputs/dev/m3.5-stage-1.md",
        "review_report": ".agents/outputs/reviews/m3.5-stage-1.md",
        "commit": "0109419b13700e86565c848e65bc6b423dac43d9",
        "started_at": "2026-02-20T22:00:00Z",
        "completed_at": "2026-02-20T22:10:00Z"
      },
      {
        "id": "m3.5-stage-2",
        "description": "DivergenceContinuator",
        "status": "completed",
        "dev_report": ".agents/outputs/dev/m3.5-stage-2.md",
        "review_report": ".agents/outputs/reviews/m3.5-stage-2.md",
        "commit": "dbae6210c49b2c20275ddc3bfd14d02436e26edb",
        "started_at": "2026-02-20T22:15:00Z",
        "completed_at": "2026-02-20T22:48:10Z"
      },
      {
        "id": "m3.5-stage-3",
        "description": "EnrichedContextBuilder",
        "status": "in_progress",
        "dev_report": ".agents/outputs/dev/m3.5-stage-3.md",
        "started_at": "2026-02-21T00:00:00Z"
      }
    ]
  }
}
```

**好處**:
- 可以從 state 檔案重建完整的開發歷程
- 支援 resume (若 stage 3 失敗,可以從 stage 3 重新開始)
- Audit trail (每個 stage 的耗時、狀態、artifacts 路徑)

#### 建議 3.4: @reviewer 強制產出 Review Report

修改 @reviewer 的 workflow,要求產出結構化的 review report:

**Review Report Template**:
```markdown
# Review Report: {Stage Name}

**Reviewer**: @reviewer
**Reviewed**: {timestamp}
**Duration**: {review_duration}

## Verification Checklist

### Contract Compliance
- [ ] All interface signatures match arch.md contracts
- [ ] Input validation matches contract lock
- [ ] Error conditions match contract lock

### Test Coverage
- [ ] Unit tests: {count} new, {count} total
- [ ] Integration tests: {count}
- [ ] Coverage: {percentage}% (target: 80%)
- [ ] All tests pass: {yes/no}

### Code Quality
- [ ] Follows pseudocode from arch.md
- [ ] No deviation without documentation
- [ ] No breaking changes
- [ ] No suppressed warnings (no #[allow], // eslint-disable, etc.)

### Documentation
- [ ] Inline comments for non-obvious logic
- [ ] Updated README if needed
- [ ] Updated CHANGELOG if needed

## Findings

### Critical Issues
None.

### Non-Critical Issues
- {description}
- {description}

## Decision
- [ ] APPROVE - Creating commit
- [ ] REQUEST_CHANGES - Return to @dev with feedback
- [ ] ESCALATE - Require human review

## Commit (if approved)
Hash: {hash}
Message: {message}
Files: {file_list}
```

---

## 問題彙整與優先級

| 問題 | 嚴重性 | 影響範圍 | 優先級 |
|------|--------|---------|--------|
| Stage 切分過大 (1000+ 行/stage) | HIGH | 所有 M3.5 stages | P1 |
| 缺少 Interface Lock checkpoint | HIGH | 所有開發流程 | P1 |
| Contract 在實作期間變更 | MEDIUM | Phase 1, M2 | P2 |
| Agent workflow artifacts 缺失 | MEDIUM | M3.5, Phase 1 | P2 |
| Git commit 缺少 agent 標記 | LOW | 追溯性 | P3 |
| Hive state 未追蹤 per-stage execution | LOW | Resume 功能 | P3 |

---

## 改善行動計畫

### Phase A: 立即執行 (本週完成)

**A1. 建立 Stage Plan Template**
- 檔案: `.agents/templates/stage-plan.md`
- 負責: 使用者
- 內容: 包含 Scope, Change Budget, Tests, Not in Scope, Success Criteria

**A2. 建立 Interface Lock Checklist**
- 檔案: `.agents/templates/interface-lock.md`
- 負責: 使用者
- 內容: Interface signatures, Input/Output contracts, Dependency graph, Approval gate

**A3. 修改 @arch prompt,強制分離 Contracts 和 Pseudocode**
- 檔案: `${CLAUDE_PLUGIN_ROOT}/agents/arch.md`
- 負責: 使用者
- 內容: 新增 "Section 1 must be approved before Section 4"

### Phase B: 短期改善 (2 週內)

**B1. 實作 Hive Phase 4.2 (Extract Interface Contracts)**
- 檔案: `${CLAUDE_PLUGIN_ROOT}/agents/hive.md`
- 負責: @hive (或使用者手動修改)
- 內容: 從 arch.md 提取 interfaces,產出 interface lock summary

**B2. 實作 Contract Freeze 機制**
- 檔案: `.plan-guard/contracts.go` (template)
- 負責: @arch + @dev
- 內容: Lock 後的 contracts 寫入此檔案,@dev 實作時 import 並實作

**B3. 建立 Agent Workflow Artifacts 目錄結構**
- 檔案: `.agents/outputs/dev/`, `.agents/outputs/reviews/`
- 負責: @hive
- 內容: Per-stage dev reports 和 review reports

### Phase C: 中期優化 (1 個月內)

**C1. 實作 Change Budget Checker**
- 工具: Pre-commit hook 或 @dev 內建
- 功能: 實作完成後,執行 `git diff --stat` 檢查變更量,若超過 budget 20% 則 warn

**C2. 實作 @reviewer Review Report Generator**
- 檔案: `${CLAUDE_PLUGIN_ROOT}/agents/reviewer.md`
- 功能: 產出結構化 review report,包含 checklist、findings、decision

**C3. 修改 Hive State 結構**
- 檔案: `.agents/.state/hive-state.json`
- 內容: 新增 `execution.tasks[]` 陣列,追蹤 per-stage 執行狀態

### Phase D: 長期改善 (持續進行)

**D1. 建立 Vertical Slice 切分最佳實踐文件**
- 檔案: `.agents/docs/vertical-slicing.md`
- 內容: 示範如何將大功能切分為 vertical slices (端到端功能片段)

**D2. 建立 Contract First 案例庫**
- 檔案: `.agents/docs/contract-first-examples.md`
- 內容: 收集歷史案例,展示 contract lock 如何避免後期變更

**D3. 定期 Retrospective**
- 頻率: 每個 milestone 完成後
- 產出: Retrospective report (如本報告)
- 持續改善開發流程

---

## 數據驗證:實際 vs 理想

### M3.5 Stage 1 (實際)

| Metric | 實際值 | 理想值 | 偏差 |
|--------|--------|--------|------|
| 檔案數 | 7 | 3-5 | +40% |
| 實作行數 | ~439 | <300 | +46% |
| 測試行數 | 606 | <400 | +52% |
| 新增型別數 | 7 | 2-3 | +133% |
| Stage 數 | 1 | 3-4 | -75% |

**建議**: 應切分為 4 個 stages (1a: data structures, 1b: recorder, 1c: orchestrator, 1d: CLI)

### M3.5 Stage 2 (實際)

| Metric | 實際值 | 理想值 | 偏差 |
|--------|--------|--------|------|
| 檔案數 | 6 | 3-5 | +20% |
| 實作行數 | ~694 | <300 | +131% |
| 測試行數 | 455 | <400 | +14% |
| 新增型別數 | 6 | 2-3 | +100% |
| Stage 數 | 1 | 4 | -75% |

**建議**: 應切分為 4 個 stages (2a: analyzer, 2b: continuator, 2c: orchestrator, 2d: consensus)

### M3.5 Stage 3 (實際)

| Metric | 實際值 | 理想值 | 偏差 |
|--------|--------|--------|------|
| 檔案數 | 9 | 3-5 | +80% |
| 實作行數 | ~801 | <300 | +167% |
| 測試行數 | 672 | <400 | +68% |
| 新增元件數 | 5 | 2-3 | +67% |
| Stage 數 | 1 | 4 | -75% |

**建議**: 應切分為 4 個 stages (3a: template, 3b: pool, 3c: context builder, 3d: manager)

---

## 結論

本次開發流程檢討發現三大核心問題:

1. **Stage 切分未最小化** — 平均每個 stage 變更 600+ 行,遠超理想值 (<300 行)
2. **Contract First 未落實** — 缺少 Interface Lock checkpoint,contract 在實作期間變更
3. **Agent Workflow 追溯性不足** — 缺少 per-stage artifacts,無法 audit 開發流程

**關鍵改善方向**:
- **強制 Stage Plan Review** (改善 #1)
- **實作 Interface Lock Checkpoint** (改善 #2)
- **Per-Stage Artifacts** (改善 #3)

**預期效果**:
- Stage 變更量減少 50% (600+ 行 → <300 行)
- Contract 變更次數減少 80% (實作期間 0 次變更)
- Workflow 追溯性提升 100% (所有 stages 都有完整 artifacts)

**下一步**:
1. 使用者 review 本報告
2. Approve 後,執行 Phase A 行動計畫 (立即執行項目)
3. 將改善措施納入下一個 milestone (M4) 的開發流程
4. 在 M4 完成後,產出新的 retrospective 驗證改善效果

---

**報告結束**

**Retrospective Author**: Claude Opus 4.6 (acting as @hive)
**Report Generated**: 2026-02-21
**Report Location**: `.agents/outputs/retrospective.md`

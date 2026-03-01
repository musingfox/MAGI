# Interface Lock Checklist

**Purpose**: Freeze API contracts before implementation to prevent cascading changes.

**When to use**: After L1 architecture design, before L3 implementation.

---

## Interface Lock Protocol

### Phase 1: Contract Definition (L1)

**Owner**: @arch

Define ALL interfaces, structs, function signatures, and error types before implementation.

---

## 1. Input Contracts

**For each public function/method**, define:

### Function: `[FunctionName]`

**Signature**:
```go
func [FunctionName](param1 Type1, param2 Type2) (ReturnType, error)
```

**Input Validation Rules**:
- `param1`: [Constraints, e.g., "must be non-nil", "len > 0"]
- `param2`: [Constraints, e.g., "must be in range [0, 100]"]

**Preconditions**:
- [e.g., "StateManager must be initialized before calling"]
- [e.g., "File must exist at path"]

**Example**:
```go
func SaveState(state *EvaluationState) error
```
- `state`: must be non-nil
- `state.Version`: must be set (non-empty string)
- `state.Topic`: must be non-empty
- `state.Agents`: length > 0

---

## 2. Output Contracts

**For each public function/method**, define:

### Function: `[FunctionName]`

**Success Return**:
- Type: `[Type]`
- Conditions: [e.g., "Non-nil if state exists", "Empty slice if no data"]

**Error Conditions**:

| Error Type | Condition | Recovery |
|------------|-----------|----------|
| `ErrPermissionDenied` | Directory not writable | Check file permissions |
| `ErrSerializationFailed` | JSON marshal failed | Validate data structure |
| `ErrVersionMismatch` | State version incompatible | Migrate or clear state |

**Postconditions**:
- [e.g., "State file created at ~/.magi/state.json"]
- [e.g., "All in-memory data persisted"]

**Example**:
```go
func SaveState(state *EvaluationState) error
```
- Success: `nil` (state saved to disk)
- Errors:
  - `ErrPermissionDenied`: Directory not writable → check permissions
  - `ErrSerializationFailed`: JSON marshal failed → validate state fields
  - `ErrVersionMismatch`: Version incompatible → migrate or clear

---

## 3. Interface Definitions

**List all interfaces with exact signatures**:

### Interface: `[InterfaceName]`

```go
type [InterfaceName] interface {
    Method1(param Type) (ReturnType, error)
    Method2() Type
    // ...
}
```

**Behavioral Contracts**:
- [Method behavior expectations, e.g., "Method1 must be idempotent"]
- [Thread-safety guarantees, e.g., "Safe for concurrent reads"]

**Example**:
```go
type StateManager interface {
    SaveState(state *EvaluationState) error
    LoadState() (*EvaluationState, error)
    ClearState() error
    HasState() bool
}
```

**Contracts**:
- `SaveState`: Idempotent (multiple calls with same state = same result)
- `LoadState`: Returns nil if no state exists (not an error)
- Thread-safety: NOT safe for concurrent writes (caller must serialize)

---

## 4. Data Structure Definitions

**List all structs with complete field definitions**:

### Struct: `[StructName]`

```go
type [StructName] struct {
    Field1 Type1 `json:"field1"` // [Purpose, constraints]
    Field2 Type2 `json:"field2"` // [Purpose, constraints]
    // ...
}
```

**Validation Rules**:
- [Field-level constraints]
- [Cross-field invariants]

**Example**:
```go
type EvaluationState struct {
    Version    string              `json:"version"`     // Format: "v1.0", immutable after creation
    SavedAt    time.Time           `json:"saved_at"`    // UTC timestamp
    Topic      string              `json:"topic"`       // Non-empty, max 500 chars
    Agents     []AgentConfig       `json:"agents"`      // Min length: 1
    RoundLimit int                 `json:"round_limit"` // Range: [1, 100]
}
```

**Invariants**:
- `len(Topic) > 0 && len(Topic) <= 500`
- `len(Agents) > 0`
- `RoundLimit >= 1 && RoundLimit <= 100`

---

## 5. Package Dependency Graph

**Purpose**: Detect circular dependencies early.

**Dependency Map**:
```
[PackageA]
  ↓ imports
[PackageB]
  ↓ imports
[PackageC]
```

**Circular Dependency Check**:
- [ ] No cycles detected
- [ ] If cycles exist, apply Dependency Inversion (define interfaces in higher-level package)

**Example**:
```
internal/cli/commands/eval.go
  ↓ imports
internal/cli/state/
  ↓ imports
pkg/core/models.go
  ↓ imports
pkg/providers/schemas.go (leaf package, no imports)
```

**Status**: No cycles ✓

---

## 6. Human Approval Gate

**Checklist before proceeding to L2/L3**:

- [ ] All input contracts defined with validation rules
- [ ] All output contracts defined with error conditions
- [ ] All interfaces defined with exact signatures
- [ ] All data structures defined with complete fields
- [ ] Package dependency graph verified (no cycles)
- [ ] No TBD or placeholder types (all types concrete)
- [ ] Contracts reviewed by human or @pm

**Approval Decision**:
- [ ] **APPROVE** - Contracts are frozen, proceed to implementation
- [ ] **MODIFY** - Return to @arch with feedback
- [ ] **ABORT** - Stop planning

**Signed Off By**: [Human Name / Agent Name]
**Date**: [ISO-8601 Timestamp]

---

## 7. Contract Change Protocol

**AFTER approval, contracts are FROZEN.**

If implementation reveals a contract change is needed:

1. **STOP implementation** - Do not proceed
2. **Document change request**:
   - What needs to change (interface/struct/signature)
   - Why current contract is insufficient
   - Impact analysis (which files/modules affected)
   - Proposed new contract
3. **Submit for approval**:
   - Return to @arch for re-design
   - Human reviews and approves change
4. **Re-freeze**:
   - Update contract lock document
   - Resume implementation with new contract

**No silent contract changes allowed.**

---

## 8. Contract Freeze Mechanism (Optional)

**For strongly-typed languages** (Go, TypeScript, Rust):

Create a contract definition file that implementation must conform to.

### Go Example:

**File**: `.plan-guard/contracts.go`

```go
package contracts

import "time"

// Phase 1: Resume Flag Contracts (LOCKED)

type EvaluationState struct {
    Version    string
    SavedAt    time.Time
    Topic      string
    Agents     []AgentConfig
    RoundLimit int
    // ... complete definition
}

type StateManager interface {
    SaveState(state *EvaluationState) error
    LoadState() (*EvaluationState, error)
    ClearState() error
    HasState() bool
}
```

**Implementation** must import and conform:

```go
package state

import "magi/.plan-guard/contracts"

// FileStateManager implements contracts.StateManager
type FileStateManager struct {
    stateDir string
}

func (m *FileStateManager) SaveState(state *contracts.EvaluationState) error {
    // Implementation MUST match signature
}
```

**Benefits**:
- Compiler enforces contract conformance
- Any contract change = compile error (cannot be hidden)
- Human sees complete type definitions during approval

---

## Example: Complete Interface Lock for Resume Flag Feature

### 1. Input Contracts

**Function**: `SaveState(state *EvaluationState) error`
- Input: `state` (non-nil, version set, topic non-empty, agents len > 0)
- Preconditions: StateManager initialized, state directory writable

### 2. Output Contracts

**Function**: `SaveState(state *EvaluationState) error`
- Success: `nil` (file written to `~/.magi/state.json`)
- Errors:
  - `ErrPermissionDenied`: Directory not writable
  - `ErrSerializationFailed`: JSON marshal failed
  - `ErrVersionMismatch`: State version incompatible

### 3. Interface Definitions

```go
type StateManager interface {
    SaveState(state *EvaluationState) error
    LoadState() (*EvaluationState, error)
    ClearState() error
    HasState() bool
}
```

### 4. Data Structures

```go
type EvaluationState struct {
    Version    string        `json:"version"`
    SavedAt    time.Time     `json:"saved_at"`
    Topic      string        `json:"topic"`
    Agents     []AgentConfig `json:"agents"`
    RoundLimit int           `json:"round_limit"`
    // ... 12 fields total
}
```

### 5. Dependencies

```
internal/cli/commands/eval.go
  ↓
internal/cli/state/state.go (implements StateManager)
  ↓
pkg/core/models.go (defines EvaluationState)
```

No cycles ✓

### 6. Approval

- [x] All contracts defined
- [x] No circular dependencies
- [x] Approved by: [Human]
- [x] Date: 2026-02-21

**Status**: LOCKED - Proceed to implementation.

---

## Notes

- **Contract First** prevents cascading changes during implementation
- **Explicit approval gate** ensures human reviews design before code
- **Freeze mechanism** (optional) uses compiler to enforce contracts
- **Change protocol** handles legitimate contract changes transparently

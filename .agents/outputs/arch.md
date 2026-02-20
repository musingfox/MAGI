# Architecture: MAGI M3.5 Core Enhancement

**Task**: Agent Communication Observability + Divergent State Continuation + Enriched Context
**Complexity Estimate**: 13 (Fibonacci)
**Files Involved**: 12 files (6 new + 6 modified)

## Requirements Summary

This enhancement addresses three critical gaps in the current MAGI M3 consensus system:

1. **Lost Data Problem**: Discussion round history is discarded; only final responses retained
2. **Unused Rich Data**: Confidence, Concerns, Alternatives fields are captured but never utilized
3. **Weak Continuation Logic**: PartialConsensus and Divergent states receive identical treatment

The solution introduces:
- **Observable event stream** tracking per-agent, per-round evolution
- **Divergence-aware continuation** with enriched feedback loops
- **Personalized agent context** including position history and peer analysis

All changes maintain **100% backward compatibility** with the existing 328 test suite.

---

## API Contracts

### New Types: Observability Layer

```go
// pkg/core/observation.go

package core

import "time"

// AgentObservation tracks a single agent's response in a specific round
type AgentObservation struct {
	Round          int                     `json:"round"`           // 0 = initial, 1+ = discussion rounds
	AgentName      string                  `json:"agent_name"`
	Timestamp      time.Time               `json:"timestamp"`
	ExecutionTime  time.Duration           `json:"execution_time"`
	Conclusion     string                  `json:"conclusion"`
	Confidence     float64                 `json:"confidence"`
	Reasoning      []string                `json:"reasoning"`
	Concerns       []string                `json:"concerns,omitempty"`
	Alternatives   []string                `json:"alternatives,omitempty"`
	PositionChange *PositionChange         `json:"position_change,omitempty"` // nil for round 0
	Error          string                  `json:"error,omitempty"`
}

// PositionChange tracks how an agent's position evolved from previous round
type PositionChange struct {
	PreviousConclusion string  `json:"previous_conclusion"`
	CurrentConclusion  string  `json:"current_conclusion"`
	Changed            bool    `json:"changed"`
	ConfidenceDelta    float64 `json:"confidence_delta"` // current - previous
}

// ConsensusEvolution tracks how consensus status changed across rounds
type ConsensusEvolution struct {
	Round              int             `json:"round"`
	Status             ConsensusStatus `json:"status"`
	Confidence         float64         `json:"confidence"`
	AgreementRatio     float64         `json:"agreement_ratio"` // % agreeing with majority
	OutlierCount       int             `json:"outlier_count"`
	MajorityPosition   string          `json:"majority_position"`
	ConvergenceTrend   string          `json:"convergence_trend"` // "improving", "stalling", "diverging"
}

// ObservationTimeline contains the complete observable history of an evaluation
type ObservationTimeline struct {
	Observations       []AgentObservation   `json:"observations"`
	ConsensusHistory   []ConsensusEvolution `json:"consensus_history"`
	PositionChanges    map[string][]PositionChange `json:"position_changes"` // agentName -> changes
	ConvergenceMetrics *ConvergenceMetrics  `json:"convergence_metrics"`
}

// ConvergenceMetrics quantifies how discussion evolved toward consensus
type ConvergenceMetrics struct {
	InitialAgreementRatio float64 `json:"initial_agreement_ratio"`
	FinalAgreementRatio   float64 `json:"final_agreement_ratio"`
	AgreementDelta        float64 `json:"agreement_delta"` // final - initial
	AgentsConverged       int     `json:"agents_converged"` // # agents who changed to majority
	AgentsDiverged        int     `json:"agents_diverged"`  // # agents who changed away from majority
	RoundsToConverge      int     `json:"rounds_to_converge"` // -1 if never reached
}
```

### Modified Types: Enhanced Results

```go
// pkg/core/models.go (MODIFICATIONS)

// EvaluationResult - ADD new fields (backward compatible via zero values)
type EvaluationResult struct {
	ID                     string                `json:"id"`
	Topic                  string                `json:"topic"`
	AgentResponses         []AgentResponse       `json:"agent_responses"`
	ConsensusResult        *ConsensusResult      `json:"consensus_result"`
	DiscussionRounds       int                   `json:"discussion_rounds"`
	TotalTime              time.Duration         `json:"total_time"`
	ClarificationNeeded    bool                  `json:"clarification_needed"`
	ClarificationQuestions []string              `json:"clarification_questions,omitempty"`
	FinalConclusion        string                `json:"final_conclusion,omitempty"`
	Status                 EvaluationStatusType  `json:"status"`

	// NEW: Observability data (nil for backward compat)
	Timeline               *ObservationTimeline  `json:"timeline,omitempty"`

	// NEW: Per-round snapshots (empty for backward compat)
	RoundHistory           []DiscussionRoundSnapshot `json:"round_history,omitempty"`
}

// DiscussionRoundSnapshot captures state of one discussion round
type DiscussionRoundSnapshot struct {
	RoundNumber     int               `json:"round_number"`
	Responses       []AgentResponse   `json:"responses"`
	ConsensusResult *ConsensusResult  `json:"consensus_result"`
	StartTime       time.Time         `json:"start_time"`
	EndTime         time.Time         `json:"end_time"`
}

// ConsensusResult - ADD convergence guidance fields
type ConsensusResult struct {
	Status           ConsensusStatus `json:"status"`
	Confidence       float64         `json:"confidence"`
	MajorityPosition string          `json:"majority_position,omitempty"`
	AgreementPoints  []string        `json:"agreement_points"`
	DivergentPoints  []string        `json:"divergent_points"`
	OutlierAgents    []string        `json:"outlier_agents,omitempty"`
	Reasoning        string          `json:"reasoning"`

	// NEW: Divergence continuation metadata (empty for backward compat)
	DivergenceAnalysis *DivergenceAnalysis `json:"divergence_analysis,omitempty"`
}

// DivergenceAnalysis provides structured insight for continuation
type DivergenceAnalysis struct {
	MinorityPositions []MinorityPosition `json:"minority_positions"`
	AgreementRatio    float64            `json:"agreement_ratio"`
	ConfidenceSpread  float64            `json:"confidence_spread"` // max - min confidence
	SuggestedFocus    []string           `json:"suggested_focus"`   // key points to address
}

// MinorityPosition represents a dissenting view
type MinorityPosition struct {
	Position     string   `json:"position"`
	AgentNames   []string `json:"agent_names"`
	Concerns     []string `json:"concerns"`
	Alternatives []string `json:"alternatives"`
}
```

---

## Architecture Diagram

```mermaid
graph TB
    subgraph "Orchestrator (9 Phases)"
        Init[Phase 1-4: Init + Validate + Execute]
        Consensus[Phase 5-6: Consensus Detection]
        Discussion[Phase 7-8: Discussion Loop]
        Finalize[Phase 9: Finalize + Generate Clarifications]
    end

    subgraph "Enhancement 1: Observation System"
        Observer[ObservationRecorder]
        Timeline[ObservationTimeline]
        Metrics[ConvergenceMetrics]
    end

    subgraph "Enhancement 2: Divergence Handler"
        DivAnalyzer[DivergenceAnalyzer]
        Continuator[DivergenceContinuator]
        FocusBuilder[FocusedContextBuilder]
    end

    subgraph "Enhancement 3: Rich Context Builder"
        CtxEnricher[ContextEnricher]
        PersonalCtx[PersonalizedContextBuilder]
        ConsensusSum[ConsensusSummarizer]
    end

    Init --> Consensus
    Consensus --> Observer
    Observer --> Timeline

    Consensus --> DivAnalyzer
    DivAnalyzer -->|PartialConsensus/Divergent| Continuator
    Continuator --> FocusBuilder

    Discussion --> Observer
    Discussion --> CtxEnricher
    CtxEnricher --> PersonalCtx
    PersonalCtx --> ConsensusSum

    Observer --> Metrics
    FocusBuilder --> PersonalCtx

    Discussion --> Finalize
    Finalize --> Timeline

    style Observer fill:#9f9,stroke:#333
    style DivAnalyzer fill:#f99,stroke:#333
    style CtxEnricher fill:#99f,stroke:#333
```

### Data Flow: Observable Timeline Construction

```mermaid
sequenceDiagram
    participant O as Orchestrator
    participant AP as AgentPool
    participant Obs as ObservationRecorder
    participant TL as Timeline

    O->>AP: ExecuteParallel(round=0)
    AP-->>O: []AgentResponse
    O->>Obs: RecordRound(0, responses)
    Obs->>TL: Add AgentObservations

    loop Discussion Rounds
        O->>AP: ExecuteParallel(round=N, enrichedContext)
        AP-->>O: []AgentResponse
        O->>Obs: RecordRound(N, responses)
        Obs->>Obs: DetectPositionChanges(prev, current)
        Obs->>TL: Add AgentObservations + PositionChanges
        Obs->>TL: Add ConsensusEvolution
    end

    O->>Obs: Finalize()
    Obs->>TL: Calculate ConvergenceMetrics
    Obs-->>O: ObservationTimeline
```

---

## Technical Decisions

### Decision 1: Zero-Value Backward Compatibility
**Decision**: All new fields use pointer types or empty slices as zero values
**Rationale**:
- Existing tests marshal/unmarshal results; adding nil/empty fields causes no breakage
- `*ObservationTimeline` is nil if observability disabled → existing JSON output unchanged
- `[]DiscussionRoundSnapshot` empty when discussion not used → existing tests pass
**Alternatives Considered**:
- Feature flags: Rejected (adds complexity, reduces discoverability)
- V2 result struct: Rejected (breaks type compatibility, requires migration)

### Decision 2: Observer Pattern for Data Collection
**Decision**: Introduce `ObservationRecorder` as stateful aggregator during evaluation
**Rationale**:
- Orchestrator already has complex 9-phase flow; injecting observation calls is cleaner than refactoring
- Recorder maintains round-to-round state (previous responses) without polluting Orchestrator
- Can be disabled (nil check) for performance-sensitive scenarios
**Alternatives Considered**:
- Event bus: Rejected (overkill, adds async complexity)
- Inline tracking in Orchestrator: Rejected (violates SRP, harder to test)

### Decision 3: Divergence Continuation as Opt-In Enhancement
**Decision**: `DivergenceContinuator` runs additional rounds only when explicitly configured
**Rationale**:
- Default behavior unchanged: PartialConsensus/Divergent → generate clarifications and exit
- New config flag `ContinuationConfig.EnableDivergenceHandling` gates the feature
- Graceful degradation if disabled: existing 3-round max applies
**Alternatives Considered**:
- Always-on continuation: Rejected (breaks existing timeout assumptions)
- Separate API endpoint: Rejected (splits user experience)

### Decision 4: Personalized Context via Template System
**Decision**: Use text/template for agent-specific context injection
**Rationale**:
- Each agent gets "You previously said X" context without hardcoding format
- Template data includes: own history, peer summaries, consensus analysis
- Testable via golden file tests
**Alternatives Considered**:
- String concatenation: Rejected (unmaintainable, hard to read)
- Structured JSON context: Rejected (LLMs parse natural language better than JSON)

### Decision 5: Three-Stage Implementation Strategy
**Decision**: Stage 1 (Observability), Stage 2 (Divergence), Stage 3 (Rich Context)
**Rationale**:
- Each stage independently valuable and testable
- Stage 1 required for Stages 2/3 (timeline data feeds context)
- Allows early user feedback on observability UX before continuation logic
**Alternatives Considered**:
- Single big-bang release: Rejected (risky, hard to debug failures)
- Feature branches per enhancement: Rejected (merge conflicts, integration delays)

---

## Implementation Plan

### Stage 1: Observability Layer (Files: 4 new, 2 modified)

**Goal**: Capture and preserve complete discussion history without changing evaluation logic.

#### Files to Create

##### 1. `pkg/core/observation.go`
- **Purpose**: Define observation data structures
- **Exports**:
  - `AgentObservation`, `PositionChange`, `ConsensusEvolution`
  - `ObservationTimeline`, `ConvergenceMetrics`
- **Dependencies**: `time`, `pkg/core` (models.go)
- **Lines**: ~120

##### 2. `pkg/core/observer.go`
- **Purpose**: Implement observation recording logic
- **Exports**:
  - `ObservationRecorder` struct
  - `NewObservationRecorder()`
  - `RecordRound()`, `Finalize()`, `GetTimeline()`
- **Dependencies**: `pkg/core/observation.go`, `pkg/core/models.go`
- **Lines**: ~200

##### 3. `pkg/core/observer_test.go`
- **Purpose**: Unit tests for observer
- **Test Cases**:
  - TestRecordInitialRound
  - TestRecordDiscussionRound
  - TestDetectPositionChanges
  - TestCalculateConvergenceMetrics
  - TestEmptyObservation
- **Lines**: ~250

##### 4. `pkg/core/convergence.go`
- **Purpose**: Convergence metrics calculation
- **Exports**:
  - `CalculateConvergenceMetrics(timeline) *ConvergenceMetrics`
  - `DetectConvergenceTrend(prev, current ConsensusEvolution) string`
- **Dependencies**: `pkg/core/observation.go`
- **Lines**: ~100

#### Files to Modify

##### 5. `pkg/core/models.go`
- **Changes**: Add new fields to `EvaluationResult` and `ConsensusResult`
- **Location**:
  - Line 42-54: Add `Timeline *ObservationTimeline`, `RoundHistory []DiscussionRoundSnapshot`
  - Line 102-111: Add `DivergenceAnalysis *DivergenceAnalysis`
- **New Types**: `DiscussionRoundSnapshot`, `DivergenceAnalysis`, `MinorityPosition`
- **Impact**: Zero-value compatible, no test changes required
- **Lines Changed**: +35 lines

##### 6. `pkg/core/orchestrator.go`
- **Changes**: Inject observer into evaluation flow
- **Location**:
  - Line 92-94: Initialize `ObservationRecorder` after evaluationID creation
  - Line 156-159: Call `recorder.RecordRound(0, validResponses, nil)` after initial execution
  - Line 258-263: Call `recorder.RecordRound(roundNum, newResponses, consensusResult)` in discussion loop (via DiscussionManager)
  - Line 294-304: Call `recorder.Finalize()` and attach `result.Timeline = recorder.GetTimeline()`
- **Impact**: Observer injection is nil-safe; existing tests see nil timeline
- **Lines Changed**: +8 lines (4 injection points)

**Stage 1 Test Strategy**:
- Unit tests for `ObservationRecorder` (observer_test.go)
- Integration test: Run existing `orchestrator_integration_test.go`, verify `Timeline != nil`
- Regression: Run full suite (`go test ./...`), expect 328 passes

---

### Stage 2: Divergence Continuation (Files: 2 new, 3 modified)

**Goal**: Automatically continue discussion when PartialConsensus/Divergent detected.

#### Files to Create

##### 7. `pkg/core/divergence.go`
- **Purpose**: Divergence analysis and continuation logic
- **Exports**:
  - `DivergenceAnalyzer` struct
  - `AnalyzeDivergence(responses, consensus) *DivergenceAnalysis`
  - `DivergenceContinuator` struct
  - `ShouldContinue(consensus, round) bool`
  - `ContinuationConfig` struct (MaxExtraRounds, MinConvergenceDelta)
- **Dependencies**: `pkg/core/models.go`, `pkg/core/observation.go`
- **Lines**: ~180

##### 8. `pkg/core/divergence_test.go`
- **Purpose**: Unit tests for divergence handling
- **Test Cases**:
  - TestAnalyzeDivergence_PartialConsensus
  - TestAnalyzeDivergence_Divergent
  - TestShouldContinue_ConvergenceImproving
  - TestShouldContinue_Stalling
  - TestShouldContinue_MaxRoundsExceeded
- **Lines**: ~200

#### Files to Modify

##### 9. `pkg/core/models.go`
- **Changes**: Add `ContinuationConfig` to `EvaluationRequest`
- **Location**: Line 21-29, add field `ContinuationConfig *ContinuationConfig`
- **New Type**:
  ```go
  type ContinuationConfig struct {
      EnableDivergenceHandling bool    // default false (backward compat)
      MaxExtraRounds           int     // beyond MaxDiscussionRounds
      MinConvergenceDelta      float64 // minimum improvement to continue
      FocusOnOutliers          bool    // prioritize outlier concerns
  }
  ```
- **Impact**: Nil pointer = disabled, existing behavior preserved
- **Lines Changed**: +12 lines

##### 10. `pkg/core/orchestrator.go`
- **Changes**: Add divergence continuation loop after initial discussion
- **Location**: Line 287-315 (between Phase 8 discussion and Phase 9 finalization)
- **Pseudocode**:
  ```pseudocode
  // After initial discussion rounds (line 288)
  if req.ContinuationConfig != nil && req.ContinuationConfig.EnableDivergenceHandling {
      analyzer := NewDivergenceAnalyzer()
      continuator := NewDivergenceContinuator(req.ContinuationConfig)

      for continuator.ShouldContinue(finalConsensus, discussionRounds) {
          // Build focused context highlighting divergent points
          focusedContext := buildFocusedContext(finalConsensus.DivergenceAnalysis)

          // Run one more round
          agentPool := NewAgentPool(req.Agents, factory, timeout)
          newResponses := agentPool.ExecuteParallel(ctx, focusedContext)

          // Detect consensus
          newConsensus := consensusEngine.DetectConsensus(ctx, newResponses)

          // Record observation
          recorder.RecordRound(discussionRounds+1, newResponses, newConsensus)

          // Update state
          finalConsensus = newConsensus
          finalResponses = newResponses
          discussionRounds++

          // Check convergence
          if newConsensus.Status == ConsensusReached {
              break
          }
      }
  }
  ```
- **Impact**: Only runs if `ContinuationConfig != nil`, existing tests unaffected
- **Lines Changed**: +30 lines

##### 11. `pkg/consensus/structured.go`
- **Changes**: Populate `DivergenceAnalysis` when status != ConsensusReached
- **Location**: Line 108-116 (before returning ConsensusResult)
- **Pseudocode**:
  ```pseudocode
  // After Phase 7: Identify outliers (line 102)
  var divergenceAnalysis *DivergenceAnalysis
  if status != ConsensusReached {
      divergenceAnalysis = &DivergenceAnalysis{
          MinorityPositions: buildMinorityPositions(responses, outliers),
          AgreementRatio:    agreementRatio,
          ConfidenceSpread:  maxConfidence - minConfidence,
          SuggestedFocus:    extractTopDivergentPoints(divergentPoints, 3),
      }
  }

  return &ConsensusResult{
      // existing fields...
      DivergenceAnalysis: divergenceAnalysis,
  }
  ```
- **Impact**: Adds analysis data to result; backward compatible (nil for consensus)
- **Lines Changed**: +15 lines

**Stage 2 Test Strategy**:
- Unit tests for `DivergenceAnalyzer` and `DivergenceContinuator`
- Integration test: Enable `ContinuationConfig`, verify extra rounds triggered
- Regression: Verify existing tests (without ContinuationConfig) still pass

---

### Stage 3: Enriched Context Builder (Files: 2 new, 3 modified)

**Goal**: Provide agents with personalized, rich context including their own history and peer analysis.

#### Files to Create

##### 12. `pkg/discussion/enriched_context.go`
- **Purpose**: Build personalized discussion context for each agent
- **Exports**:
  - `EnrichedContextBuilder` struct
  - `BuildEnrichedContext(agentName, topic, timeline, consensus) string`
  - `contextTemplate` (text/template)
- **Dependencies**: `pkg/core/observation.go`, `pkg/discussion/context.go`, `text/template`
- **Lines**: ~150

##### 13. `pkg/discussion/enriched_context_test.go`
- **Purpose**: Unit tests for enriched context
- **Test Cases**:
  - TestBuildEnrichedContext_InitialRound
  - TestBuildEnrichedContext_WithHistory
  - TestBuildEnrichedContext_PositionChanged
  - TestBuildEnrichedContext_Outlier
  - TestContextTemplate_GoldenFile
- **Lines**: ~180

#### Files to Modify

##### 14. `pkg/discussion/context.go`
- **Changes**: Add `BuildEnrichedContextPerAgent()` function
- **Location**: After line 36 (end of BuildDiscussionContext)
- **New Function**:
  ```go
  // BuildEnrichedContextPerAgent builds personalized context for each agent
  // Returns map[agentName]context
  func BuildEnrichedContextPerAgent(
      agentNames []string,
      topic string,
      timeline *core.ObservationTimeline,
      consensus *core.ConsensusResult,
  ) map[string]string {
      if timeline == nil {
          // Fallback to uniform context
          uniformContext := BuildDiscussionContext(getLatestResponses(timeline), topic)
          result := make(map[string]string)
          for _, name := range agentNames {
              result[name] = uniformContext
          }
          return result
      }

      builder := NewEnrichedContextBuilder()
      contexts := make(map[string]string)
      for _, name := range agentNames {
          contexts[name] = builder.BuildEnrichedContext(name, topic, timeline, consensus)
      }
      return contexts
  }
  ```
- **Impact**: Existing `BuildDiscussionContext` unchanged, new function is additive
- **Lines Changed**: +25 lines

##### 15. `pkg/discussion/manager.go`
- **Changes**: Use enriched context when timeline available
- **Location**: Line 86 (replacing BuildDiscussionContext call)
- **Pseudocode**:
  ```pseudocode
  // Phase 2: Build discussion context (line 86)
  var discussionContexts map[string]string

  // Check if we have timeline data (from orchestrator)
  if timeline := getTimelineFromContext(ctx); timeline != nil {
      agentNames := extractAgentNames(req.Agents)
      discussionContexts = BuildEnrichedContextPerAgent(
          agentNames,
          req.Topic,
          timeline,
          currentConsensus, // from previous round
      )
  } else {
      // Fallback to uniform context (backward compat)
      uniformContext := BuildDiscussionContext(currentResponses, req.Topic)
      discussionContexts = make(map[string]string)
      for _, agent := range req.Agents {
          discussionContexts[agent.Name] = uniformContext
      }
  }

  // Phase 3: Re-evaluate with enriched context (line 89)
  agentPool := core.NewAgentPool(req.Agents, m.factory, defaultTimeout)
  newResponses := agentPool.ExecuteParallelWithContextMap(ctx, discussionContexts)
  ```
- **Impact**: Requires new AgentPool method `ExecuteParallelWithContextMap`
- **Lines Changed**: +12 lines

##### 16. `pkg/core/pool.go`
- **Changes**: Add `ExecuteParallelWithContextMap()` method
- **Location**: After line 138 (end of ExecuteParallel)
- **New Method**:
  ```go
  // ExecuteParallelWithContextMap executes agents with per-agent context
  func (p *AgentPool) ExecuteParallelWithContextMap(
      ctx context.Context,
      contextMap map[string]string,
  ) ([]AgentResponse, error) {
      // Similar to ExecuteParallel, but use contextMap[agent.Name] as prompt
      // Falls back to uniform context if agent not in map
      // Implementation delegates to ExecuteParallel after resolving contexts

      // Validate all agents have context
      for _, agent := range p.agents {
          if _, ok := contextMap[agent.Name]; !ok {
              return nil, fmt.Errorf("missing context for agent: %s", agent.Name)
          }
      }

      // Use goroutine pool with per-agent prompts
      // (similar structure to existing ExecuteParallel)
  }
  ```
- **Impact**: Additive method, existing `ExecuteParallel` unchanged
- **Lines Changed**: +45 lines

##### 17. `pkg/core/orchestrator.go`
- **Changes**: Pass timeline to DiscussionManager via context
- **Location**: Line 243-249 (before facilitator.FacilitateDiscussion)
- **Pseudocode**:
  ```pseudocode
  // Before calling FacilitateDiscussion (line 251)
  if recorder != nil {
      // Inject timeline into context for DiscussionManager to use
      discCtx := context.WithValue(evalCtx, timelineContextKey, recorder.GetTimeline())
      discResult, discErr := facilitator.FacilitateDiscussion(discCtx, discReq)
  } else {
      // Fallback without timeline
      discResult, discErr := facilitator.FacilitateDiscussion(evalCtx, discReq)
  }
  ```
- **Impact**: Timeline injection via context avoids changing DiscussionFacilitatorRequest interface
- **Lines Changed**: +5 lines

**Stage 3 Test Strategy**:
- Unit tests for `EnrichedContextBuilder` with golden file comparison
- Integration test: Verify agents receive different contexts (log inspection)
- Regression: Full suite passes with enriched context enabled

---

## Context Template Design

### Template Structure

```text
# Evaluation Topic
{{ .Topic }}

---

## Your Previous Analysis

{{ if .HasHistory }}
**Round {{ .PreviousRound }}**: You concluded "{{ .PreviousConclusion }}" (confidence: {{ .PreviousConfidence }})

Your reasoning:
{{ range .PreviousReasoning }}
- {{ . }}
{{ end }}

{{ if .PreviousConcerns }}
Your concerns:
{{ range .PreviousConcerns }}
- {{ . }}
{{ end }}
{{ end }}

{{ if .PreviousAlternatives }}
Alternatives you considered:
{{ range .PreviousAlternatives }}
- {{ . }}
{{ end }}
{{ end }}

{{ else }}
This is your first analysis of this topic.
{{ end }}

---

## Other Agents' Perspectives

{{ if .IsOutlier }}
**Note**: Your previous conclusion differed from the majority position.
{{ end }}

**Current Consensus Status**: {{ .ConsensusStatus }} ({{ .AgreementRatio }}% agreement)

**Majority Position**: {{ .MajorityPosition }}

**Agreement Points** (mentioned by most agents):
{{ range .AgreementPoints }}
- {{ . }}
{{ end }}

{{ if .DivergentPoints }}
**Divergent Points** (areas of disagreement):
{{ range .DivergentPoints }}
- {{ . }}
{{ end }}
{{ end }}

{{ if .MinorityPositions }}
**Minority Positions**:
{{ range .MinorityPositions }}
- **Position**: {{ .Position }}
  - **Agents**: {{ .AgentNames }}
  {{ if .Concerns }}
  - **Concerns**: {{ range .Concerns }}{{ . }}; {{ end }}
  {{ end }}
{{ end }}
{{ end }}

---

## Guidance

{{ if eq .ConsensusStatus "partial_consensus" }}
You are close to consensus. Consider:
1. Are your concerns addressed by the majority reasoning?
2. Is your alternative position materially different or just phrased differently?
3. What additional evidence would change your position?
{{ else if eq .ConsensusStatus "divergent" }}
There is significant disagreement. Focus on:
1. {{ index .SuggestedFocus 0 }}
2. {{ index .SuggestedFocus 1 }}
3. {{ index .SuggestedFocus 2 }}

Be specific about what assumptions or evidence would need to change your view.
{{ else }}
Provide your updated analysis considering the perspectives above.
{{ end }}
```

### Template Data Structure

```go
// pkg/discussion/enriched_context.go

type ContextData struct {
	Topic                 string
	HasHistory            bool
	PreviousRound         int
	PreviousConclusion    string
	PreviousConfidence    float64
	PreviousReasoning     []string
	PreviousConcerns      []string
	PreviousAlternatives  []string
	IsOutlier             bool
	ConsensusStatus       string
	AgreementRatio        float64
	MajorityPosition      string
	AgreementPoints       []string
	DivergentPoints       []string
	MinorityPositions     []MinorityPositionData
	SuggestedFocus        []string
}

type MinorityPositionData struct {
	Position   string
	AgentNames string // comma-separated
	Concerns   []string
}
```

---

## Integration Points

### Orchestrator → Observer
- **When**: After each round (initial + discussion)
- **Data Flow**: `[]AgentResponse` → `ObservationRecorder.RecordRound()`
- **Return**: None (observer accumulates state)
- **Integration**: Inject at lines 156, 258 in orchestrator.go

### Orchestrator → DivergenceContinuator
- **When**: After initial discussion rounds, before finalization
- **Data Flow**: `ConsensusResult` → `ShouldContinue()` → bool
- **Return**: Continue/stop decision
- **Integration**: New loop at line 287-315 in orchestrator.go

### DiscussionManager → EnrichedContextBuilder
- **When**: Before each discussion round (when timeline available)
- **Data Flow**: `ObservationTimeline` + `ConsensusResult` → `BuildEnrichedContext()` → per-agent contexts
- **Return**: `map[string]string`
- **Integration**: Replace line 86 context building in manager.go

### AgentPool → Per-Agent Prompts
- **When**: Discussion rounds with enriched context
- **Data Flow**: `map[agentName]context` → goroutine with specific prompt
- **Return**: `[]AgentResponse`
- **Integration**: New method `ExecuteParallelWithContextMap()` in pool.go

### Observer → EvaluationResult
- **When**: Finalization (Phase 9)
- **Data Flow**: `ObservationRecorder.GetTimeline()` → `result.Timeline`
- **Return**: Complete timeline
- **Integration**: Line 294-304 in orchestrator.go

---

## Testing Strategy

### Stage 1: Observability Tests

**Unit Tests** (`pkg/core/observer_test.go`):
```go
func TestRecordInitialRound(t *testing.T) {
    recorder := NewObservationRecorder()
    responses := []AgentResponse{
        {AgentName: "A1", StructuredData: &AgentStructuredResponse{
            Conclusion: "Approve", Confidence: 0.8,
        }},
    }

    recorder.RecordRound(0, responses, nil)
    timeline := recorder.GetTimeline()

    assert.Len(t, timeline.Observations, 1)
    assert.Equal(t, 0, timeline.Observations[0].Round)
    assert.Nil(t, timeline.Observations[0].PositionChange)
}

func TestDetectPositionChanges(t *testing.T) {
    recorder := NewObservationRecorder()

    // Round 0
    round0 := []AgentResponse{{AgentName: "A1", StructuredData: &AgentStructuredResponse{
        Conclusion: "Reject", Confidence: 0.6,
    }}}
    recorder.RecordRound(0, round0, nil)

    // Round 1 - position changed
    round1 := []AgentResponse{{AgentName: "A1", StructuredData: &AgentStructuredResponse{
        Conclusion: "Approve", Confidence: 0.8,
    }}}
    recorder.RecordRound(1, round1, nil)

    timeline := recorder.GetTimeline()
    assert.True(t, timeline.Observations[1].PositionChange.Changed)
    assert.Equal(t, "Reject", timeline.Observations[1].PositionChange.PreviousConclusion)
    assert.Equal(t, 0.2, timeline.Observations[1].PositionChange.ConfidenceDelta)
}
```

**Integration Test** (`pkg/core/orchestrator_integration_test.go`):
```go
func TestEvaluate_WithObservability(t *testing.T) {
    // Use existing test setup
    factory := setupMockFactory()
    orchestrator := NewDefaultOrchestrator(factory).
        WithConsensusBuilder(mockConsensusBuilder).
        WithDiscussionFactory(mockDiscussionFactory)

    req := EvaluationRequest{
        Topic: "Test topic",
        Agents: []AgentConfig{...},
        MaxDiscussionRounds: 2,
    }

    result, err := orchestrator.Evaluate(context.Background(), req)
    require.NoError(t, err)

    // Verify timeline exists
    assert.NotNil(t, result.Timeline)
    assert.NotEmpty(t, result.Timeline.Observations)
    assert.NotEmpty(t, result.Timeline.ConsensusHistory)

    // Verify convergence metrics
    assert.NotNil(t, result.Timeline.ConvergenceMetrics)
}
```

**Regression Verification**:
```bash
go test ./... -v -count=1
# Expected: All 328 tests pass
```

---

### Stage 2: Divergence Tests

**Unit Tests** (`pkg/core/divergence_test.go`):
```go
func TestShouldContinue_ConvergenceImproving(t *testing.T) {
    config := &ContinuationConfig{
        EnableDivergenceHandling: true,
        MaxExtraRounds:           2,
        MinConvergenceDelta:      0.05,
    }
    continuator := NewDivergenceContinuator(config)

    // Round 1: 60% agreement
    consensus1 := &ConsensusResult{
        Status:           PartialConsensus,
        DivergenceAnalysis: &DivergenceAnalysis{AgreementRatio: 0.6},
    }

    // Round 2: 70% agreement (improved by 10%, > 5% threshold)
    consensus2 := &ConsensusResult{
        Status:           PartialConsensus,
        DivergenceAnalysis: &DivergenceAnalysis{AgreementRatio: 0.7},
    }

    continuator.recordHistory(consensus1)
    assert.True(t, continuator.ShouldContinue(consensus2, 1))
}

func TestShouldContinue_Stalling(t *testing.T) {
    config := &ContinuationConfig{
        EnableDivergenceHandling: true,
        MaxExtraRounds:           2,
        MinConvergenceDelta:      0.05,
    }
    continuator := NewDivergenceContinuator(config)

    // Round 1: 60% agreement
    consensus1 := &ConsensusResult{
        Status:           PartialConsensus,
        DivergenceAnalysis: &DivergenceAnalysis{AgreementRatio: 0.6},
    }

    // Round 2: 62% agreement (improved by 2%, < 5% threshold)
    consensus2 := &ConsensusResult{
        Status:           PartialConsensus,
        DivergenceAnalysis: &DivergenceAnalysis{AgreementRatio: 0.62},
    }

    continuator.recordHistory(consensus1)
    assert.False(t, continuator.ShouldContinue(consensus2, 1),
        "Should stop when improvement < threshold")
}
```

**Integration Test**:
```go
func TestEvaluate_DivergenceContinuation(t *testing.T) {
    factory := setupMockFactory()
    orchestrator := NewDefaultOrchestrator(factory).
        WithConsensusBuilder(mockConsensusBuilder).
        WithDiscussionFactory(mockDiscussionFactory)

    req := EvaluationRequest{
        Topic:               "Divergent topic",
        Agents:              []AgentConfig{...},
        MaxDiscussionRounds: 2,
        ContinuationConfig: &ContinuationConfig{
            EnableDivergenceHandling: true,
            MaxExtraRounds:           2,
            MinConvergenceDelta:      0.05,
        },
    }

    // Mock: initial rounds divergent, extra rounds converge
    result, err := orchestrator.Evaluate(context.Background(), req)
    require.NoError(t, err)

    // Verify extra rounds were executed
    assert.Greater(t, result.DiscussionRounds, req.MaxDiscussionRounds)
    assert.Equal(t, StatusConsensus, result.Status)
}
```

---

### Stage 3: Enriched Context Tests

**Unit Tests** (`pkg/discussion/enriched_context_test.go`):
```go
func TestBuildEnrichedContext_WithHistory(t *testing.T) {
    timeline := &core.ObservationTimeline{
        Observations: []core.AgentObservation{
            {Round: 0, AgentName: "A1", Conclusion: "Reject", Confidence: 0.6},
            {Round: 1, AgentName: "A1", Conclusion: "Approve", Confidence: 0.8,
                PositionChange: &core.PositionChange{
                    Changed: true, PreviousConclusion: "Reject",
                }},
        },
    }

    consensus := &core.ConsensusResult{
        Status:           core.PartialConsensus,
        MajorityPosition: "Approve",
        DivergenceAnalysis: &core.DivergenceAnalysis{
            AgreementRatio: 0.75,
        },
    }

    builder := NewEnrichedContextBuilder()
    context := builder.BuildEnrichedContext("A1", "Test topic", timeline, consensus)

    assert.Contains(t, context, "You concluded \"Approve\"")
    assert.Contains(t, context, "confidence: 0.8")
    assert.Contains(t, context, "Your previous conclusion differed") // position changed
}

func TestContextTemplate_GoldenFile(t *testing.T) {
    // Load golden file test case
    goldenPath := "testdata/enriched_context_golden.txt"

    builder := NewEnrichedContextBuilder()
    context := builder.BuildEnrichedContext("A1", "Test", mockTimeline, mockConsensus)

    if *update {
        os.WriteFile(goldenPath, []byte(context), 0644)
    }

    expected, _ := os.ReadFile(goldenPath)
    assert.Equal(t, string(expected), context)
}
```

**Integration Test**:
```go
func TestDiscussionManager_EnrichedContext(t *testing.T) {
    // Mock factory that logs received prompts
    factory := &LoggingMockFactory{}
    manager := NewDiscussionManager(factory)

    timeline := &core.ObservationTimeline{...} // with history
    ctx := context.WithValue(context.Background(), timelineContextKey, timeline)

    req := DiscussionRequest{
        Topic:            "Test",
        Agents:           []core.AgentConfig{
            {Name: "A1"}, {Name: "A2"},
        },
        InitialResponses: mockResponses,
        MaxRounds:        1,
    }

    manager.FacilitateDiscussion(ctx, req)

    // Verify different prompts sent to different agents
    prompts := factory.GetRecordedPrompts()
    assert.NotEqual(t, prompts["A1"], prompts["A2"],
        "Each agent should receive personalized context")
    assert.Contains(t, prompts["A1"], "You concluded") // personalized
}
```

---

## File Change Summary

| File | Type | Stage | Lines | Purpose |
|------|------|-------|-------|---------|
| `pkg/core/observation.go` | New | 1 | ~120 | Observation data structures |
| `pkg/core/observer.go` | New | 1 | ~200 | Observation recorder logic |
| `pkg/core/observer_test.go` | New | 1 | ~250 | Observer unit tests |
| `pkg/core/convergence.go` | New | 1 | ~100 | Convergence metrics |
| `pkg/core/models.go` | Modify | 1 | +35 | Add Timeline fields |
| `pkg/core/orchestrator.go` | Modify | 1 | +8 | Inject observer |
| `pkg/core/divergence.go` | New | 2 | ~180 | Divergence analysis |
| `pkg/core/divergence_test.go` | New | 2 | ~200 | Divergence tests |
| `pkg/core/models.go` | Modify | 2 | +12 | Add ContinuationConfig |
| `pkg/core/orchestrator.go` | Modify | 2 | +30 | Add continuation loop |
| `pkg/consensus/structured.go` | Modify | 2 | +15 | Populate DivergenceAnalysis |
| `pkg/discussion/enriched_context.go` | New | 3 | ~150 | Enriched context builder |
| `pkg/discussion/enriched_context_test.go` | New | 3 | ~180 | Context builder tests |
| `pkg/discussion/context.go` | Modify | 3 | +25 | Add BuildEnrichedContextPerAgent |
| `pkg/discussion/manager.go` | Modify | 3 | +12 | Use enriched context |
| `pkg/core/pool.go` | Modify | 3 | +45 | Add ExecuteParallelWithContextMap |
| `pkg/core/orchestrator.go` | Modify | 3 | +5 | Pass timeline via context |

**Total**: 6 new files, 6 modified files, ~1,649 lines (new + changed)

**Scope Verification**: 12 unique files ✓ Within limit (≤15)

---

## Pseudocode (L2 Layer)

### Enhancement 1: ObservationRecorder

**Status**: Approved ✓

```pseudocode
function RecordRound(roundNum, responses, consensusResult):
  // Build observations for this round
  observations = []

  for each response in responses:
    // Extract structured data
    if response.StructuredData is null:
      continue

    obs = AgentObservation{
      Round: roundNum,
      AgentName: response.AgentName,
      Timestamp: response.Timestamp,
      ExecutionTime: response.ExecutionTime,
      Conclusion: response.StructuredData.Conclusion,
      Confidence: response.StructuredData.Confidence,
      Reasoning: response.StructuredData.Reasoning,
      Concerns: response.StructuredData.Concerns,
      Alternatives: response.StructuredData.Alternatives,
    }

    // Detect position change (if not round 0)
    if roundNum > 0:
      prevObs = findPreviousObservation(response.AgentName, roundNum - 1)
      if prevObs is not null:
        obs.PositionChange = PositionChange{
          PreviousConclusion: prevObs.Conclusion,
          CurrentConclusion: obs.Conclusion,
          Changed: (normalize(prevObs.Conclusion) != normalize(obs.Conclusion)),
          ConfidenceDelta: obs.Confidence - prevObs.Confidence,
        }

    observations.append(obs)

  // Store observations
  this.observations.extend(observations)

  // Record consensus evolution (if provided)
  if consensusResult is not null:
    evolution = ConsensusEvolution{
      Round: roundNum,
      Status: consensusResult.Status,
      Confidence: consensusResult.Confidence,
      AgreementRatio: consensusResult.DivergenceAnalysis.AgreementRatio,
      OutlierCount: len(consensusResult.OutlierAgents),
      MajorityPosition: consensusResult.MajorityPosition,
      ConvergenceTrend: detectTrend(this.consensusHistory, evolution),
    }
    this.consensusHistory.append(evolution)
```

**Derived Test Cases**:
1. should record observations for all responses
2. should detect position change when conclusion differs
3. should calculate confidence delta correctly
4. should handle missing structured data gracefully
5. should record consensus evolution when provided
6. should detect convergence trend (improving/stalling/diverging)

---

### Enhancement 2: DivergenceContinuator

**Status**: Approved ✓

```pseudocode
function ShouldContinue(consensusResult, currentRound) -> bool:
  // Check if enabled
  if not config.EnableDivergenceHandling:
    return false

  // Check max rounds
  if currentRound >= config.MaxExtraRounds:
    return false

  // Check if already reached consensus
  if consensusResult.Status == ConsensusReached:
    return false

  // Check convergence trend
  if len(this.history) > 0:
    prevResult = this.history[len(this.history) - 1]
    currentAgreement = consensusResult.DivergenceAnalysis.AgreementRatio
    prevAgreement = prevResult.DivergenceAnalysis.AgreementRatio

    delta = currentAgreement - prevAgreement

    // Stop if stalling (improvement below threshold)
    if delta < config.MinConvergenceDelta:
      return false

    // Stop if diverging (getting worse)
    if delta < 0:
      return false

  // Continue if partial consensus or divergent
  return consensusResult.Status in [PartialConsensus, Divergent]
```

**Derived Test Cases**:
1. should return false when disabled
2. should return false when max rounds exceeded
3. should return false when consensus reached
4. should return true when improving above threshold
5. should return false when improvement below threshold (stalling)
6. should return false when agreement ratio decreasing (diverging)

---

### Enhancement 3: EnrichedContextBuilder

**Status**: Approved ✓

```pseudocode
function BuildEnrichedContext(agentName, topic, timeline, consensus) -> string:
  // Gather agent's history
  agentObservations = filterObservations(timeline, agentName)

  if len(agentObservations) == 0:
    return BuildDiscussionContext([], topic) // fallback

  // Get latest observation
  latestObs = agentObservations[len(agentObservations) - 1]

  // Check if agent is outlier
  isOutlier = agentName in consensus.OutlierAgents

  // Build template data
  data = ContextData{
    Topic: topic,
    HasHistory: len(agentObservations) > 1,
    PreviousRound: latestObs.Round,
    PreviousConclusion: latestObs.Conclusion,
    PreviousConfidence: latestObs.Confidence,
    PreviousReasoning: latestObs.Reasoning,
    PreviousConcerns: latestObs.Concerns,
    PreviousAlternatives: latestObs.Alternatives,
    IsOutlier: isOutlier,
    ConsensusStatus: string(consensus.Status),
    AgreementRatio: consensus.DivergenceAnalysis.AgreementRatio * 100,
    MajorityPosition: consensus.MajorityPosition,
    AgreementPoints: consensus.AgreementPoints,
    DivergentPoints: consensus.DivergentPoints,
    MinorityPositions: formatMinorityPositions(consensus.DivergenceAnalysis),
    SuggestedFocus: consensus.DivergenceAnalysis.SuggestedFocus,
  }

  // Execute template
  return executeTemplate(contextTemplate, data)
```

**Derived Test Cases**:
1. should include agent's previous conclusion when history exists
2. should mark agent as outlier when in OutlierAgents list
3. should include consensus status and agreement ratio
4. should include majority position and agreement points
5. should include divergent points when present
6. should include minority positions with agent names
7. should use fallback context when no history available

---

## Next Steps

**Recommended Execution Agent**: @dev (with TDD methodology per CLAUDE.md)

**Input for Execution Agent**:
- **Requirements**: This architecture document (`.agents/outputs/arch.md`)
- **Stage 1 Scope**: Files 1-6 (Observability layer)
- **Test Gate**: All existing 328 tests + new observer tests must pass before Stage 2

**Stage Implementation Order**:
1. **Stage 1** (Observability): ~3-4 hours, foundational for other stages
2. **Stage 2** (Divergence): ~2-3 hours, builds on Stage 1 timeline data
3. **Stage 3** (Rich Context): ~2-3 hours, uses Stages 1+2 data

**Risk Mitigation**:
- Each stage independently testable and deployable
- Backward compatibility verified via regression suite after each stage
- Feature flags (nil checks, config flags) allow gradual rollout

**Human Review Gates**:
- Stage 1: Review `ObservationTimeline` JSON structure before Stage 2
- Stage 2: Review divergence continuation behavior (max rounds, stalling detection)
- Stage 3: Review enriched context template readability and clarity

---

## Acceptance Criteria

### Stage 1: Observability
- ✓ `ObservationTimeline` populated for all evaluations
- ✓ Position changes detected accurately across rounds
- ✓ Convergence metrics calculated (AgreementDelta, RoundsToConverge)
- ✓ All 328 existing tests pass
- ✓ New observer tests pass (observer_test.go)

### Stage 2: Divergence Continuation
- ✓ `ContinuationConfig` controls extra rounds (disabled by default)
- ✓ Continuation stops when stalling or max rounds exceeded
- ✓ `DivergenceAnalysis` populated in ConsensusResult
- ✓ All tests pass (existing + divergence_test.go)

### Stage 3: Enriched Context
- ✓ Agents receive personalized context with their own history
- ✓ Context includes majority position, divergent points, minority concerns
- ✓ Template renders correctly (golden file test)
- ✓ Fallback to uniform context when timeline unavailable
- ✓ All tests pass (existing + enriched_context_test.go)

### Overall Integration
- ✓ CLI `eval` command works with all three enhancements
- ✓ JSON output includes `timeline` and `round_history` fields
- ✓ Performance impact < 10% for 3-agent, 2-round evaluation
- ✓ Documentation updated (README, API examples)

---

## Conclusion

This architecture introduces **observable, convergence-aware, context-enriched** consensus evaluation to MAGI M3.5 through three independently valuable stages. All changes maintain strict backward compatibility via zero-value design and feature flags, ensuring the existing 328-test suite remains green.

The design leverages Go's type safety and interface injection patterns to avoid import cycles while enabling rich observability and adaptive discussion continuation. The enriched context system uses proven template patterns to deliver personalized, actionable feedback to each agent.

**Total Scope**: 12 files, ~1,649 lines, 13 Fibonacci complexity estimate.
**Risk Level**: Low (staged, backward-compatible, comprehensive test coverage).
**Value Delivery**: Stage 1 immediately valuable for debugging and analysis; Stages 2+3 unlock autonomous convergence.

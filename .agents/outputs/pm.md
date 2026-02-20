# MAGI Core Enhancement Requirements (M3.5)

**Document Version**: 1.0  
**Date**: 2026-02-20  
**Status**: Requirements Analysis Complete  
**Project**: MAGI Multi-Agent Consensus Evaluation System  

---

## Executive Summary

This document defines requirements for three interconnected enhancements to MAGI's core evaluation engine. The enhancements address observability gaps, discussion continuation logic, and context richness during agent interactions. Together, they improve the transparency and effectiveness of multi-agent consensus evaluation before proceeding to Web API (M4).

### Strategic Value

- **Observability**: Users can understand agent reasoning and decision processes
- **Resilience**: Divergent states trigger intelligent follow-up instead of termination
- **Effectiveness**: Agents make better decisions with richer contextual information
- **Traceability**: Complete audit trail of multi-round discussions

---

## Enhancement Areas

## Enhancement 1: Agent Communication Observability

### Goal
Enable users to observe, trace, and understand the complete communication process between agents during evaluation, including their reasoning, disagreements, and decision-making rationale.

### User Stories

#### US-1.1: View Agent Response Timeline
**As a** user or auditor  
**I want to** see a chronological timeline of all agent responses during evaluation  
**So that** I can understand the sequence of decisions and how the discussion progressed  

**Acceptance Criteria:**
- Each agent response includes precise timestamp (nanosecond precision)
- Timeline shows response order across all agents
- Timeline preserves round number and agent identification
- Timeline is available in all output formats (JSON, markdown, text)
- Timeline includes execution time for each agent response

#### US-1.2: Observe Agent Reasoning Process
**As a** user or system auditor  
**I want to** access detailed reasoning steps from each agent  
**So that** I can verify the quality of agent analysis and understand their thought process  

**Acceptance Criteria:**
- Structured responses include full reasoning array (already in AgentStructuredResponse)
- Reasoning steps are preserved through all discussion rounds
- Reasoning is human-readable and actionable
- Reasoning differences between rounds are traceable
- Formatting clearly distinguishes reasoning from conclusions

#### US-1.3: Track Voting Rationale During Consensus Detection
**As a** user or researcher  
**I want to** understand WHY the consensus engine made its decision  
**So that** I can validate consensus accuracy and identify edge cases  

**Acceptance Criteria:**
- Consensus detection includes detailed explanation (already exists as Reasoning field)
- Explanation includes which agents agreed/disagreed
- Explanation includes confidence metrics per agent
- Explanation identifies outlier agents with clear rationale
- Explanation available in all output formats

#### US-1.4: View Discussion Evolution Across Rounds
**As a** user or analyst  
**I want to** see how agent positions evolved across discussion rounds  
**So that** I can understand convergence patterns and resistance points  

**Acceptance Criteria:**
- Each discussion round shows all agent responses
- Position changes are clearly marked and explained
- Confidence changes are tracked and visible
- Reasoning evolution is traceable across rounds
- Comparison view shows initial vs. final position per agent

### Non-Functional Requirements for Enhancement 1

**Performance**: Observability data collection must add <5% overhead to evaluation time  
**Storage**: Observation metadata must not increase result payload by >20%  
**Compatibility**: Existing output formats must remain valid; new data is additive  
**Auditability**: All timestamps must use consistent timezone (UTC)  

---

## Enhancement 2: Divergent State Continuation

### Goal
When consensus engine detects divergence (agents disagree significantly), automatically trigger structured follow-up discussion rounds instead of terminating. Implement intelligent continuation logic with clear convergence criteria.

### User Stories

#### US-2.1: Automatic Discussion Continuation on Divergence
**As a** user  
**I want to** enable automatic discussion rounds when divergence is detected  
**So that** agents have opportunity to reach consensus before giving up  

**Acceptance Criteria:**
- If consensus is not reached after initial evaluation, discussion automatically starts
- User can control max discussion rounds via config/flag (--max-rounds)
- Default max rounds is configurable per project
- Discussion stops when consensus IS reached (before max rounds)
- Discussion stops when max rounds limit is hit (even if divergent)
- Status clearly indicates: "divergent_initial" vs. "divergent_final"

#### US-2.2: Focused Discussion Prompts for Disagreement Points
**As a** agent in a discussion  
**I want to** receive prompts highlighting specific points where I disagree with others  
**So that** I can address specific concerns instead of re-analyzing from scratch  

**Acceptance Criteria:**
- Discussion context identifies explicit divergence points from previous round
- Discussion prompt highlights which agents disagreed with which position
- Discussion prompt provides agent positions on each divergent point
- Agents are asked to explain, reconsider, or defend specific positions
- Divergence points are ranked by severity/confidence difference

#### US-2.3: Convergence Scoring and Decision Criteria
**As a** system administrator  
**I want to** define clear criteria for when discussion stops  
**So that** evaluations don't run indefinitely and terminate at appropriate moments  

**Acceptance Criteria:**
- Multiple convergence criteria options:
  - Consensus reached (consensus status = "consensus_reached")
  - Max rounds exhausted
  - Confidence convergence threshold (avg confidence change < threshold)
  - Agreement ratio improvement plateau (no improvement for N rounds)
- System logs convergence reason when discussion terminates
- Convergence criteria are configurable per evaluation
- Default criteria: consensus reached OR max rounds reached

#### US-2.4: Escalation and Manual Intervention Path
**As a** power user  
**I want to** understand why divergence occurred and what information might help resolve it  
**So that** I can manually intervene with additional context if needed  

**Acceptance Criteria:**
- Evaluation result includes:
  - Divergence summary (which agents disagreed, on what topics)
  - Suggested clarification questions (already exists)
  - Recommendations for additional information
- Escalation flag indicates when human judgment is needed
- Users can add clarification context and re-run discussion
- Discussion can be resumed from divergent state with new context

### Non-Functional Requirements for Enhancement 2

**Termination Safety**: Discussion must always terminate (bounded by max rounds and timeout)  
**Resource Control**: Max discussion rounds default is 3, absolute max is 10  
**Backward Compatibility**: Existing evaluations without discussion config must work as before  
**State Management**: Discussion state must be fully recoverable after network interruption  

---

## Enhancement 3: Enriched Context for Agent Discussions

### Goal
Provide agents with structured, comprehensive context during discussion rounds. Include summaries of other agents' positions, analysis of disagreement points, and relevant history from prior rounds.

### User Stories

#### US-3.1: Peer Position Summaries
**As a** agent in a discussion  
**I want to** receive a structured summary of other agents' conclusions and reasoning  
**So that** I can understand different perspectives without needing to parse raw text  

**Acceptance Criteria:**
- Each discussion round includes summary of all other agents' current positions
- Summary format: Agent Name → Conclusion + Top 2-3 reasoning points + Confidence
- Summary is generated automatically from previous round responses
- Summary clearly distinguishes own position from others
- Summary format is consistent and machine-parseable

#### US-3.2: Disagreement Point Analysis
**As a** agent  
**I want to** see explicit analysis of which specific points I disagree on with other agents  
**So that** I can focus my analysis on points of genuine disagreement  

**Acceptance Criteria:**
- Disagreement analysis identifies specific conclusions/points that differ
- Analysis explains the nature of disagreement:
  - Factual disagreement (different facts cited)
  - Interpretation disagreement (different conclusions from same facts)
  - Priority disagreement (different priorities or weighting)
- Disagreement analysis ranks points by severity (confidence difference)
- Agents can see which agents agree with their position
- Analysis prevents strawman arguments by clarifying actual positions

#### US-3.3: Discussion History and Round Context
**As a** agent  
**I want to** see what was said in previous discussion rounds and how positions changed  
**So that** I can understand the discussion trajectory and avoid repeating arguments  

**Acceptance Criteria:**
- Each discussion round includes full history of all previous rounds
- History shows for each agent:
  - Their previous conclusion
  - How their confidence changed
  - What new reasoning they introduced
- Agents can compare their reasoning across rounds to see what changed
- History is formatted for clarity without overwhelming detail
- Users can view discussion history in both summary and detail modes

#### US-3.4: Structured Context Format for Agent Prompts
**As a** discussion manager  
**I want to** provide context in a structured, parseable format  
**So that** agents can reliably extract and use the information  

**Acceptance Criteria:**
- Discussion context uses consistent structured format (template-based)
- Context includes labeled sections:
  - "ORIGINAL_TOPIC": The evaluation topic
  - "ROUND_NUMBER": Current discussion round
  - "PEER_POSITIONS": Summary of all agents' current positions
  - "DISAGREEMENT_ANALYSIS": Points of disagreement and severity
  - "YOUR_PREVIOUS_RESPONSE": Agent's previous conclusion and reasoning
  - "DISCUSSION_HISTORY": Summary of position changes across rounds
  - "DISCUSSION_PROMPT": Specific question or focus for this round
- Format uses clear delimiters and is easy to parse
- Format includes metadata (timestamps, confidence scores)
- Format is validated before being sent to agents

### Non-Functional Requirements for Enhancement 3

**Context Size**: Total discussion context must not exceed 4000 tokens for single agent  
**Generation Time**: Context generation must complete in <500ms  
**Clarity**: Context must be understandable by agents with varying model capabilities  
**Determinism**: Same inputs must produce identical context (for testing/debugging)  

---

## Priority and Dependencies

### Dependency Graph

```
US-1.1, US-1.2, US-1.3 → Observability Foundation
         ↓
US-1.4, US-3.1 → Enhanced Output and Analysis
         ↓
US-2.1, US-2.3 → Divergence Continuation Logic
         ↓
US-2.2, US-3.2, US-3.3, US-3.4 → Rich Discussion Context
```

### Implementation Phases

**Phase 1 (Foundation - Deliverable 1):**
- US-1.1: Timeline tracking
- US-1.2: Reasoning preservation
- US-1.3: Consensus rationale (mostly done, needs polish)

**Phase 2 (Continuation Logic - Deliverable 2):**
- US-2.1: Auto-continuation on divergence
- US-2.3: Convergence criteria
- US-1.4: Evolution tracking

**Phase 3 (Rich Context - Deliverable 3):**
- US-3.1: Peer position summaries
- US-3.2: Disagreement analysis
- US-3.3: History context
- US-3.4: Structured format
- US-2.2: Focused prompts

### Priority Order (for implementation)

1. **CRITICAL**: US-2.1, US-2.3 - Discussion continuation is core value
2. **HIGH**: US-1.1, US-1.4 - Observability is foundational
3. **HIGH**: US-3.4, US-3.1 - Structured context enables good discussions
4. **MEDIUM**: US-1.2, US-1.3 - Observability polish
5. **MEDIUM**: US-3.2, US-3.3 - Rich context features
6. **LOW**: US-2.2 - Improvement to existing logic

---

## Data Model Additions

### Core Models (pkg/core/models.go)

#### DiscussionObservation (NEW)
```go
type DiscussionObservation struct {
    RoundNumber      int                    // Which discussion round
    AgentName        string                 // Which agent
    Timestamp        time.Time              // When response was generated
    ExecutionTime    time.Duration          // How long agent took
    Conclusion       string                 // Agent's conclusion (from structured data)
    Confidence       float64                // Agent's confidence
    Reasoning        []string               // Agent's reasoning steps
    
    // Divergence tracking
    DivergencePoints []DivergencePoint      // Points where this agent disagrees
    PositionChange   PositionChange         // How this agent's position changed
}

type DivergencePoint struct {
    Topic            string                 // What is being disagreed about
    AgentPosition    string                 // This agent's position
    OpposingAgents   []string               // Which agents disagree
    OpposingPosition string                 // What the opposing position is
    SeverityScore    float64                // 0.0-1.0: how important the disagreement is
    ConfidenceDiff   float64                // Difference in confidence between sides
}

type PositionChange struct {
    FromConclusion   string                 // Previous round conclusion
    ToConclusion     string                 // Current round conclusion
    Changed          bool                   // Whether conclusion actually changed
    ConfidenceShift  float64                // Change in confidence (signed)
    ReasoningAdded   []string               // New reasoning points this round
}
```

#### Enhanced DiscussionRound (pkg/discussion/manager.go)
```go
type DiscussionRound struct {
    RoundNumber      int
    Responses        []core.AgentResponse
    Consensus        *core.ConsensusResult
    
    // NEW: Observability fields
    Observations     []DiscussionObservation  // Per-agent metadata
    DivergenceMap    map[string][]string      // agent → list of disagreements
    RoundDuration    time.Duration            // How long this round took
    ConvergenceScore float64                  // 0.0-1.0: how much closer to consensus
}
```

### Discussion Context (pkg/discussion/context.go)

#### DiscussionContextData (NEW)
```go
type DiscussionContextData struct {
    Topic             string
    RoundNumber       int
    PeerPositions     []AgentPositionSummary  // Summary of what each agent concluded
    DisagreementPoints []DisagreementAnalysis   // Analysis of disagreement
    PreviousResponse  AgentPreviousResponse     // What this agent said before
    HistorySummary    DiscussionHistorySummary  // How discussion evolved
}

type AgentPositionSummary struct {
    AgentName        string
    Conclusion       string
    TopReasons       []string    // Top 2-3 reasoning points
    Confidence       float64
    AlignedAgents    []string    // Other agents who agreed
}

type DisagreementAnalysis struct {
    DisagreementType string      // "factual", "interpretation", "priority"
    DisagreedOn      string      // What specifically is disagreed about
    ProSide          SideView    // Agents and reasoning on one side
    ContraSide       SideView    // Agents and reasoning on other side
    SeverityScore    float64     // How critical this disagreement is
}

type SideView struct {
    AgentNames       []string
    SharedReasoning  []string
    ConfidenceAvg    float64
}

type AgentPreviousResponse struct {
    Conclusion       string
    Reasoning        []string
    Confidence       float64
}

type DiscussionHistorySummary struct {
    TotalRounds      int
    ConclusionChanges map[string][]string  // agent → [round1 conclusion, round2 conclusion, ...]
    ConfidenceTrend  map[string][]float64  // agent → [confidence per round]
    ConvergenceTrend []float64             // Convergence score per round
}
```

#### BuildDiscussionContext Enhancement
**Location**: `pkg/discussion/context.go` → `BuildRichDiscussionContext()`

Current function builds simple text. New function should:
1. Analyze previous responses for disagreement points
2. Build peer position summaries
3. Generate discussion history summary
4. Calculate convergence score
5. Output structured template with clear sections

---

## Implementation Specifications

### 1. Observability Implementation

#### Timeline Tracking (US-1.1)
- **Where**: Preserve in DiscussionRound.Observations
- **When**: Populate when agent executes (already have timestamps in AgentResponse)
- **Export**: Include in all output formatters (JSON, markdown, text)
- **Format**: ISO 8601 timestamps, timezone UTC

#### Reasoning Preservation (US-1.2)
- **Where**: Already captured in AgentResponse.StructuredData.Reasoning
- **Action**: Ensure it flows through discussion rounds (it should)
- **Export**: Format clearly in markdown/text output
- **Validation**: Require non-empty reasoning in structured schema

#### Consensus Rationale (US-1.3)
- **Where**: Already exists as ConsensusResult.Reasoning
- **Enhance**: Add structured format (not just prose)
- **Include**: Agent-by-agent breakdown of who agreed/disagreed
- **Export**: Include in text and markdown formatters

#### Evolution Tracking (US-1.4)
- **Where**: Track in DiscussionObservation.PositionChange
- **Calculation**: Compare StructuredData.Conclusion across rounds
- **Confidence Shift**: Calculate from confidence values per round
- **Output**: Matrix view showing all agents, all rounds

### 2. Divergence Continuation Implementation

#### Auto-Continuation (US-2.1)
- **Location**: `pkg/core/orchestrator.go` → Evaluate() Phase 8
- **Logic**: 
  - If consensus not reached AND MaxDiscussionRounds > 0 → run discussion
  - If MaxDiscussionRounds = 0 → skip discussion, return divergent
  - If discussion completes with consensus → return consensus status
  - If discussion exhausts max rounds → return divergent_final status
- **Status**: Add new status "divergent_final" to EvaluationStatusType

#### Convergence Criteria (US-2.3)
- **Where**: New interface `ConvergenceEvaluator` in `pkg/consensus/`
- **Implement**: Multiple criteria
  - Primary: `ConsensusReached` status
  - Secondary: `MaxRoundsExhausted`
  - Optional: `ConfidenceConvergence` (avg confidence gain < X%)
  - Optional: `PlateauDetected` (convergence score same for N rounds)
- **Default**: Consensus OR MaxRounds
- **Config**: User can override via flags or config file

#### Discussion Logic Enhancement
- **Location**: `pkg/discussion/manager.go` → FacilitateDiscussion()
- **Change**: Restructure loop to use ConvergenceEvaluator
- **Log**: Log convergence reason when terminating

### 3. Rich Context Implementation

#### Structured Context Builder (US-3.4)
- **New File**: `pkg/discussion/context_builder.go`
- **Function**: `func BuildRichContext(roundNum int, agents []AgentConfig, responses []AgentResponse, previousResponses []AgentResponse, history []DiscussionRound) (DiscussionContextData, error)`
- **Responsibilities**:
  1. Build PeerPositions from latest responses
  2. Analyze disagreement points using consensus result
  3. Build history summary from all previous rounds
  4. Return DiscussionContextData

#### Context Format Template (US-3.4)
```
=== MAGI DISCUSSION ROUND [N] ===

ORIGINAL_TOPIC:
[Topic text]

PEER_POSITIONS:
- Agent Alpha: "[Conclusion]" (Confidence: 0.95)
  Reasoning: [point 1], [point 2]
- Agent Beta: "[Conclusion]" (Confidence: 0.82)
  Reasoning: [point 1], [point 2]
- Agent Gamma: "[Conclusion]" (Confidence: 0.71)
  Reasoning: [point 1], [point 2]

DISAGREEMENT_ANALYSIS:
Point 1 (Severity: HIGH):
  - Alpha, Beta agree on: "[position]"
  - Gamma disagrees: "[position]"
  - Root cause: Interpretation difference

[... more points ...]

YOUR_PREVIOUS_RESPONSE:
Conclusion: "[Previous conclusion]"
Confidence: [0.XX]
Reasoning: [...]

DISCUSSION_HISTORY:
Round 1: You concluded "[conclusion 1]" (Confidence: 0.X)
Round 2: You concluded "[conclusion 2]" (Confidence: 0.X)  [CHANGED]
Overall convergence: [0.XX] (improved [%] vs previous round)

DISCUSSION_PROMPT:
Regarding the disagreement on [Point 1], can you explain your position
in light of [Agent Beta]'s concern about [specific concern]?
Consider whether additional information about [topic] would help clarify.

===================
```

#### Peer Position Summary (US-3.1)
- **Extracted from**: Latest AgentResponse objects + StructuredData
- **Format**: See template above
- **Validation**: Must include all agents, cannot exceed 50 tokens per agent

#### Disagreement Analysis (US-3.2)
- **Input**: Previous round ConsensusResult + current responses
- **Logic**:
  1. Identify unique conclusions
  2. For each pair of different conclusions:
     - Identify which agents hold which position
     - Look at reasoning to determine disagreement type
     - Calculate severity: |confidence_a - confidence_b| × (agent_count_difference)
  3. Rank by severity
- **Output**: Top 3-5 disagreement points

#### History Summary (US-3.3)
- **Track**: Conclusion and confidence per agent per round
- **Trend Analysis**: Calculate convergence score per round
  - Score = (max_conclusion_agreement / total_agents) × confidence_avg
  - Lower score = more divergent, higher = more consensus
- **Display**: Changes clearly marked, trends visualized

### 4. Prompt Generation (US-2.2)

#### Focused Discussion Prompt
- **Location**: `pkg/discussion/context_builder.go` → `GenerateDiscussionPrompt()`
- **Input**: 
  - Agent name (whose perspective we're asking for)
  - Previous response from this agent
  - Disagreement analysis
  - Peer positions
- **Logic**:
  1. Identify top disagreement point affecting this agent
  2. Find agents with opposing views
  3. Ask agent to explain their position vs. opposition
  4. Request specific consideration of opposition's reasoning
- **Tone**: Neutral, analytical, not leading

---

## Output Format Changes

### JSON Output
All discussion observability data included as new optional fields:
```json
{
  "id": "...",
  "status": "divergent_final",
  "discussion_rounds": 3,
  "discussion_observations": {
    "round_1": [ { agent observation objects } ],
    "round_2": [ { agent observation objects } ],
    "round_3": [ { agent observation objects } ]
  },
  "convergence_analysis": {
    "convergence_scores": [0.45, 0.62, 0.71],
    "final_convergence_reason": "max_rounds_exhausted",
    "divergence_summary": { ... }
  }
}
```

### Markdown Output
Enhanced with discussion sections:
```markdown
# Evaluation Results

## Summary
- Status: Divergent (after 3 rounds)
- Consensus: Not reached
- Convergence: 71% (improved from 45%)

## Discussion Timeline
| Round | Agent | Conclusion | Confidence | Change |
|-------|-------|-----------|-----------|--------|
| 1 | Alpha | ... | 0.95 | - |
| 1 | Beta | ... | 0.82 | - |
| 2 | Alpha | ... | 0.96 | ↑ |
| 2 | Beta | ... | 0.85 | ↑ |
...

## Disagreement Analysis
### Point 1: Technical Feasibility
- **Severity**: HIGH
- **Pro**: Alpha, Beta argue [reasoning]
- **Con**: Gamma argues [reasoning]
- **Confidence Gap**: 0.24

## Discussion History
### Alpha
- Round 1: "Conclusion A" (0.95)
- Round 2: "Conclusion A" (0.96) - strengthened confidence
- Round 3: "Conclusion B" (0.88) - CHANGED reasoning on Point 1

## Suggested Next Steps
Ask for clarification on: [questions]
```

### Text Output
Similar to markdown but ASCII-friendly, no tables

---

## Testing Strategy

### Unit Tests
1. **Timeline accuracy** (US-1.1)
   - Test timestamp preservation through discussion rounds
   - Test ordering is preserved
   
2. **Reasoning preservation** (US-1.2)
   - Test reasoning flows through discussion (already covered)
   - Test empty reasoning is handled
   
3. **Consensus rationale** (US-1.3)
   - Test rationale includes all necessary info
   - Test edge case: 2 agents with 1 vs 1 agreement
   
4. **Position tracking** (US-1.4)
   - Test position change detection
   - Test confidence shift calculation
   - Test unchanged positions don't show as changed
   
5. **Auto-continuation** (US-2.1)
   - Test divergent state triggers discussion
   - Test max rounds limit is respected
   - Test consensus stops discussion early
   
6. **Convergence criteria** (US-2.3)
   - Test each criterion independently
   - Test combined criteria
   - Test default criteria behavior
   
7. **Rich context** (US-3.1-3.4)
   - Test peer position summary generation
   - Test disagreement analysis accuracy
   - Test history summary completeness
   - Test context doesn't exceed size limit
   - Test template formatting

### Integration Tests
1. Full discussion flow with observability
2. Divergent state handling with multiple rounds
3. Context quality assessment (manual agent testing)
4. Output format validation (all 3 formats)

### Compatibility Tests
1. All existing 137+ tests still pass
2. Existing CLI flags still work
3. Output without --detail flag is unchanged
4. Backward compat: missing new fields don't break parsing

---

## Configuration and Flags

### New Configuration Options

**.claude/settings.local.json additions:**
```json
{
  "discussion": {
    "max_rounds": 3,
    "convergence_criteria": ["consensus_reached", "max_rounds_exhausted"],
    "confidence_convergence_threshold": 0.05,
    "plateau_detection_rounds": 2
  },
  "observability": {
    "track_timeline": true,
    "track_position_changes": true,
    "store_discussion_history": true,
    "max_context_tokens": 4000
  }
}
```

### CLI Flags
```bash
magi eval "topic" \
  --max-rounds 3 \                    # How many discussion rounds
  --convergence-criteria consensus \  # Which convergence to use
  --detail \                          # Show full observability
  --timeline \                        # Just show timeline (subset of detail)
  --discussion-context-verbose        # Show full context sent to agents
```

---

## Backward Compatibility and Migration

### Existing Behavior Preserved
- Without `--detail` flag, output is identical to current format
- Missing `max_discussion_rounds` defaults to current behavior
- Evaluation results without discussion observations remain valid
- `StatusDivergent` status remains, new `StatusDivergentFinal` is distinct

### Migration Path
- All new fields are optional
- Old evaluation results don't need to be modified
- CLI parses config for new options but falls back to defaults
- Test suite validates backward compat

---

## Non-Functional Requirements (Summary)

| Aspect | Requirement |
|--------|-----------|
| Performance | <5% overhead, <500ms context generation |
| Storage | <20% payload increase |
| Latency | No additional latency beyond discussion time |
| Scalability | Handles 2-10 agents, 1-10 discussion rounds |
| Reliability | 100% success rate for timeline/observation tracking |
| Auditability | UTC timestamps, immutable round history |
| Usability | Clear output formats, intuitive CLI flags |
| Compatibility | All existing tests pass, backward compat preserved |

---

## Success Criteria

### Enhancement 1 Complete When:
- [ ] All 4 user stories implemented
- [ ] Observability data flows through all discussion rounds
- [ ] All output formats (JSON, markdown, text) include observability data
- [ ] 10+ new tests validate observability accuracy
- [ ] Existing 137+ tests still pass
- [ ] <5% performance overhead confirmed

### Enhancement 2 Complete When:
- [ ] Auto-continuation works on divergent consensus
- [ ] Convergence criteria configurable and functional
- [ ] Max rounds enforced
- [ ] 10+ new tests validate discussion logic
- [ ] Divergent final status working correctly
- [ ] Existing 137+ tests still pass

### Enhancement 3 Complete When:
- [ ] Rich context generated and sent to agents
- [ ] Peer position summaries accurate
- [ ] Disagreement analysis functional
- [ ] Discussion history tracked across rounds
- [ ] Structured template validated
- [ ] 15+ new tests validate context quality
- [ ] Context size <4000 tokens per agent
- [ ] Generation time <500ms
- [ ] Existing 137+ tests still pass

---

## Deliverables

### Phase 1 Deliverable (Observability Foundation)
- `pkg/core/models.go` - DiscussionObservation, DivergencePoint types
- `pkg/discussion/manager.go` - Enhanced DiscussionRound, observation tracking
- `internal/cli/output/` - Updated formatters for observability
- 10+ unit and integration tests
- Documentation in docs/

### Phase 2 Deliverable (Divergence Continuation)
- `pkg/consensus/convergence.go` - ConvergenceEvaluator interface + implementations
- `pkg/core/orchestrator.go` - Enhanced Evaluate() with convergence logic
- `pkg/discussion/manager.go` - Restructured FacilitateDiscussion()
- New "divergent_final" status handling
- 10+ unit and integration tests

### Phase 3 Deliverable (Rich Context)
- `pkg/discussion/context_builder.go` - BuildRichContext(), disagreement analysis
- `pkg/discussion/context.go` - Enhanced BuildDiscussionContext()
- `internal/cli/output/` - Discussion context display formatting
- 15+ unit and integration tests
- Documentation and examples

### Overall Deliverables
- 35+ new tests (total test count: 170+)
- Test coverage maintained at ≥85%
- Updated README.md with new features
- CLI help text updated
- Code review artifacts

---

## Risk Assessment and Mitigation

### Risk 1: Test Coverage Degradation
**Probability**: Medium | **Impact**: High  
**Mitigation**: Require 35+ new tests covering all enhancement areas before merge

### Risk 2: Discussion Runaway (Infinite Loops)
**Probability**: Low | **Impact**: High  
**Mitigation**: Hard limit on max rounds (10), timeout per round, convergence criteria checks

### Risk 3: Performance Regression
**Probability**: Medium | **Impact**: Medium  
**Mitigation**: Benchmark before/after, enforce <5% overhead limit in CI

### Risk 4: Breaking Existing Evaluations
**Probability**: Low | **Impact**: High  
**Mitigation**: Backward compat tests, optional new fields, fallback behaviors

### Risk 5: Context Too Large
**Probability**: Medium | **Impact**: Medium  
**Mitigation**: Enforce 4000 token limit, truncate if necessary, log warnings

---

## Reference: Current State

### Existing Systems
- **Consensus Engine**: `pkg/consensus/structured.go` - consensus detection functional
- **Discussion Manager**: `pkg/discussion/manager.go` - basic discussion rounds working
- **Discussion Context**: `pkg/discussion/context.go` - simple context building
- **Agent Pool**: `pkg/core/pool.go` - parallel agent execution
- **Output Formatters**: `internal/cli/output/` - JSON, markdown, text formatters
- **CLI**: `internal/cli/commands/eval.go` - evaluation command with flags

### Test Coverage
- 137+ existing tests passing
- 85.8% overall coverage
- Consensus detection: well tested
- Discussion: basic tests only
- Observability: not tested
- Output formatting: good coverage

### Configuration
- Config file: `.claude/settings.local.json`
- CLI flags: `--topic`, `--agents`, `--consensus-threshold`, `--max-rounds`, `--timeout`, `--detail`
- Output formats: text, json, markdown

---

## Appendix: User Journey Examples

### Example 1: User Observes Agent Discussion
```
User runs: magi eval "Should we use microservices?" --detail

System:
1. Evaluates topic with 3 agents
2. Agents disagree (consensus not reached)
3. Initiates discussion round 1
4. Each agent re-evaluates with peer positions
5. Consensus still not reached
6. Initiates discussion round 2
7. One agent changes position
8. Consensus reached!

Output includes:
- Timeline: Each response timestamp
- Peer positions: What each agent concluded per round
- Position changes: Which agents changed mind, why
- Reasoning: Full reasoning steps from each agent
- Rationale: Why consensus was finally reached
```

### Example 2: Researcher Analyzes Disagreement
```
User runs: magi eval "Complex research question" --detail

Result: Divergent (max rounds exhausted)

User examines:
1. Disagreement analysis: "3 key points of disagreement"
2. Severity scores: Which disagreements matter most
3. Suggested clarifications: "What additional context on X would help?"
4. Full discussion history: How positions evolved

User then:
- Provides additional context
- Runs evaluation again
- Gets consensus with clarification
```

### Example 3: System Administrator Monitors
```
Admin configures:
- max_rounds: 5
- convergence_criteria: ["consensus_reached", "confidence_convergence"]
- confidence_convergence_threshold: 0.03

System:
- Runs discussion until consensus reached OR max rounds OR confidence plateaus
- Logs: "Stopped at round 3: consensus_reached"
- Returns complete observability trace
```

---

**Document End**  
Contact: @pm for clarifications

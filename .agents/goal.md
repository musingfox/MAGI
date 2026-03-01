# Goal: Phase 1 - Resume Flag Implementation

Implement resume functionality for MAGI CLI evaluation command to allow users to continue previous evaluations that did not reach consensus.

## Core Requirements

1. **State Persistence**: Automatically save evaluation state when evaluation completes without consensus
2. **Resume Flag**: `magi eval --resume` to continue previous evaluation
3. **Additional Context**: `magi eval --resume --context "extra info"` to provide new information
4. **ContinuationConfig Exposure**: Add CLI flags for continuation config options
5. **Error Handling**: Handle corrupted state, missing state, concurrent access

## Technical Constraints

- Backward compatible: existing `magi eval "topic"` must work unchanged
- State format: JSON, stored in configurable location (default: `~/.magi/state/`)
- State must include full evaluation context: topic, agents, timeline, consensus result
- Support graceful degradation when state is corrupted

## PM Analysis Reference

See `.agents/outputs/pm.md` for full user story analysis and acceptance criteria.

## Success Criteria

- `magi eval --resume` continues evaluation with same topic and agents
- `--resume --context "text"` provides additional information to agents
- `--max-extra-rounds N` flag works
- `--enable-continuation` flag works
- State persists across CLI invocations
- Clear error messages when state is invalid or missing
- `--resume` with new `--topic` clears state and starts fresh

package state

import "errors"

var (
	// ErrNoState indicates no state file exists
	ErrNoState = errors.New("no evaluation state found")

	// ErrCorruptedState indicates state file is invalid JSON
	ErrCorruptedState = errors.New("state file is corrupted")

	// ErrVersionMismatch indicates state version is incompatible
	ErrVersionMismatch = errors.New("state version mismatch")

	// ErrInvalidState indicates state validation failed
	ErrInvalidState = errors.New("invalid state")

	// ErrCannotResumeConsensus indicates cannot resume already-completed evaluation
	ErrCannotResumeConsensus = errors.New("cannot resume - evaluation already reached consensus")
)

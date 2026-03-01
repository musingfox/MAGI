package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"magi/pkg/core"
	"magi/pkg/logger"

	"go.uber.org/zap"
)

const (
	// StateVersion is the current state schema version
	StateVersion = "1.0"

	// DefaultStateFile is the default state filename
	DefaultStateFile = "latest.json"

	// StateFilePermissions sets state file to user read/write only
	StateFilePermissions = 0600

	// StateDirPermissions sets state directory permissions
	StateDirPermissions = 0700
)

// EvaluationState represents persisted evaluation state
type EvaluationState struct {
	Version             string                         `json:"version"`
	SavedAt             time.Time                      `json:"saved_at"`
	Topic               string                         `json:"topic"`
	Agents              []core.AgentConfig             `json:"agents"`
	ConsensusStrategy   string                         `json:"consensus_strategy"`
	ConsensusThreshold  float64                        `json:"consensus_threshold"`
	MaxDiscussionRounds int                            `json:"max_discussion_rounds"`
	Timeout             time.Duration                  `json:"timeout"`
	LastResult          *core.EvaluationResult         `json:"last_result"`
	Timeline            *core.ObservationTimeline      `json:"timeline"`
	RoundHistory        []core.DiscussionRoundSnapshot `json:"round_history"`
	AdditionalContext   string                         `json:"additional_context,omitempty"`
}

// StateManager handles state persistence operations
type StateManager interface {
	// SaveState persists evaluation state to disk
	SaveState(state *EvaluationState) error

	// LoadState retrieves the latest evaluation state
	LoadState() (*EvaluationState, error)

	// ClearState deletes persisted state
	ClearState() error

	// HasState checks if valid state exists
	HasState() bool

	// ValidateState checks state integrity
	ValidateState(state *EvaluationState) error
}

// FileStateManager implements StateManager using JSON files
type FileStateManager struct {
	stateDir  string
	stateFile string
}

// NewFileStateManager creates a new file-based state manager
func NewFileStateManager(stateDir string) StateManager {
	if stateDir == "" {
		// Default to ~/.magi/state/
		homeDir, err := os.UserHomeDir()
		if err != nil {
			stateDir = filepath.Join(".", ".magi", "state")
		} else {
			stateDir = filepath.Join(homeDir, ".magi", "state")
		}
	}

	return &FileStateManager{
		stateDir:  stateDir,
		stateFile: filepath.Join(stateDir, DefaultStateFile),
	}
}

// SaveState persists evaluation state to disk
func (m *FileStateManager) SaveState(state *EvaluationState) error {
	// 0. Check for nil first
	if state == nil {
		return ErrInvalidState
	}

	// 1. Validate and set version
	if state.Version == "" {
		state.Version = StateVersion
	}
	state.SavedAt = time.Now()

	// 2. Validate required fields
	if err := m.ValidateState(state); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// 3. Ensure directory exists
	if err := os.MkdirAll(m.stateDir, StateDirPermissions); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	// 4. Marshal to JSON
	jsonBytes, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize state: %w", err)
	}

	// 5. Write atomically (tmp file + rename)
	tmpFile := m.stateFile + ".tmp"
	if err := os.WriteFile(tmpFile, jsonBytes, StateFilePermissions); err != nil {
		return fmt.Errorf("failed to write tmp file: %w", err)
	}

	if err := os.Rename(tmpFile, m.stateFile); err != nil {
		// Clean up tmp file on rename failure
		os.Remove(tmpFile)
		return fmt.Errorf("failed to rename tmp file: %w", err)
	}

	logger.Info("State saved",
		zap.String("file", m.stateFile),
		zap.String("topic", state.Topic))

	return nil
}

// LoadState retrieves the latest evaluation state
func (m *FileStateManager) LoadState() (*EvaluationState, error) {
	// 1. Check file exists
	if _, err := os.Stat(m.stateFile); os.IsNotExist(err) {
		return nil, ErrNoState
	}

	// 2. Read file
	jsonBytes, err := os.ReadFile(m.stateFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	// 3. Unmarshal JSON
	state := &EvaluationState{}
	if err := json.Unmarshal(jsonBytes, state); err != nil {
		return nil, ErrCorruptedState
	}

	// 4. Validate state
	if err := m.ValidateState(state); err != nil {
		return nil, err
	}

	// 5. Check version compatibility
	if state.Version != StateVersion {
		logger.Warn("State version mismatch",
			zap.String("found", state.Version),
			zap.String("expected", StateVersion))
		return nil, ErrVersionMismatch
	}

	logger.Info("State loaded",
		zap.String("topic", state.Topic),
		zap.Time("saved_at", state.SavedAt))

	return state, nil
}

// ClearState deletes persisted state
func (m *FileStateManager) ClearState() error {
	if !m.HasState() {
		return nil
	}

	if err := os.Remove(m.stateFile); err != nil {
		return fmt.Errorf("failed to remove state file: %w", err)
	}

	logger.Info("State cleared", zap.String("file", m.stateFile))
	return nil
}

// HasState checks if valid state exists
func (m *FileStateManager) HasState() bool {
	_, err := os.Stat(m.stateFile)
	return err == nil
}

// ValidateState checks state integrity
func (m *FileStateManager) ValidateState(state *EvaluationState) error {
	if state == nil {
		return ErrInvalidState
	}

	if state.Topic == "" {
		return fmt.Errorf("%w: topic is required", ErrInvalidState)
	}

	if len(state.Agents) == 0 {
		return fmt.Errorf("%w: at least one agent required", ErrInvalidState)
	}

	if state.LastResult == nil {
		return fmt.Errorf("%w: last_result is required", ErrInvalidState)
	}

	return nil
}

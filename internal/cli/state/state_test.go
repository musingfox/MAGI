package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"magi/pkg/core"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFileStateManager(t *testing.T) {
	t.Run("custom directory", func(t *testing.T) {
		tmpDir := t.TempDir()
		manager := NewFileStateManager(tmpDir)

		fsm, ok := manager.(*FileStateManager)
		require.True(t, ok)
		assert.Equal(t, tmpDir, fsm.stateDir)
		assert.Equal(t, filepath.Join(tmpDir, DefaultStateFile), fsm.stateFile)
	})

	t.Run("default directory", func(t *testing.T) {
		manager := NewFileStateManager("")

		fsm, ok := manager.(*FileStateManager)
		require.True(t, ok)
		assert.Contains(t, fsm.stateDir, ".magi")
	})
}

func TestSaveState_Success(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	state := createValidState()

	err := manager.SaveState(state)
	require.NoError(t, err)

	// Verify file exists
	stateFile := filepath.Join(tmpDir, DefaultStateFile)
	_, err = os.Stat(stateFile)
	require.NoError(t, err)

	// Verify file permissions (Unix only)
	if info, err := os.Stat(stateFile); err == nil {
		mode := info.Mode()
		assert.Equal(t, os.FileMode(StateFilePermissions), mode.Perm())
	}

	// Verify content
	data, err := os.ReadFile(stateFile)
	require.NoError(t, err)

	var loaded EvaluationState
	err = json.Unmarshal(data, &loaded)
	require.NoError(t, err)

	assert.Equal(t, StateVersion, loaded.Version)
	assert.Equal(t, "test topic", loaded.Topic)
	assert.NotZero(t, loaded.SavedAt)
}

func TestSaveState_InvalidState(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	tests := []struct {
		name  string
		state *EvaluationState
	}{
		{
			name:  "nil state",
			state: nil,
		},
		{
			name: "empty topic",
			state: &EvaluationState{
				Agents: []core.AgentConfig{
					{Name: "agent1", Provider: "test", Model: "test"},
				},
				LastResult: &core.EvaluationResult{},
			},
		},
		{
			name: "no agents",
			state: &EvaluationState{
				Topic:      "test",
				LastResult: &core.EvaluationResult{},
			},
		},
		{
			name: "no last result",
			state: &EvaluationState{
				Topic: "test",
				Agents: []core.AgentConfig{
					{Name: "agent1", Provider: "test", Model: "test"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := manager.SaveState(tt.state)
			assert.Error(t, err)
		})
	}
}

func TestLoadState_Success(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	// Save state first
	original := createValidState()
	err := manager.SaveState(original)
	require.NoError(t, err)

	// Load it back
	loaded, err := manager.LoadState()
	require.NoError(t, err)
	require.NotNil(t, loaded)

	assert.Equal(t, StateVersion, loaded.Version)
	assert.Equal(t, original.Topic, loaded.Topic)
	assert.Equal(t, len(original.Agents), len(loaded.Agents))
	assert.Equal(t, original.ConsensusStrategy, loaded.ConsensusStrategy)
	assert.Equal(t, original.ConsensusThreshold, loaded.ConsensusThreshold)
}

func TestLoadState_NoFile(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	_, err := manager.LoadState()
	assert.ErrorIs(t, err, ErrNoState)
}

func TestLoadState_CorruptedJSON(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	// Write corrupted JSON
	stateFile := filepath.Join(tmpDir, DefaultStateFile)
	err := os.WriteFile(stateFile, []byte("corrupted json {{{"), StateFilePermissions)
	require.NoError(t, err)

	_, err = manager.LoadState()
	assert.ErrorIs(t, err, ErrCorruptedState)
}

func TestLoadState_VersionMismatch(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	// Create state with wrong version
	state := createValidState()
	state.Version = "0.9"

	// Save manually (bypass validation)
	data, err := json.Marshal(state)
	require.NoError(t, err)

	stateFile := filepath.Join(tmpDir, DefaultStateFile)
	err = os.WriteFile(stateFile, data, StateFilePermissions)
	require.NoError(t, err)

	_, err = manager.LoadState()
	assert.ErrorIs(t, err, ErrVersionMismatch)
}

func TestClearState(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	// Save state first
	state := createValidState()
	err := manager.SaveState(state)
	require.NoError(t, err)

	assert.True(t, manager.HasState())

	// Clear state
	err = manager.ClearState()
	require.NoError(t, err)

	assert.False(t, manager.HasState())
}

func TestClearState_NoFile(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	// Clear non-existent state should not error
	err := manager.ClearState()
	require.NoError(t, err)
}

func TestHasState(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	assert.False(t, manager.HasState())

	state := createValidState()
	err := manager.SaveState(state)
	require.NoError(t, err)

	assert.True(t, manager.HasState())
}

func TestValidateState(t *testing.T) {
	manager := NewFileStateManager(t.TempDir())

	t.Run("valid state", func(t *testing.T) {
		state := createValidState()
		err := manager.ValidateState(state)
		assert.NoError(t, err)
	})

	t.Run("nil state", func(t *testing.T) {
		err := manager.ValidateState(nil)
		assert.ErrorIs(t, err, ErrInvalidState)
	})

	t.Run("empty topic", func(t *testing.T) {
		state := createValidState()
		state.Topic = ""
		err := manager.ValidateState(state)
		assert.ErrorIs(t, err, ErrInvalidState)
	})

	t.Run("no agents", func(t *testing.T) {
		state := createValidState()
		state.Agents = nil
		err := manager.ValidateState(state)
		assert.ErrorIs(t, err, ErrInvalidState)
	})

	t.Run("no last result", func(t *testing.T) {
		state := createValidState()
		state.LastResult = nil
		err := manager.ValidateState(state)
		assert.ErrorIs(t, err, ErrInvalidState)
	})
}

func TestAtomicWrite(t *testing.T) {
	tmpDir := t.TempDir()
	manager := NewFileStateManager(tmpDir)

	state := createValidState()

	// Save state
	err := manager.SaveState(state)
	require.NoError(t, err)

	// Verify tmp file was cleaned up
	tmpFile := filepath.Join(tmpDir, DefaultStateFile+".tmp")
	_, err = os.Stat(tmpFile)
	assert.True(t, os.IsNotExist(err), "tmp file should not exist after save")

	// Verify final file exists
	stateFile := filepath.Join(tmpDir, DefaultStateFile)
	_, err = os.Stat(stateFile)
	require.NoError(t, err)
}

// Helper function to create a valid state for testing
func createValidState() *EvaluationState {
	return &EvaluationState{
		Version:             StateVersion,
		SavedAt:             time.Now(),
		Topic:               "test topic",
		ConsensusStrategy:   "structured",
		ConsensusThreshold:  0.85,
		MaxDiscussionRounds: 3,
		Timeout:             60 * time.Second,
		Agents: []core.AgentConfig{
			{
				Name:         "test-agent",
				Provider:     "openai",
				Model:        "gpt-4",
				SystemPrompt: "test prompt",
				Temperature:  0.7,
			},
		},
		LastResult: &core.EvaluationResult{
			ID:     "test-eval-1",
			Topic:  "test topic",
			Status: core.StatusDivergent,
			ConsensusResult: &core.ConsensusResult{
				Status:     core.Divergent,
				Confidence: 0.5,
			},
		},
		Timeline:     &core.ObservationTimeline{},
		RoundHistory: []core.DiscussionRoundSnapshot{},
	}
}

package repl

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"magi/pkg/config"
	"magi/pkg/providers"
)

func TestNewREPLSession(t *testing.T) {
	cfg := &config.Config{}
	factory := providers.NewFactory()

	session := NewREPLSession(cfg, factory, nil)

	require.NotNil(t, session)
	assert.Equal(t, cfg, session.cfg)
	assert.Equal(t, factory, session.factory)
	assert.NotNil(t, session.output)
	assert.Equal(t, 0, len(session.history))
	assert.False(t, session.shouldExit)
}

func TestREPLSession_HelpCommand(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)

	var buf bytes.Buffer
	session.SetOutput(&buf)

	ctx := context.Background()
	err := session.executeCommand(ctx, "help")

	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Available commands:")
	assert.Contains(t, output, "eval")
	assert.Contains(t, output, "exit")
}

func TestREPLSession_HelpCommandWithArg(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)

	var buf bytes.Buffer
	session.SetOutput(&buf)

	ctx := context.Background()
	err := session.executeCommand(ctx, "help eval")

	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "eval <topic>")
	assert.Contains(t, output, "Example:")
}

func TestREPLSession_ExitCommand(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)

	var buf bytes.Buffer
	session.SetOutput(&buf)

	ctx := context.Background()
	err := session.executeCommand(ctx, "exit")

	require.NoError(t, err)
	assert.True(t, session.shouldExit)
	assert.Contains(t, buf.String(), "Goodbye!")
}

func TestREPLSession_CommandHistory(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	session.SetOutput(&bytes.Buffer{})

	ctx := context.Background()

	commands := []string{"help", "status", "exit"}
	for _, cmd := range commands {
		err := session.executeCommand(ctx, cmd)
		require.NoError(t, err)
	}

	history := session.GetHistory()
	assert.Equal(t, commands, history)
}

func TestREPLSession_EmptyCommand(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	session.SetOutput(&bytes.Buffer{})

	ctx := context.Background()
	err := session.executeCommand(ctx, "")

	// Empty commands should not error (they're skipped)
	require.NoError(t, err)

	// Should not be added to history
	history := session.GetHistory()
	assert.Equal(t, 0, len(history))
}

func TestREPLSession_UnknownCommand(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)

	var buf bytes.Buffer
	session.SetOutput(&buf)

	ctx := context.Background()
	err := session.executeCommand(ctx, "unknown")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown command")
}

func TestREPLSession_MultipleCommands(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)

	var buf bytes.Buffer
	session.SetOutput(&buf)

	ctx := context.Background()

	// Execute multiple commands (only non-eval commands work without orchestrator)
	commands := []string{
		"help",
		"status",  // should not error (shows "no evaluation")
	}

	for _, cmd := range commands {
		err := session.executeCommand(ctx, cmd)
		require.NoError(t, err, "command: %s", cmd)
	}

	history := session.GetHistory()
	assert.Equal(t, len(commands), len(history))
}

func TestREPLSession_ContextCancellation(t *testing.T) {
	session := NewREPLSession(&config.Config{}, providers.NewFactory(), nil)
	session.SetOutput(&bytes.Buffer{})

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Wait for context to cancel
	time.Sleep(5 * time.Millisecond)

	// Execute command with cancelled context (via executeCommand is fine)
	err := session.executeCommand(ctx, "help")
	// executeCommand doesn't check context, command execution might
	require.NoError(t, err)
}

func TestCommand_Name(t *testing.T) {
	testCases := []struct {
		cmd          Command
		expectedName string
	}{
		{&HelpCommand{}, "help"},
		{&ExitCommand{}, "exit"},
		{&EvalCommand{}, "eval"},
		{&ContinueCommand{}, "continue"},
		{&StatusCommand{}, "status"},
		{&TimelineCommand{}, "timeline"},
	}

	for _, tc := range testCases {
		assert.Equal(t, tc.expectedName, tc.cmd.Name())
	}
}

func TestCommand_Help(t *testing.T) {
	commands := []Command{
		&HelpCommand{},
		&ExitCommand{},
		&EvalCommand{},
		&ContinueCommand{},
		&StatusCommand{},
		&TimelineCommand{},
	}

	for _, cmd := range commands {
		help := cmd.Help()
		assert.NotEmpty(t, help, "command %s should have help text", cmd.Name())
	}
}

package repl

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCommand_Help(t *testing.T) {
	cmd, err := parseCommand("help")
	require.NoError(t, err)
	require.NotNil(t, cmd)

	helpCmd, ok := cmd.(*HelpCommand)
	require.True(t, ok, "expected HelpCommand")
	assert.Equal(t, "", helpCmd.command)
}

func TestParseCommand_HelpWithArg(t *testing.T) {
	cmd, err := parseCommand("help eval")
	require.NoError(t, err)

	helpCmd, ok := cmd.(*HelpCommand)
	require.True(t, ok)
	assert.Equal(t, "eval", helpCmd.command)
}

func TestParseCommand_Exit(t *testing.T) {
	testCases := []string{"exit", "quit", "q"}
	for _, tc := range testCases {
		cmd, err := parseCommand(tc)
		require.NoError(t, err, "command: %s", tc)
		_, ok := cmd.(*ExitCommand)
		assert.True(t, ok, "expected ExitCommand for %s", tc)
	}
}

func TestParseCommand_Eval(t *testing.T) {
	cmd, err := parseCommand("eval \"Is AI safe?\"")
	require.NoError(t, err)

	evalCmd, ok := cmd.(*EvalCommand)
	require.True(t, ok)
	assert.Equal(t, "Is AI safe?", evalCmd.topic)
}

func TestParseCommand_EvalNoQuotes(t *testing.T) {
	cmd, err := parseCommand("eval Is AI safe?")
	require.NoError(t, err)

	evalCmd, ok := cmd.(*EvalCommand)
	require.True(t, ok)
	assert.Equal(t, "Is AI safe?", evalCmd.topic)
}

func TestParseCommand_EvalEmptyTopic(t *testing.T) {
	_, err := parseCommand("eval")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidSyntax))
}

func TestParseCommand_Continue(t *testing.T) {
	cmd, err := parseCommand("continue")
	require.NoError(t, err)

	continueCmd, ok := cmd.(*ContinueCommand)
	require.True(t, ok)
	assert.Equal(t, "", continueCmd.additionalContext)
}

func TestParseCommand_ContinueWithContext(t *testing.T) {
	cmd, err := parseCommand("continue \"additional context\"")
	require.NoError(t, err)

	continueCmd, ok := cmd.(*ContinueCommand)
	require.True(t, ok)
	assert.Equal(t, "additional context", continueCmd.additionalContext)
}

func TestParseCommand_Status(t *testing.T) {
	cmd, err := parseCommand("status")
	require.NoError(t, err)

	_, ok := cmd.(*StatusCommand)
	assert.True(t, ok)
}

func TestParseCommand_Timeline(t *testing.T) {
	cmd, err := parseCommand("timeline")
	require.NoError(t, err)

	timelineCmd, ok := cmd.(*TimelineCommand)
	require.True(t, ok)
	assert.Equal(t, 0, timelineCmd.roundNumber)
}

func TestParseCommand_TimelineWithRound(t *testing.T) {
	cmd, err := parseCommand("timeline 2")
	require.NoError(t, err)

	timelineCmd, ok := cmd.(*TimelineCommand)
	require.True(t, ok)
	assert.Equal(t, 2, timelineCmd.roundNumber)
}

func TestParseCommand_TimelineInvalidRound(t *testing.T) {
	_, err := parseCommand("timeline abc")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidSyntax))
}

func TestParseCommand_TimelineNegativeRound(t *testing.T) {
	_, err := parseCommand("timeline -1")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrInvalidSyntax))
}

func TestParseCommand_UnknownCommand(t *testing.T) {
	_, err := parseCommand("unknown")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrUnknownCommand))
}

func TestParseCommand_EmptyLine(t *testing.T) {
	_, err := parseCommand("")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrEmptyCommand))
}

func TestParseCommand_WhitespaceOnly(t *testing.T) {
	_, err := parseCommand("   ")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrEmptyCommand))
}

func TestParseCommand_Aliases(t *testing.T) {
	testCases := []struct {
		input    string
		expected string // expected command type name
	}{
		{"e topic", "EvalCommand"},
		{"c context", "ContinueCommand"},
		{"s", "StatusCommand"},
		{"t", "TimelineCommand"},
		{"h", "HelpCommand"},
		{"q", "ExitCommand"},
	}

	for _, tc := range testCases {
		cmd, err := parseCommand(tc.input)
		require.NoError(t, err, "input: %s", tc.input)

		cmdName := ""
		switch cmd.(type) {
		case *EvalCommand:
			cmdName = "EvalCommand"
		case *ContinueCommand:
			cmdName = "ContinueCommand"
		case *StatusCommand:
			cmdName = "StatusCommand"
		case *TimelineCommand:
			cmdName = "TimelineCommand"
		case *HelpCommand:
			cmdName = "HelpCommand"
		case *ExitCommand:
			cmdName = "ExitCommand"
		}

		assert.Equal(t, tc.expected, cmdName, "input: %s", tc.input)
	}
}

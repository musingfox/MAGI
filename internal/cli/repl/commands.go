package repl

import (
	"context"
	"fmt"
)

// Command represents a parsed REPL command
type Command interface {
	// Execute runs the command with session context
	Execute(ctx context.Context, session *REPLSession) error

	// Name returns the command name (for help text)
	Name() string

	// Help returns usage information
	Help() string
}

// HelpCommand displays help information
type HelpCommand struct {
	command string // Optional: specific command to show help for
}

// Execute displays help text
func (c *HelpCommand) Execute(ctx context.Context, session *REPLSession) error {
	if c.command == "" {
		// Show general help
		fmt.Fprint(session.output, "Available commands:\n")
		fmt.Fprint(session.output, "  eval, e <topic>        - Evaluate a topic\n")
		fmt.Fprint(session.output, "  continue, c [context]  - Continue/resume previous evaluation\n")
		fmt.Fprint(session.output, "  status, s              - Show current evaluation status\n")
		fmt.Fprint(session.output, "  timeline, t [round]    - Show observation timeline\n")
		fmt.Fprint(session.output, "  help, h [command]      - Show help (this message)\n")
		fmt.Fprint(session.output, "  exit, quit, q          - Exit REPL\n")
	} else {
		// Show specific command help
		switch c.command {
		case "eval", "e":
			fmt.Fprint(session.output, "eval <topic> - Evaluate a topic using multi-agent consensus\n")
			fmt.Fprint(session.output, "Example: eval \"Is AI safe?\"\n")
		case "continue", "c":
			fmt.Fprint(session.output, "continue [context] - Continue/resume previous divergent evaluation\n")
			fmt.Fprint(session.output, "Example: continue \"additional context here\"\n")
		case "status", "s":
			fmt.Fprint(session.output, "status - Show current evaluation status\n")
		case "timeline", "t":
			fmt.Fprint(session.output, "timeline [round] - Show observation timeline\n")
			fmt.Fprint(session.output, "Example: timeline 1\n")
		default:
			fmt.Fprint(session.output, "Unknown command: " + c.command + "\n")
		}
	}
	return nil
}

// Name returns the command name
func (c *HelpCommand) Name() string {
	return "help"
}

// Help returns usage information
func (c *HelpCommand) Help() string {
	return "help [command] - Show help information"
}

// ExitCommand exits the REPL
type ExitCommand struct{}

// Execute exits the REPL cleanly
func (c *ExitCommand) Execute(ctx context.Context, session *REPLSession) error {
	fmt.Fprint(session.output, "Goodbye!\n")
	session.shouldExit = true
	return nil
}

// Name returns the command name
func (c *ExitCommand) Name() string {
	return "exit"
}

// Help returns usage information
func (c *ExitCommand) Help() string {
	return "exit - Exit the REPL"
}

// EvalCommand executes a new evaluation (stub for Stage 1)
type EvalCommand struct {
	topic string
}

func (c *EvalCommand) Execute(ctx context.Context, session *REPLSession) error {
	// Stub implementation for Stage 1
	fmt.Fprint(session.output, "eval command (not yet implemented)\n")
	return nil
}

func (c *EvalCommand) Name() string { return "eval" }
func (c *EvalCommand) Help() string { return "eval <topic> - Evaluate a topic" }

// ContinueCommand continues previous evaluation (stub for Stage 1)
type ContinueCommand struct {
	additionalContext string
}

func (c *ContinueCommand) Execute(ctx context.Context, session *REPLSession) error {
	// Stub implementation for Stage 1
	fmt.Fprint(session.output, "continue command (not yet implemented)\n")
	return nil
}

func (c *ContinueCommand) Name() string { return "continue" }
func (c *ContinueCommand) Help() string {
	return "continue [context] - Continue previous evaluation"
}

// StatusCommand displays current evaluation status (stub for Stage 1)
type StatusCommand struct{}

func (c *StatusCommand) Execute(ctx context.Context, session *REPLSession) error {
	// Stub implementation for Stage 1
	fmt.Fprint(session.output, "status command (not yet implemented)\n")
	return nil
}

func (c *StatusCommand) Name() string { return "status" }
func (c *StatusCommand) Help() string { return "status - Show evaluation status" }

// TimelineCommand displays observation timeline (stub for Stage 1)
type TimelineCommand struct {
	roundNumber int
}

func (c *TimelineCommand) Execute(ctx context.Context, session *REPLSession) error {
	// Stub implementation for Stage 1
	fmt.Fprint(session.output, "timeline command (not yet implemented)\n")
	return nil
}

func (c *TimelineCommand) Name() string { return "timeline" }
func (c *TimelineCommand) Help() string {
	return "timeline [round] - Show observation timeline"
}

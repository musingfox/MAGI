package repl

import (
	"fmt"
	"strconv"
	"strings"
)

// Parser errors
var (
	ErrEmptyCommand   = fmt.Errorf("empty command")
	ErrUnknownCommand = fmt.Errorf("unknown command")
	ErrInvalidSyntax  = fmt.Errorf("invalid syntax")
)

// parseCommand parses a command line into a Command
func parseCommand(line string) (Command, error) {
	// Trim whitespace
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, ErrEmptyCommand
	}

	// Split into verb and args
	parts := strings.Fields(line)
	verb := parts[0]
	args := parts[1:]

	// Match verb (with aliases)
	switch verb {
	case "eval", "e":
		if len(args) == 0 {
			return nil, fmt.Errorf("%w: usage: eval <topic>", ErrInvalidSyntax)
		}
		topic := strings.Join(args, " ")
		// Remove quotes if present
		topic = strings.Trim(topic, `"'`)
		return &EvalCommand{topic: topic}, nil

	case "continue", "c":
		context := strings.Join(args, " ")
		context = strings.Trim(context, `"'`)
		return &ContinueCommand{additionalContext: context}, nil

	case "status", "s":
		return &StatusCommand{}, nil

	case "timeline", "t":
		roundNum := 0
		if len(args) > 0 {
			var err error
			roundNum, err = strconv.Atoi(args[0])
			if err != nil {
				return nil, fmt.Errorf("%w: round number must be an integer", ErrInvalidSyntax)
			}
			if roundNum < 0 {
				return nil, fmt.Errorf("%w: round number must be >= 0", ErrInvalidSyntax)
			}
		}
		return &TimelineCommand{roundNumber: roundNum}, nil

	case "help", "h":
		cmdName := ""
		if len(args) > 0 {
			cmdName = args[0]
		}
		return &HelpCommand{command: cmdName}, nil

	case "exit", "quit", "q":
		return &ExitCommand{}, nil

	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownCommand, verb)
	}
}

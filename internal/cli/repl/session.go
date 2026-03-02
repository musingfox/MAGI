package repl

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"os/user"
	"path/filepath"


	"github.com/chzyer/readline"
	"magi/internal/cli/state"
	"magi/pkg/config"
	"magi/pkg/core"
	"magi/pkg/providers"
)

// REPLSession manages the interactive REPL state
type REPLSession struct {
	// Configuration
	cfg     *config.Config
	factory *providers.Factory

	// Orchestrator (for Stage 2)
	orchestrator core.Orchestrator

	// State (in-memory)
	currentEval  *core.EvaluationResult // Last evaluation result (nil if none)
	evaluationID string                 // Current evaluation ID
	history      []string               // Command history

	// State manager
	stateManager state.StateManager

	// Runtime
	output     io.Writer    // Output writer (for testing)
	sigChan    chan os.Signal
	shouldExit bool
	mu         sync.Mutex
}

// NewREPLSession creates a new REPL session
func NewREPLSession(cfg *config.Config, factory *providers.Factory, orchestrator core.Orchestrator) *REPLSession {
	// Determine state directory
	stateDir := cfg.Storage.StatePath
	if stateDir == "" {
		if usr, err := user.Current(); err == nil {
			stateDir = filepath.Join(usr.HomeDir, ".magi", "state")
		} else {
			stateDir = filepath.Join(".", ".magi", "state")
		}
	}

	return &REPLSession{
		cfg:          cfg,
		factory:      factory,
		orchestrator: orchestrator,
		stateManager: state.NewFileStateManager(stateDir),
		output:       os.Stdout,
		history:      make([]string, 0),
		shouldExit:   false,
	}
}

// Run starts the REPL main loop
func (s *REPLSession) Run(ctx context.Context) error {
	// Check if stdin is a terminal
	if !isTerminal(os.Stdin) {
		return fmt.Errorf("stdin is not a terminal (use non-interactive mode)")
	}

	// Setup signal handler
	s.sigChan = make(chan os.Signal, 1)
	signal.Notify(s.sigChan, syscall.SIGINT)
	defer signal.Stop(s.sigChan)

	// Try to initialize readline
	rl, err := readline.New("magi> ")
	if err != nil {
		// Fallback: simple scanner-based REPL (future enhancement)
		return fmt.Errorf("failed to initialize readline: %w", err)
	}
	defer rl.Close()

	// Main loop
	for !s.shouldExit {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-s.sigChan:
			s.output.Write([]byte("\nShutting down gracefully...\n"))
			return nil

		default:
			line, err := rl.Readline()
			if err != nil {
				if err == readline.ErrInterrupt {
					// Ctrl+C during readline
					s.output.Write([]byte("\nShutting down gracefully...\n"))
					return nil
				}
				if err == io.EOF {
					// Ctrl+D
					return nil
				}
				return fmt.Errorf("readline error: %w", err)
			}

			// Parse and execute command
			if err := s.executeCommand(ctx, line); err != nil {
				fmt.Fprintf(s.output, "Error: %v\n", err)
			}
		}
	}

	return nil
}

// executeCommand parses and executes a command
func (s *REPLSession) executeCommand(ctx context.Context, line string) error {
	// Skip empty lines
	if line == "" {
		return nil
	}

	// Track history
	s.mu.Lock()
	s.history = append(s.history, line)
	s.mu.Unlock()

	// Parse command
	cmd, err := parseCommand(line)
	if err != nil {
		return err
	}

	// Execute command
	return cmd.Execute(ctx, s)
}

// isTerminal checks if a file descriptor is a terminal
func isTerminal(f *os.File) bool {
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

// SetOutput sets the output writer (for testing)
func (s *REPLSession) SetOutput(w io.Writer) {
	s.output = w
}

// GetHistory returns command history (for testing)
func (s *REPLSession) GetHistory() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.history...)
}

// bufferWriter wraps bytes.Buffer to implement io.Writer
type bufferWriter struct {
	*bytes.Buffer
}

func (b *bufferWriter) Write(p []byte) (n int, err error) {
	return b.Buffer.Write(p)
}

// saveHistory saves command history to file
func (s *REPLSession) saveHistory() error {
	// Future: implement history persistence
	// For now, history is in-memory only
	return nil
}

package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"magi/internal/cli/repl"
	"magi/pkg/config"
	"magi/pkg/consensus"
	"magi/pkg/core"
	"magi/pkg/providers"
)

// NewInteractiveCmd creates the interactive command
func NewInteractiveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "interactive",
		Short: "Start interactive REPL mode",
		Long: `Start an interactive REPL (Read-Eval-Print-Loop) for MAGI.

In interactive mode, you can run multiple evaluations, check status,
view timelines, and more without restarting the CLI.

Available commands:
  eval <topic>          - Evaluate a topic
  continue [context]    - Continue previous evaluation
  status                - Show current evaluation status
  timeline [round]      - Show observation timeline
  help [command]        - Show help
  exit                  - Exit REPL`,
		RunE: runInteractive,
	}

	return cmd
}

func runInteractive(cmd *cobra.Command, args []string) error {
	// Load configuration from viper
	cfg, err := config.LoadConfigFromViper(viper.GetViper())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Validate configuration
	if err := config.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Register providers
	factory := providers.NewFactory()
	if err := registerProviders(cfg, factory); err != nil {
		return fmt.Errorf("failed to register providers: %w", err)
	}

	// Create consensus engine builder
	consensusBuilder := func(strategy string, threshold float64) core.ConsensusDetector {
		return consensus.NewStructuredConsensusEngine(threshold)
	}

	// Create orchestrator (reuse helper from eval.go)
	orchestrator := core.NewDefaultOrchestrator(factory).
		WithConsensusBuilder(consensusBuilder).
		WithDiscussionFactory(buildDiscussionFacilitator)

	// Create REPL session
	session := repl.NewREPLSession(cfg, factory, orchestrator)

	// Run REPL
	ctx := context.Background()
	return session.Run(ctx)
}

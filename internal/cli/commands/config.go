package commands

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"magi/pkg/config"
)

var (
	configInitOutput string
)

// NewConfigCmd creates the config command
func NewConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage MAGI configuration",
		Long:  `Commands for initializing, validating, and displaying MAGI configuration files.`,
	}

	cmd.AddCommand(newConfigInitCmd())
	cmd.AddCommand(newConfigValidateCmd())
	cmd.AddCommand(newConfigShowCmd())

	return cmd
}

func newConfigInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a new configuration file",
		Long:  `Generate a default configuration file with example settings.`,
		RunE:  runConfigInit,
	}

	cmd.Flags().StringVarP(&configInitOutput, "output", "o", "config.toml", "output file path")

	return cmd
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	// Check if file already exists
	if _, err := os.Stat(configInitOutput); err == nil {
		return fmt.Errorf("config file already exists: %s (use --output to specify different path)", configInitOutput)
	}

	// Generate default config
	cfg := config.DefaultConfig()

	// Write to file
	file, err := os.Create(configInitOutput)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer file.Close()

	encoder := toml.NewEncoder(file)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Configuration file created: %s\n", configInitOutput)
	fmt.Fprintf(cmd.OutOrStdout(), "\nNext steps:\n")
	fmt.Fprintf(cmd.OutOrStdout(), "1. Edit the file to configure your agents and providers\n")
	fmt.Fprintf(cmd.OutOrStdout(), "2. Set API keys via environment variables or in the config file\n")
	fmt.Fprintf(cmd.OutOrStdout(), "3. Run 'magi config validate' to check your configuration\n")

	return nil
}

func newConfigValidateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate configuration file",
		Long:  `Check if the configuration file is valid and properly formatted.`,
		RunE:  runConfigValidate,
	}

	return cmd
}

func runConfigValidate(cmd *cobra.Command, args []string) error {
	// Load config from viper
	cfg, err := config.LoadConfigFromViper(viper.GetViper())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Validate config
	if err := config.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Configuration is valid\n")
	fmt.Fprintf(cmd.OutOrStdout(), "- %d agents configured\n", len(cfg.Agents))
	fmt.Fprintf(cmd.OutOrStdout(), "- Consensus strategy: %s\n", cfg.Consensus.Strategy)
	fmt.Fprintf(cmd.OutOrStdout(), "- Max discussion rounds: %d\n", cfg.Consensus.MaxDiscussionRounds)

	return nil
}

func newConfigShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show",
		Short: "Display current configuration",
		Long:  `Show the currently loaded configuration with all settings.`,
		RunE:  runConfigShow,
	}

	return cmd
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	// Load config from viper
	cfg, err := config.LoadConfigFromViper(viper.GetViper())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Display config as TOML
	encoder := toml.NewEncoder(cmd.OutOrStdout())
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}

	return nil
}

package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"magi/pkg/logger"
)

const (
	version = "1.0.0"
)

var (
	cfgFile  string
	logLevel string
	format   string
)

// NewRootCmd creates and returns the root command
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "magi",
		Short: "MAGI - Multi-Agent General Intelligence",
		Long: `MAGI is a multi-agent evaluation system that leverages diverse AI models
to reach consensus on complex topics through structured discussion.`,
		Version: version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Initialize config
			if err := initConfig(); err != nil {
				return fmt.Errorf("failed to initialize config: %w", err)
			}

			// Initialize logger
			if err := initLogger(); err != nil {
				return fmt.Errorf("failed to initialize logger: %w", err)
			}

			return nil
		},
	}

	// Define global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.magi/config.toml)")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "log level (debug, info, warn, error)")
	rootCmd.PersistentFlags().StringVar(&format, "format", "text", "output format (text, json, markdown)")
	rootCmd.PersistentFlags().Bool("no-color", false, "disable colored output")

	// Bind flags to viper
	viper.BindPFlag("log-level", rootCmd.PersistentFlags().Lookup("log-level"))
	viper.BindPFlag("format", rootCmd.PersistentFlags().Lookup("format"))
	viper.BindPFlag("no-color", rootCmd.PersistentFlags().Lookup("no-color"))

	// Add subcommands
	rootCmd.AddCommand(NewEvalCmd())
	rootCmd.AddCommand(NewConfigCmd())
	rootCmd.AddCommand(NewProvidersCmd())
	rootCmd.AddCommand(NewInteractiveCmd())

	return rootCmd
}

// initConfig reads in config file and ENV variables if set
func initConfig() error {
	if cfgFile != "" {
		// Use config file from the flag
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}

		// Search config in home directory with name ".magi/config.toml"
		configDir := filepath.Join(home, ".magi")
		viper.AddConfigPath(configDir)
		viper.AddConfigPath(".") // Also check current directory
		viper.SetConfigName("config")
		viper.SetConfigType("toml")
	}

	// Read in environment variables that match
	viper.AutomaticEnv()
	viper.SetEnvPrefix("MAGI")

	// If a config file is found, read it in
	if err := viper.ReadInConfig(); err != nil {
		// It's okay if config file doesn't exist for some commands
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	return nil
}

// initLogger initializes the global logger based on configuration
func initLogger() error {
	// Get log level from viper (flag or config)
	levelStr := viper.GetString("log-level")
	if levelStr == "" {
		levelStr = logLevel // Fallback to flag default
	}

	var level zapcore.Level
	switch levelStr {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	default:
		level = zapcore.InfoLevel
	}

	// Create logger config — output to stderr so it doesn't mix with formatted results
	config := zap.NewProductionConfig()
	config.Level = zap.NewAtomicLevelAt(level)
	config.Encoding = "console"
	config.OutputPaths = []string{"stderr"}
	config.ErrorOutputPaths = []string{"stderr"}
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

	// Build logger
	zapLogger, err := config.Build()
	if err != nil {
		return err
	}

	// Set global logger
	logger.SetLogger(zapLogger)

	return nil
}

// Execute runs the root command
func Execute() error {
	rootCmd := NewRootCmd()
	return rootCmd.Execute()
}

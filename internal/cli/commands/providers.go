package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"magi/pkg/config"
	"magi/pkg/providers"
)

// NewProvidersCmd creates the providers command
func NewProvidersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "providers",
		Aliases: []string{"provider"},
		Short:   "Manage AI providers",
		Long:    `Commands for listing and testing AI provider connectivity.`,
	}

	cmd.AddCommand(newProvidersListCmd())
	cmd.AddCommand(newProvidersTestCmd())

	return cmd
}

func newProvidersListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List available providers",
		Long:  `Display all available AI providers and their status.`,
		RunE:  runProvidersList,
	}

	return cmd
}

func runProvidersList(cmd *cobra.Command, args []string) error {
	// Load config to see which providers are configured
	cfg, err := config.LoadConfigFromViper(viper.GetViper())
	if err != nil {
		// Config may not exist, show all available providers anyway
		fmt.Fprintf(cmd.OutOrStdout(), "Available Providers:\n\n")
		fmt.Fprintf(cmd.OutOrStdout(), "1. OpenAI - GPT models\n")
		fmt.Fprintf(cmd.OutOrStdout(), "2. Anthropic - Claude models\n")
		fmt.Fprintf(cmd.OutOrStdout(), "3. Gemini - Google Gemini models\n")
		fmt.Fprintf(cmd.OutOrStdout(), "\nNote: No configuration loaded. Use 'magi config init' to create one.\n")
		return nil
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Available Providers:\n\n")

	// Check OpenAI
	if cfg.Providers.OpenAIAPIKey != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "✓ OpenAI - Configured\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  Models: gpt-4, gpt-4-turbo, gpt-3.5-turbo\n")
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "○ OpenAI - Not configured\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  Set OPENAI_API_KEY or configure in config file\n")
	}

	// Check Anthropic
	if cfg.Providers.AnthropicAPIKey != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "✓ Anthropic - Configured\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  Models: claude-3-opus, claude-3-sonnet, claude-3-haiku\n")
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "○ Anthropic - Not configured\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  Set ANTHROPIC_API_KEY or configure in config file\n")
	}

	// Check Gemini
	if cfg.Providers.GoogleAPIKey != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "✓ Gemini - Configured\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  Models: gemini-2.5-pro, gemini-2.5-flash, gemini-2.0-flash\n")
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "○ Gemini - Not configured\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  Set GOOGLE_API_KEY or configure in config file\n")
	}

	fmt.Fprintf(cmd.OutOrStdout(), "\nUse 'magi providers test <name>' to test connectivity\n")

	return nil
}

func newProvidersTestCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "test <provider>",
		Short: "Test provider connectivity",
		Long:  `Test if a provider is configured correctly and can be reached.`,
		Args:  cobra.ExactArgs(1),
		RunE:  runProvidersTest,
	}

	return cmd
}

func runProvidersTest(cmd *cobra.Command, args []string) error {
	providerName := args[0]

	// Load config
	cfg, err := config.LoadConfigFromViper(viper.GetViper())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Testing provider: %s\n", providerName)

	// Create provider
	var provider providers.Provider
	switch providerName {
	case "openai":
		if cfg.Providers.OpenAIAPIKey == "" {
			return fmt.Errorf("OpenAI API key not configured")
		}
		provider = providers.NewOpenAIProvider(cfg.Providers.OpenAIAPIKey, "")
	case "anthropic":
		if cfg.Providers.AnthropicAPIKey == "" {
			return fmt.Errorf("Anthropic API key not configured")
		}
		provider = providers.NewAnthropicProvider(cfg.Providers.AnthropicAPIKey, "")
	case "gemini":
		if cfg.Providers.GoogleAPIKey == "" {
			return fmt.Errorf("Google API key not configured")
		}
		provider = providers.NewGeminiProvider(cfg.Providers.GoogleAPIKey, "")
	case "ollama":
		ollamaBaseURL := cfg.Providers.OllamaBaseURL
		if ollamaBaseURL == "" {
			ollamaBaseURL = "http://localhost:11434"
		}
		provider = providers.NewOllamaProvider(ollamaBaseURL)
	default:
		return fmt.Errorf("unknown provider: %s (supported: openai, anthropic, gemini, ollama)", providerName)
	}

	// Validate config
	providerCfg := make(map[string]interface{})
	if err := provider.ValidateConfig(providerCfg); err != nil {
		return fmt.Errorf("provider validation failed: %w", err)
	}

	// Try a simple completion
	fmt.Fprintf(cmd.OutOrStdout(), "Sending test request...\n")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req := providers.CompletionRequest{
		Prompt:      "Say 'test successful' if you can read this.",
		Model:       getDefaultModel(providerName),
		MaxTokens:   10,
		Temperature: 0.0,
	}

	resp, err := provider.Complete(ctx, req)
	if err != nil {
		return fmt.Errorf("provider test failed: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "✓ Provider test successful\n")
	fmt.Fprintf(cmd.OutOrStdout(), "  Model: %s\n", resp.Model)
	fmt.Fprintf(cmd.OutOrStdout(), "  Tokens used: %d\n", resp.TokensUsed)
	fmt.Fprintf(cmd.OutOrStdout(), "  Response time: %s\n", resp.ResponseTime)

	return nil
}

func getDefaultModel(provider string) string {
	switch provider {
	case "openai":
		return "gpt-3.5-turbo"
	case "anthropic":
		return "claude-3-haiku-20240307"
	case "gemini":
		return "gemini-2.0-flash"
	case "ollama":
		return "llama3.2"
	default:
		return ""
	}
}

// Package cmd implements the cobra CLI command tree for pgwatch-copilot.
package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/pgwatch-copilot/internal/ai"
	"github.com/pgwatch-copilot/internal/db"
	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

var (
	Version = "0.2.0-dev"

	// Persistent flags (available to all sub-commands)
	flagHost     string
	flagPort     int
	flagUser     string
	flagPassword string
	flagDBName   string
	flagSSLMode  string

	flagAIProvider string
	flagAIModel    string
	flagAIAPIKey   string
	flagOllamaURL  string

	// Shared runtime state set in PersistentPreRun
	appCtx   context.Context
	appConn  *db.Conn
	appAI    *ai.Client
)

// rootCmd is the base command.
var rootCmd = &cobra.Command{
	Use:   "pgwatch-copilot",
	Short: "AI Copilot for PostgreSQL Monitoring",
	Long: `pgwatch-copilot is an AI-powered CLI tool for analyzing PostgreSQL
performance metrics collected by pgwatch.

It connects to the pgwatch metrics sink database and lets you explore,
analyze, and ask natural-language questions about your database health.

Run without a subcommand to enter the interactive REPL.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	// Default action: launch interactive REPL
	RunE: func(cmd *cobra.Command, args []string) error {
		return runInteractive(cmd, args)
	},
}

func init() {
	// ── Connection flags ────────────────────────────────────────────────
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&flagHost, "host", envOrDefault("PW_SINK_HOST", "localhost"), "PostgreSQL host")
	pf.IntVar(&flagPort, "port", envOrDefaultInt("PW_SINK_PORT", 5432), "PostgreSQL port")
	pf.StringVar(&flagUser, "user", envOrDefault("PW_SINK_USER", "pgwatch"), "PostgreSQL user")
	pf.StringVar(&flagPassword, "password", envOrDefault("PW_SINK_PASSWORD", "pgwatchadmin"), "PostgreSQL password")
	pf.StringVar(&flagDBName, "dbname", envOrDefault("PW_SINK_DBNAME", "pgwatch_metrics"), "metrics database name")
	pf.StringVar(&flagSSLMode, "sslmode", envOrDefault("PW_SINK_SSLMODE", "prefer"), "SSL mode")

	// ── AI flags ────────────────────────────────────────────────────────
	pf.StringVar(&flagAIProvider, "ai-provider", envOrDefault("COPILOT_AI_PROVIDER", "openai"), "AI provider: openai | ollama")
	pf.StringVar(&flagAIModel, "ai-model", envOrDefault("COPILOT_AI_MODEL", ""), "AI model override")
	pf.StringVar(&flagAIAPIKey, "ai-api-key", envOrDefault("OPENAI_API_KEY", ""), "OpenAI API key")
	pf.StringVar(&flagOllamaURL, "ollama-url", envOrDefault("OLLAMA_URL", "http://localhost:11434"), "Ollama base URL")

	// ── Register sub-commands ───────────────────────────────────────────
	rootCmd.AddCommand(
		newInteractiveCmd(),
		newMetricsCmd(),
		newStatusCmd(),
		newAnalyzeCmd(),
		newSQLCmd(),
		newAskCmd(),
		newGenerateCmd(),
		newLoadCmd(),
		newVersionCmd(),
	)
}

// Execute is the main entry-point called from main.go.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		ui.PrintError(err.Error())
		os.Exit(1)
	}
}

// ── Bootstrap helpers ───────────────────────────────────────────────────────

// connectDB establishes the DB connection (lazy, called by commands that need it).
func connectDB() (*db.Conn, error) {
	if appConn != nil {
		return appConn, nil
	}

	cfg := &db.Config{
		Host:     flagHost,
		Port:     flagPort,
		User:     flagUser,
		Password: flagPassword,
		DBName:   flagDBName,
		SSLMode:  flagSSLMode,
	}

	ctx := getContext()
	conn, err := db.Connect(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}
	appConn = conn
	return conn, nil
}

// getAIClient returns the configured AI client.
func getAIClient() *ai.Client {
	if appAI != nil {
		return appAI
	}

	var cfg *ai.Config
	switch ai.Provider(flagAIProvider) {
	case ai.ProviderOllama:
		cfg = ai.DefaultOllamaConfig()
		cfg.BaseURL = flagOllamaURL
		if flagAIModel != "" {
			cfg.Model = flagAIModel
		}
	default:
		cfg = ai.DefaultOpenAIConfig()
		if flagAIAPIKey != "" {
			cfg.APIKey = flagAIAPIKey
		}
		if flagAIModel != "" {
			cfg.Model = flagAIModel
		}
	}

	appAI = ai.NewClient(cfg)
	return appAI
}

// getContext returns the application context with signal handling.
func getContext() context.Context {
	if appCtx != nil {
		return appCtx
	}
	ctx, cancel := context.WithCancel(context.Background())
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println()
		cancel()
	}()
	appCtx = ctx
	return ctx
}

// ── Env helpers ─────────────────────────────────────────────────────────────

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envOrDefaultInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			return n
		}
	}
	return fallback
}

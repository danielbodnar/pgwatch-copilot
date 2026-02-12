package cmd

import (
	"fmt"
	"strings"

	"github.com/pgwatch-copilot/internal/ai"
	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

func newGenerateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "generate <description>",
		Aliases: []string{"gen"},
		Short:   "Generate SQL from a natural-language description",
		Long: `Use AI to turn a plain-English description into a SQL query
targeting the pgwatch metrics database.

Examples:
  pgwatch-copilot generate "top 5 databases by transaction count"
  pgwatch-copilot gen "show deadlocks in the last 24 hours"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			desc := strings.Join(args, " ")

			aiClient := getAIClient()
			if !aiClient.IsConfigured() {
				return fmt.Errorf("AI not configured — set OPENAI_API_KEY or use --ai-provider=ollama")
			}

			conn, err := connectDB()
			if err != nil {
				return err
			}
			defer func() { conn.Close(); appConn = nil }()

			ctx := getContext()
			fmt.Println(ui.SectionHeader("🤖", "Generating SQL…"))

			// Gather live schema context
			dc, _ := ai.GatherContext(ctx, conn)
			var dbCtx string
			if dc != nil {
				dbCtx = dc.FormatForPrompt()
			}

			sql, err := aiClient.GenerateSQL(ctx, desc, dbCtx)
			if err != nil {
				return err
			}
			sql = cleanSQL(sql)

			fmt.Println()
			fmt.Println(ui.AIResponseBox(sql, 100))
			fmt.Println()
			ui.PrintInfo("Copy and run with: pgwatch-copilot sql \"<query>\"")
			return nil
		},
	}
	return cmd
}

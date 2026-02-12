package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/pgwatch-copilot/internal/ai"
	"github.com/pgwatch-copilot/internal/metrics"
	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

func newAskCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ask <question>",
		Short: "Ask a natural-language question about your metrics",
		Long: `Use AI to answer questions about your PostgreSQL metrics in plain English.

Examples:
  pgwatch-copilot ask "Why is my database slow?"
  pgwatch-copilot ask "What are the most common lock types in the last hour?"
  pgwatch-copilot ask "Should I add more indexes?"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			question := strings.Join(args, " ")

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
			fmt.Println(ui.SectionHeader("🤖", "Thinking…"))

			// Gather live DB context
			dc, _ := ai.GatherContext(ctx, conn)
			var dbCtx string
			if dc != nil {
				dbCtx = dc.FormatForPrompt()
			}

			// Auto-fetch metrics related to the question
			var extraCtx strings.Builder
			broadTerms := map[string][]string{
				"cpu": {"cpu_load"}, "lock": {"locks"}, "slow": {"db_stats", "table_stats"},
				"performance": {"db_stats", "cpu_load"}, "session": {"stat_activity"},
				"deadlock": {"db_stats", "locks"}, "vacuum": {"table_stats"},
			}
			qLower := strings.ToLower(question)
			for term, metricList := range broadTerms {
				if strings.Contains(qLower, term) {
					for _, m := range metricList {
						rows, err := metrics.QueryMetricData(ctx, conn, m, "", 1*time.Hour, 20)
						if err == nil && len(rows) > 0 {
							detail := ai.FormatMetricDetail(ctx, conn, m, "", rows)
							extraCtx.WriteString("\n\n")
							extraCtx.WriteString(detail)
						}
					}
				}
			}

			resp, err := aiClient.Chat(ctx, question, dbCtx, extraCtx.String())
			if err != nil {
				return err
			}

			fmt.Println()
			fmt.Println(ui.AIResponseBox(resp, 100))
			return nil
		},
	}
	return cmd
}

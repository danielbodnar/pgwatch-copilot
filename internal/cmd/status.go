package cmd

import (
	"fmt"

	"github.com/pgwatch-copilot/internal/ai"
	"github.com/pgwatch-copilot/internal/analyzer"
	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	var dbName string

	cmd := &cobra.Command{
		Use:     "status [database]",
		Aliases: []string{"health"},
		Short:   "Show health overview of a monitored database",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				dbName = args[0]
			}
			if dbName == "" {
				return fmt.Errorf("database name required — pass it as argument or use --db")
			}

			conn, err := connectDB()
			if err != nil {
				return err
			}
			defer func() { conn.Close(); appConn = nil }()

			ctx := getContext()
			az := analyzer.NewAnalyzer(conn)

			fmt.Println(ui.SectionHeader("🏥", fmt.Sprintf("Health Overview — %s", ui.Primary.Render(dbName))))

			result, err := az.GetHealthOverview(ctx, dbName)
			if err != nil {
				return err
			}

			// Print insights
			if len(result.Insights) > 0 {
				fmt.Println(ui.SectionHeader("📊", "Insights"))
				for _, ins := range result.Insights {
					fmt.Println(ui.SuccessBullet(ins))
				}
			}
			if len(result.Warnings) > 0 {
				fmt.Println(ui.SectionHeader("⚠", "Warnings"))
				for _, w := range result.Warnings {
					fmt.Println(ui.WarningBullet(w))
				}
			}
			if result.Summary != "" {
				fmt.Println()
				fmt.Println(ui.Bullet(result.Summary))
			}

			// AI
			aiClient := getAIClient()
			if aiClient.IsConfigured() {
				fmt.Println(ui.SectionHeader("🤖", "AI Analysis"))
				data := analyzer.FormatResult(result)

				// Gather live context
				dc, _ := ai.GatherContext(ctx, conn)
				var dbCtx string
				if dc != nil {
					dbCtx = dc.FormatForPrompt()
				}

				resp, err := aiClient.AnalyzeMetrics(ctx, data, dbCtx, "Provide a health overview and recommendations.")
				if err != nil {
					ui.PrintWarning(fmt.Sprintf("AI unavailable: %v", err))
				} else {
					fmt.Println(ui.AIResponseBox(resp, 100))
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&dbName, "db", "", "database name")
	return cmd
}

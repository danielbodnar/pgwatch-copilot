package cmd

import (
	"fmt"
	"time"

	"github.com/pgwatch-copilot/internal/ai"
	"github.com/pgwatch-copilot/internal/analyzer"
	"github.com/pgwatch-copilot/internal/metrics"
	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

func newAnalyzeCmd() *cobra.Command {
	var (
		dbName    string
		timeRange string
	)

	cmd := &cobra.Command{
		Use:   "analyze <metric>",
		Short: "Analyze a specific pgwatch metric",
		Long: `Deep-dive analysis of a specific pgwatch metric table.

Examples:
  pgwatch-copilot analyze db_stats
  pgwatch-copilot analyze locks --db production_app --time 2h
  pgwatch-copilot analyze table_stats --time 30m`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			metric := args[0]
			since := 1 * time.Hour
			if timeRange != "" {
				if d, err := parseDuration(timeRange); err == nil {
					since = d
				}
			}

			conn, err := connectDB()
			if err != nil {
				return err
			}
			defer func() { conn.Close(); appConn = nil }()

			ctx := getContext()

			fmt.Println(ui.SectionHeader("📊",
				fmt.Sprintf("Analyzing %s (last %s)", ui.Primary.Render(metric), since)))

			rows, err := metrics.QueryMetricData(ctx, conn, metric, dbName, since, 50)
			if err != nil {
				return err
			}

			result := &analyzer.AnalysisResult{
				MetricName: metric,
				DBName:     dbName,
				TimeRange:  since.String(),
				DataPoints: rows,
				Summary:    fmt.Sprintf("Found %d data points for %q over %s", len(rows), metric, since),
			}

			// Print summary
			fmt.Println()
			fmt.Println(ui.Bullet(result.Summary))

			if len(rows) > 0 {
				// Build table
				limit := len(rows)
				if limit > 10 {
					limit = 10
				}
				headers := []string{"#", "time", "dbname"}
				dataKeys := collectDataKeys(rows[:limit])
				headers = append(headers, dataKeys...)

				var tableRows [][]string
				for i := 0; i < limit; i++ {
					dp := rows[i]
					row := []string{
						fmt.Sprintf("%d", i+1),
						formatTime(dp["time"]),
						fmt.Sprintf("%v", dp["dbname"]),
					}
					data, _ := dp["data"].(map[string]any)
					for _, k := range dataKeys {
						if v, ok := data[k]; ok {
							row = append(row, formatValue(v))
						} else {
							row = append(row, "")
						}
					}
					tableRows = append(tableRows, row)
				}
				fmt.Println(ui.Table(headers, tableRows))
			}

			// AI analysis
			aiClient := getAIClient()
			if aiClient.IsConfigured() && len(rows) > 0 {
				fmt.Println(ui.SectionHeader("🤖", "AI Analysis"))

				// Gather live DB context
				dc, _ := ai.GatherContext(ctx, conn)
				var dbCtx string
				if dc != nil {
					dbCtx = dc.FormatForPrompt()
				}

				metricDetail := ai.FormatMetricDetail(ctx, conn, metric, dbName, rows)
				resp, err := aiClient.AnalyzeMetrics(ctx, metricDetail, dbCtx,
					fmt.Sprintf("Analyze these %s metrics for database %q. Identify anomalies, performance issues, or concerning trends.", metric, dbName))
				if err != nil {
					ui.PrintWarning(fmt.Sprintf("AI unavailable: %v", err))
				} else {
					fmt.Println(ui.AIResponseBox(resp, 100))
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&dbName, "db", "", "filter by database name")
	cmd.Flags().StringVar(&timeRange, "time", "1h", "time range (e.g. 5m, 1h, 24h, 7d)")
	return cmd
}

package cmd

import (
	"fmt"

	"github.com/pgwatch-copilot/internal/analyzer"
	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

func newSQLCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sql <query>",
		Short: "Execute raw SQL against the metrics database",
		Long: `Run an arbitrary SQL query against the pgwatch metrics sink database.

Examples:
  pgwatch-copilot sql "SELECT * FROM public.db_stats ORDER BY time DESC LIMIT 5"
  pgwatch-copilot sql "SELECT DISTINCT dbname FROM public.locks"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]

			conn, err := connectDB()
			if err != nil {
				return err
			}
			defer func() { conn.Close(); appConn = nil }()

			ctx := getContext()
			az := analyzer.NewAnalyzer(conn)

			fmt.Println(ui.SectionHeader("⚡", "Executing Query"))
			fmt.Printf("    %s\n\n", ui.Dim.Render(truncate(query, 100)))

			result, err := az.RunCustomQuery(ctx, query)
			if err != nil {
				return err
			}

			fmt.Println(ui.Bullet(result.Summary))

			if len(result.DataPoints) > 0 {
				limit := len(result.DataPoints)
				if limit > 20 {
					limit = 20
				}
				headers := []string{"#"}
				// Infer headers from first row
				if len(result.DataPoints) > 0 {
					for k := range result.DataPoints[0] {
						headers = append(headers, k)
					}
				}
				var tableRows [][]string
				for i := 0; i < limit; i++ {
					dp := result.DataPoints[i]
					row := []string{fmt.Sprintf("%d", i+1)}
					for _, h := range headers[1:] {
						row = append(row, formatValue(dp[h]))
					}
					tableRows = append(tableRows, row)
				}
				fmt.Println(ui.Table(headers, tableRows))
			}
			return nil
		},
	}
	return cmd
}

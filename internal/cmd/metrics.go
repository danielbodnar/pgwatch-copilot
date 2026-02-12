package cmd

import (
	"fmt"

	"github.com/pgwatch-copilot/internal/metrics"
	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

func newMetricsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "metrics",
		Aliases: []string{"ls"},
		Short:   "List all available pgwatch metric tables",
		RunE: func(cmd *cobra.Command, args []string) error {
			conn, err := connectDB()
			if err != nil {
				return err
			}
			defer func() { conn.Close(); appConn = nil }()

			ctx := getContext()
			list, err := metrics.DiscoverMetrics(ctx, conn)
			if err != nil {
				return err
			}

			if len(list) == 0 {
				ui.PrintWarning("No metric tables found.")
				return nil
			}

			rows := make([][]string, len(list))
			for i, m := range list {
				rows[i] = []string{fmt.Sprintf("%d", i+1), m.Name}
			}

			fmt.Println()
			fmt.Println(ui.Table([]string{"#", "Metric Table"}, rows))
			ui.PrintInfo(fmt.Sprintf("Found %d metric tables", len(list)))
			return nil
		},
	}
	return cmd
}

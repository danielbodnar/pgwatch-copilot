package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

func newLoadCmd() *cobra.Command {
	var (
		tableName  string
		dbNameCol  string
		timeCol    string
		dbNameVal  string
		batchSize  int
		dropFirst  bool
	)

	cmd := &cobra.Command{
		Use:   "load <file.csv>",
		Short: "Load CSV/JSON data into pgwatch metric tables",
		Long: `Import data from CSV or JSON files into pgwatch metric tables.

This is designed for loading large datasets (e.g. from Kaggle) to create
a realistic test environment for the copilot.

The loader maps CSV columns into the pgwatch schema:
  time      ← --time-col (or auto-detect: timestamp, time, created_at, date)
  dbname    ← --dbname-col (or fixed value via --dbname)
  data      ← all remaining columns packed into a JSONB object
  tag_data  ← {}

Examples:
  # Load a Kaggle PostgreSQL metrics CSV
  pgwatch-copilot load data.csv --table db_stats --dbname production

  # Specify which column is the timestamp
  pgwatch-copilot load metrics.csv --table cpu_load --time-col "timestamp" --dbname-col "host"

  # Load a JSON file (array of objects)
  pgwatch-copilot load records.json --table locks --dbname analytics_db

  # Drop existing data first, large batch
  pgwatch-copilot load huge.csv --table db_stats --dbname prod --drop --batch 5000`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			filePath := args[0]

			if tableName == "" {
				return fmt.Errorf("--table is required")
			}
			if dbNameCol == "" && dbNameVal == "" {
				return fmt.Errorf("specify either --dbname (fixed value) or --dbname-col (column name)")
			}

			conn, err := connectDB()
			if err != nil {
				return err
			}
			defer func() { conn.Close(); appConn = nil }()

			ctx := getContext()

			// Create table if needed
			createSQL := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS public.%s (
				time      timestamptz NOT NULL DEFAULT now(),
				dbname    text        NOT NULL DEFAULT '',
				data      jsonb       NOT NULL DEFAULT '{}',
				tag_data  jsonb       DEFAULT '{}'
			)`, quoteIdent(tableName))
			_, err = conn.Pool.Exec(ctx, createSQL)
			if err != nil {
				return fmt.Errorf("failed to create table: %w", err)
			}

			if dropFirst {
				ui.PrintWarning(fmt.Sprintf("Dropping existing data in %s…", tableName))
				_, _ = conn.Pool.Exec(ctx, fmt.Sprintf("TRUNCATE public.%s", quoteIdent(tableName)))
			}

			ext := strings.ToLower(filepath.Ext(filePath))

			switch ext {
			case ".csv":
				return loadCSV(filePath, tableName, dbNameCol, dbNameVal, timeCol, batchSize)
			case ".json":
				return loadJSON(filePath, tableName, dbNameVal, batchSize)
			default:
				return fmt.Errorf("unsupported file format %q — use .csv or .json", ext)
			}
		},
	}

	cmd.Flags().StringVar(&tableName, "table", "", "target pgwatch metric table name (required)")
	cmd.Flags().StringVar(&dbNameCol, "dbname-col", "", "CSV column to use as dbname")
	cmd.Flags().StringVar(&dbNameVal, "dbname", "", "fixed dbname value for all rows")
	cmd.Flags().StringVar(&timeCol, "time-col", "", "CSV column to use as timestamp (auto-detect if empty)")
	cmd.Flags().IntVar(&batchSize, "batch", 1000, "rows per INSERT batch")
	cmd.Flags().BoolVar(&dropFirst, "drop", false, "truncate the table before loading")

	_ = cmd.MarkFlagRequired("table")
	return cmd
}

func loadCSV(filePath, tableName, dbNameCol, dbNameVal, timeCol string, batchSize int) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("cannot open file: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.TrimLeadingSpace = true

	// Read header
	headers, err := reader.Read()
	if err != nil {
		return fmt.Errorf("cannot read CSV header: %w", err)
	}

	// Detect time column
	timeIdx := -1
	if timeCol != "" {
		for i, h := range headers {
			if strings.EqualFold(h, timeCol) {
				timeIdx = i
				break
			}
		}
		if timeIdx == -1 {
			return fmt.Errorf("time column %q not found in headers: %v", timeCol, headers)
		}
	} else {
		for i, h := range headers {
			hl := strings.ToLower(h)
			if hl == "time" || hl == "timestamp" || hl == "created_at" || hl == "date" || hl == "datetime" || hl == "ts" {
				timeIdx = i
				break
			}
		}
	}

	// Detect dbname column
	dbIdx := -1
	if dbNameCol != "" {
		for i, h := range headers {
			if strings.EqualFold(h, dbNameCol) {
				dbIdx = i
				break
			}
		}
		if dbIdx == -1 {
			return fmt.Errorf("dbname column %q not found in headers: %v", dbNameCol, headers)
		}
	}

	fmt.Println(ui.SectionHeader("📥", fmt.Sprintf("Loading CSV → %s", ui.Primary.Render(tableName))))
	fmt.Println(ui.KV("File", filePath))
	fmt.Println(ui.KV("Columns", fmt.Sprintf("%d", len(headers))))
	if timeIdx >= 0 {
		fmt.Println(ui.KV("Time column", headers[timeIdx]))
	} else {
		fmt.Println(ui.KV("Time column", "auto (now())"))
	}
	fmt.Println(ui.Divider())

	conn, _ := connectDB()
	ctx := getContext()

	var totalRows int
	var batchValues []string

	flushBatch := func() error {
		if len(batchValues) == 0 {
			return nil
		}
		sql := fmt.Sprintf("INSERT INTO public.%s (time, dbname, data, tag_data) VALUES %s",
			quoteIdent(tableName), strings.Join(batchValues, ","))
		_, err := conn.Pool.Exec(ctx, sql)
		if err != nil {
			return fmt.Errorf("batch insert failed at row ~%d: %w", totalRows, err)
		}
		batchValues = batchValues[:0]
		return nil
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			ui.PrintWarning(fmt.Sprintf("Skipping bad row %d: %v", totalRows+1, err))
			continue
		}

		// Build data JSONB from all columns except time and dbname
		dataMap := make(map[string]any)
		for i, val := range record {
			if i == timeIdx || i == dbIdx {
				continue
			}
			if i < len(headers) {
				// Try to convert to number
				if f, err := strconv.ParseFloat(val, 64); err == nil {
					dataMap[headers[i]] = f
				} else {
					dataMap[headers[i]] = val
				}
			}
		}
		dataJSON, _ := json.Marshal(dataMap)

		// Resolve time
		var timeStr string
		if timeIdx >= 0 && timeIdx < len(record) {
			timeStr = escapeSQL(record[timeIdx])
		} else {
			timeStr = "now()"
		}

		// Resolve dbname
		var dn string
		if dbIdx >= 0 && dbIdx < len(record) {
			dn = record[dbIdx]
		} else {
			dn = dbNameVal
		}

		var timeVal string
		if timeStr == "now()" {
			timeVal = "now()"
		} else {
			timeVal = fmt.Sprintf("'%s'::timestamptz", timeStr)
		}

		batchValues = append(batchValues,
			fmt.Sprintf("(%s, '%s', '%s'::jsonb, '{}'::jsonb)",
				timeVal, escapeSQL(dn), escapeSQL(string(dataJSON))))

		totalRows++

		if len(batchValues) >= batchSize {
			if err := flushBatch(); err != nil {
				return err
			}
			if totalRows%10000 == 0 {
				fmt.Printf("\r    %s %s rows loaded…",
					ui.Spinner(totalRows/batchSize), ui.FormatNumber(float64(totalRows)))
			}
		}
	}

	// Final flush
	if err := flushBatch(); err != nil {
		return err
	}

	fmt.Println()
	fmt.Println()
	ui.PrintSuccess(fmt.Sprintf("Loaded %s rows into %s",
		ui.FormatNumber(float64(totalRows)), ui.Primary.Render(tableName)))
	return nil
}

func loadJSON(filePath, tableName, dbNameVal string, batchSize int) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("cannot read file: %w", err)
	}

	var records []map[string]any
	if err := json.Unmarshal(data, &records); err != nil {
		return fmt.Errorf("invalid JSON array: %w", err)
	}

	fmt.Println(ui.SectionHeader("📥", fmt.Sprintf("Loading JSON → %s", ui.Primary.Render(tableName))))
	fmt.Println(ui.KV("File", filePath))
	fmt.Println(ui.KV("Records", fmt.Sprintf("%d", len(records))))
	fmt.Println(ui.Divider())

	conn, _ := connectDB()
	ctx := getContext()

	var batchValues []string
	totalRows := 0

	flushBatch := func() error {
		if len(batchValues) == 0 {
			return nil
		}
		sql := fmt.Sprintf("INSERT INTO public.%s (time, dbname, data, tag_data) VALUES %s",
			quoteIdent(tableName), strings.Join(batchValues, ","))
		_, err := conn.Pool.Exec(ctx, sql)
		if err != nil {
			return fmt.Errorf("batch insert failed at row ~%d: %w", totalRows, err)
		}
		batchValues = batchValues[:0]
		return nil
	}

	for _, rec := range records {
		// Extract time
		timeStr := "now()"
		for _, key := range []string{"time", "timestamp", "created_at", "date", "ts"} {
			if v, ok := rec[key]; ok {
				timeStr = fmt.Sprintf("%v", v)
				delete(rec, key)
				break
			}
		}

		// Extract dbname
		dn := dbNameVal
		for _, key := range []string{"dbname", "database", "db", "host"} {
			if v, ok := rec[key]; ok {
				dn = fmt.Sprintf("%v", v)
				delete(rec, key)
				break
			}
		}

		dataJSON, _ := json.Marshal(rec)

		var timeVal string
		if timeStr == "now()" {
			timeVal = "now()"
		} else {
			timeVal = fmt.Sprintf("'%s'::timestamptz", escapeSQL(timeStr))
		}

		batchValues = append(batchValues,
			fmt.Sprintf("(%s, '%s', '%s'::jsonb, '{}'::jsonb)",
				timeVal, escapeSQL(dn), escapeSQL(string(dataJSON))))

		totalRows++
		if len(batchValues) >= batchSize {
			if err := flushBatch(); err != nil {
				return err
			}
		}
	}

	if err := flushBatch(); err != nil {
		return err
	}

	fmt.Println()
	ui.PrintSuccess(fmt.Sprintf("Loaded %s rows into %s",
		ui.FormatNumber(float64(totalRows)), ui.Primary.Render(tableName)))
	return nil
}

// escapeSQL escapes single quotes for SQL string literals.
func escapeSQL(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// parseTimeValue tries common time formats.
func parseTimeValue(s string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04:05.000",
		"2006-01-02",
		"01/02/2006 15:04:05",
		"01/02/2006",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse time: %s", s)
}

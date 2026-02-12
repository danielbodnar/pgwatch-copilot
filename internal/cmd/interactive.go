package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pgwatch-copilot/internal/ai"
	"github.com/pgwatch-copilot/internal/analyzer"
	"github.com/pgwatch-copilot/internal/db"
	"github.com/pgwatch-copilot/internal/metrics"
	"github.com/pgwatch-copilot/internal/ui"
	"github.com/spf13/cobra"
)

func newInteractiveCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "interactive",
		Aliases: []string{"i", "repl"},
		Short:   "Start the interactive REPL session",
		Long:    "Launch an interactive Read-Eval-Print-Loop for exploring pgwatch metrics.",
		RunE:    runInteractive,
	}
}

// repl holds the runtime state for the interactive session.
type repl struct {
	conn       *db.Conn
	aiClient   *ai.Client
	az         *analyzer.Analyzer
	dbName     string
	lastCtx    string
	dbContext   string // live DB context for AI prompts
}

func runInteractive(_ *cobra.Command, _ []string) error {
	conn, err := connectDB()
	if err != nil {
		return err
	}
	defer func() {
		conn.Close()
		appConn = nil
	}()

	r := &repl{
		conn:     conn,
		aiClient: getAIClient(),
		az:       analyzer.NewAnalyzer(conn),
	}

	// Gather live database context for the AI
	r.refreshContext(getContext())

	r.printBanner()
	r.printHelp()

	scanner := bufio.NewScanner(os.Stdin)
	ctx := getContext()

	for {
		fmt.Print(ui.PromptText(r.dbName))

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if err := r.dispatch(ctx, input); err != nil {
			if err.Error() == "exit" {
				fmt.Println()
				ui.PrintSuccess("Goodbye! 👋")
				return nil
			}
			ui.PrintError(err.Error())
		}
	}
	return nil
}

// ── Banner & Help ───────────────────────────────────────────────────────────

func (r *repl) printBanner() {
	// Show the animated elephant mascot with lightbulb
	fmt.Println(ui.ElephantWithBanner(Version))
	fmt.Println(ui.Divider())

	// Connection status
	fmt.Println(ui.StatusLine(true, "Database",
		fmt.Sprintf("%s:%d/%s", r.conn.Cfg.Host, r.conn.Cfg.Port, r.conn.Cfg.DBName), ""))

	// AI status
	if r.aiClient.IsConfigured() {
		fmt.Println(ui.StatusLine(true, "AI Provider",
			fmt.Sprintf("%s / %s", r.aiClient.ProviderName(), r.aiClient.ModelName()), ""))
	} else {
		fmt.Println(ui.StatusLine(false, "AI Provider", "",
			"not configured (set OPENAI_API_KEY or --ai-provider=ollama)"))
	}
	fmt.Println(ui.Divider())
	fmt.Println()
}

func (r *repl) printHelp() {
	sections := []struct {
		icon, title string
		cmds        [][2]string
	}{
		{"🔍", "Discovery", [][2]string{
			{"metrics, ls", "List all available metric tables"},
			{"databases, dbs", "List monitored databases"},
			{"use <db>", "Set active database context"},
			{"schema", "Show pgwatch schema reference"},
		}},
		{"📊", "Analysis", [][2]string{
			{"status [db]", "Health overview of a database"},
			{"analyze <metric> [time]", "Deep-dive into a specific metric"},
			{"locks [db]", "Analyze lock contention"},
			{"sessions [db]", "Analyze connection/session activity"},
			{"tables [db]", "Analyze table-level statistics"},
		}},
		{"🤖", "AI-Powered", [][2]string{
			{"ask <question>", "Ask about your metrics in plain English"},
			{"generate <desc>", "Generate SQL from natural language"},
		}},
		{"⚡", "Advanced", [][2]string{
			{"sql <query>", "Execute raw SQL on the metrics database"},
		}},
	}

	for _, s := range sections {
		fmt.Println(ui.SectionHeader(s.icon, s.title))
		for _, c := range s.cmds {
			cmdStyle := ui.Primary.Render(padCmd(c[0], 28))
			desc := ui.Muted.Render(c[1])
			fmt.Printf("    %s %s\n", cmdStyle, desc)
		}
	}

	fmt.Println()
	fmt.Printf("    %s  %s\n",
		ui.Dim.Render("Time formats:"),
		ui.Muted.Render("5m · 30m · 1h · 6h · 24h · 7d"))
	fmt.Printf("    %s  %s\n",
		ui.Dim.Render("Exit:"),
		ui.Muted.Render("exit | quit | q | Ctrl+C"))
	fmt.Println()
}

func padCmd(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

// ── Dispatcher ──────────────────────────────────────────────────────────────

func (r *repl) dispatch(ctx context.Context, input string) error {
	parts := strings.Fields(input)
	cmd := strings.ToLower(parts[0])
	args := parts[1:]

	switch cmd {
	case "exit", "quit", "q":
		return fmt.Errorf("exit")
	case "help", "h", "?":
		r.printHelp()
	case "clear", "cls":
		fmt.Print("\033[H\033[2J")
	case "metrics", "ls":
		return r.cmdMetrics(ctx)
	case "databases", "dbs":
		return r.cmdDatabases(ctx)
	case "use":
		return r.cmdUse(args)
	case "status", "health":
		return r.cmdStatus(ctx, args)
	case "analyze":
		return r.cmdAnalyze(ctx, args)
	case "locks":
		return r.cmdLocks(ctx, args)
	case "sessions":
		return r.cmdSessions(ctx, args)
	case "tables":
		return r.cmdTables(ctx, args)
	case "sql":
		return r.cmdSQL(ctx, strings.Join(args, " "))
	case "generate", "gen":
		return r.cmdGenerate(ctx, strings.Join(args, " "))
	case "ask":
		return r.cmdAsk(ctx, strings.Join(args, " "))
	case "schema":
		return r.cmdSchema(ctx)
	default:
		if looksLikeQuestion(input) {
			return r.cmdAsk(ctx, input)
		}
		ui.PrintWarning(fmt.Sprintf("Unknown command: %s — type 'help' for available commands.", cmd))
	}
	return nil
}

// ── Commands ────────────────────────────────────────────────────────────────

func (r *repl) cmdMetrics(ctx context.Context) error {
	fmt.Println(ui.SectionHeader("📊", "Discovering pgwatch metrics…"))

	list, err := metrics.DiscoverMetrics(ctx, r.conn)
	if err != nil {
		return err
	}
	if len(list) == 0 {
		ui.PrintWarning("No metric tables found. Is pgwatch writing metrics to this database?")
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
}

func (r *repl) cmdDatabases(ctx context.Context) error {
	fmt.Println(ui.SectionHeader("🗄", "Monitored Databases"))

	names, err := metrics.GetAvailableDBNames(ctx, r.conn)
	if err != nil || len(names) == 0 {
		// Fallback
		list, _ := metrics.DiscoverMetrics(ctx, r.conn)
		for _, m := range list {
			info, err := metrics.GetMetricSummary(ctx, r.conn, m.Name)
			if err == nil && len(info.DBNames) > 0 {
				names = info.DBNames
				break
			}
		}
	}
	if len(names) == 0 {
		ui.PrintWarning("No databases found. Ensure pgwatch is collecting metrics.")
		return nil
	}

	rows := make([][]string, len(names))
	for i, n := range names {
		active := ""
		if n == r.dbName {
			active = ui.Success.Render("→ active")
		}
		rows[i] = []string{fmt.Sprintf("%d", i+1), n, active}
	}
	fmt.Println()
	fmt.Println(ui.Table([]string{"#", "Database", "Status"}, rows))
	fmt.Printf("    %s\n\n", ui.Dim.Render("Tip: use <dbname> to set the active context"))
	return nil
}

func (r *repl) cmdUse(args []string) error {
	if len(args) == 0 {
		if r.dbName != "" {
			ui.PrintInfo(fmt.Sprintf("Current database: %s", ui.Primary.Render(r.dbName)))
		} else {
			ui.PrintWarning("No database selected. Usage: use <dbname>")
		}
		return nil
	}
	r.dbName = args[0]
	ui.PrintSuccess(fmt.Sprintf("Active database set to %s", ui.Primary.Render(r.dbName)))
	return nil
}

func (r *repl) cmdStatus(ctx context.Context, args []string) error {
	db := r.resolveDB(args)
	if db == "" {
		return fmt.Errorf("no database specified — use 'use <dbname>' or 'status <dbname>'")
	}

	fmt.Println(ui.SectionHeader("🏥", fmt.Sprintf("Health Overview — %s", ui.Primary.Render(db))))

	result, err := r.az.GetHealthOverview(ctx, db)
	if err != nil {
		return err
	}

	r.printAnalysisResult(result)

	if r.aiClient.IsConfigured() {
		fmt.Println(ui.SectionHeader("🤖", "AI Analysis"))
		data := analyzer.FormatResult(result)
		resp, err := r.aiClient.AnalyzeMetrics(ctx, data, r.dbContext, "Provide a health overview and recommendations.")
		if err != nil {
			ui.PrintWarning(fmt.Sprintf("AI unavailable: %v", err))
		} else {
			fmt.Println(ui.AIResponseBox(resp, 100))
			r.lastCtx = data
		}
	}
	return nil
}

func (r *repl) cmdAnalyze(ctx context.Context, args []string) error {
	if len(args) == 0 {
		ui.PrintWarning("Usage: analyze <metric_name> [time_range]")
		fmt.Printf("    %s\n", ui.Dim.Render("Example: analyze db_stats 1h"))
		return nil
	}

	metric := args[0]
	since := 1 * time.Hour
	if len(args) > 1 {
		if d, err := parseDuration(args[1]); err == nil {
			since = d
		}
	}
	var remaining []string
	if len(args) > 2 {
		remaining = args[2:]
	}
	db := r.resolveDB(remaining)

	fmt.Println(ui.SectionHeader("📊", fmt.Sprintf("Analyzing %s (last %s)", ui.Primary.Render(metric), since)))

	rows, err := metrics.QueryMetricData(ctx, r.conn, metric, db, since, 50)
	if err != nil {
		return err
	}

	result := &analyzer.AnalysisResult{
		MetricName: metric,
		DBName:     db,
		TimeRange:  since.String(),
		DataPoints: rows,
		Summary:    fmt.Sprintf("Found %d data points for %q over %s", len(rows), metric, since),
	}

	r.printAnalysisResult(result)

	if r.aiClient.IsConfigured() && len(rows) > 0 {
		fmt.Println(ui.SectionHeader("🤖", "AI Analysis"))
		metricDetail := ai.FormatMetricDetail(ctx, r.conn, metric, db, rows)
		resp, err := r.aiClient.AnalyzeMetrics(ctx, metricDetail, r.dbContext,
			fmt.Sprintf("Analyze these %s metrics for database %q. Identify any anomalies, performance issues, or concerning trends in the actual numbers.", metric, db))
		if err != nil {
			ui.PrintWarning(fmt.Sprintf("AI unavailable: %v", err))
		} else {
			fmt.Println(ui.AIResponseBox(resp, 100))
			r.lastCtx = metricDetail
		}
	}
	return nil
}

func (r *repl) cmdLocks(ctx context.Context, args []string) error {
	db := r.resolveDB(args)
	since := 30 * time.Minute
	if len(args) > 0 {
		if d, err := parseDuration(args[len(args)-1]); err == nil {
			since = d
		}
	}

	fmt.Println(ui.SectionHeader("🔒", fmt.Sprintf("Lock Analysis (last %s)", since)))
	result, err := r.az.AnalyzeLocksAndBlockers(ctx, db, since)
	if err != nil {
		return err
	}
	r.printAnalysisResult(result)
	return nil
}

func (r *repl) cmdSessions(ctx context.Context, args []string) error {
	db := r.resolveDB(args)
	fmt.Println(ui.SectionHeader("👥", "Session Analysis (last 30m)"))
	result, err := r.az.AnalyzeStatActivity(ctx, db, 30*time.Minute)
	if err != nil {
		return err
	}
	r.printAnalysisResult(result)
	return nil
}

func (r *repl) cmdTables(ctx context.Context, args []string) error {
	db := r.resolveDB(args)
	fmt.Println(ui.SectionHeader("📋", "Table Statistics (last 1h)"))
	result, err := r.az.AnalyzeTableStats(ctx, db, 1*time.Hour)
	if err != nil {
		return err
	}
	r.printAnalysisResult(result)
	return nil
}

func (r *repl) cmdSQL(ctx context.Context, query string) error {
	if query == "" {
		ui.PrintWarning("Usage: sql <query>")
		return nil
	}

	fmt.Println(ui.SectionHeader("⚡", "Executing Query"))

	result, err := r.az.RunCustomQuery(ctx, query)
	if err != nil {
		return err
	}
	r.printAnalysisResult(result)
	return nil
}

func (r *repl) cmdGenerate(ctx context.Context, desc string) error {
	if desc == "" {
		ui.PrintWarning("Usage: generate <natural language description>")
		return nil
	}
	if !r.aiClient.IsConfigured() {
		return fmt.Errorf("AI not configured — set OPENAI_API_KEY or use --ai-provider=ollama")
	}

	fmt.Println(ui.SectionHeader("🤖", "Generating SQL…"))

	sql, err := r.aiClient.GenerateSQL(ctx, desc, r.dbContext)
	if err != nil {
		return err
	}
	sql = cleanSQL(sql)

	fmt.Println()
	fmt.Println(ui.AIResponseBox(sql, 100))
	fmt.Println()

	fmt.Printf("    %s ", ui.Warning.Render("Run this query? [y/N]:"))
	sc := bufio.NewScanner(os.Stdin)
	if sc.Scan() && strings.ToLower(strings.TrimSpace(sc.Text())) == "y" {
		return r.cmdSQL(ctx, sql)
	}
	return nil
}

func (r *repl) cmdAsk(ctx context.Context, question string) error {
	if question == "" {
		ui.PrintWarning("Usage: ask <your question>")
		return nil
	}
	if !r.aiClient.IsConfigured() {
		return fmt.Errorf("AI not configured — set OPENAI_API_KEY or use --ai-provider=ollama")
	}

	fmt.Println(ui.SectionHeader("🤖", "Thinking…"))

	// Build extra context: last analysis + any metrics mentioned in the question
	var extraCtx strings.Builder
	if r.lastCtx != "" {
		extraCtx.WriteString(r.lastCtx)
	}

	// Auto-fetch data for any metric mentioned in the question
	knownMetrics := []string{"db_stats", "locks", "table_stats", "index_stats",
		"stat_activity", "wal", "bgwriter", "backends", "cpu_load", "db_size",
		"replication", "sproc_stats", "table_io_stats"}
	qLower := strings.ToLower(question)
	for _, m := range knownMetrics {
		if strings.Contains(qLower, m) || strings.Contains(qLower, strings.ReplaceAll(m, "_", " ")) {
			rows, err := metrics.QueryMetricData(ctx, r.conn, m, r.dbName, 30*time.Minute, 10)
			if err == nil && len(rows) > 0 {
				detail := ai.FormatMetricDetail(ctx, r.conn, m, r.dbName, rows)
				extraCtx.WriteString("\n\n")
				extraCtx.WriteString(detail)
			}
		}
	}

	// For broad questions (CPU, lock, performance, slow), auto-pull key metrics
	broadTerms := map[string][]string{
		"cpu":         {"cpu_load"},
		"lock":        {"locks"},
		"slow":        {"db_stats", "table_stats"},
		"performance": {"db_stats", "cpu_load", "table_stats"},
		"session":     {"stat_activity"},
		"connection":  {"stat_activity", "backends"},
		"deadlock":    {"db_stats", "locks"},
		"vacuum":      {"table_stats"},
		"bloat":       {"table_stats"},
		"replication": {"replication"},
		"wal":         {"wal"},
		"cache":       {"db_stats"},
		"highest":     {"cpu_load", "db_stats"},
		"most":        {"cpu_load", "db_stats", "locks"},
	}
	for term, metricList := range broadTerms {
		if strings.Contains(qLower, term) {
			for _, m := range metricList {
				if !strings.Contains(extraCtx.String(), "METRIC: "+m) {
					rows, err := metrics.QueryMetricData(ctx, r.conn, m, "", 1*time.Hour, 20)
					if err == nil && len(rows) > 0 {
						detail := ai.FormatMetricDetail(ctx, r.conn, m, "", rows)
						extraCtx.WriteString("\n\n")
						extraCtx.WriteString(detail)
					}
				}
			}
		}
	}

	resp, err := r.aiClient.Chat(ctx, question, r.dbContext, extraCtx.String())
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Println(ui.AIResponseBox(resp, 100))
	r.lastCtx = resp
	return nil
}

func (r *repl) cmdSchema(_ context.Context) error {
	fmt.Println(ui.SectionHeader("📋", "pgwatch Metrics Schema Reference"))

	schema := `
  ┌───────────────────────────────────────────────┐
  │  public.<metric_name>                         │
  ├───────────────┬─────────────────────────────── │
  │  time         │  timestamptz  NOT NULL         │
  │  dbname       │  text         NOT NULL         │
  │  data         │  jsonb        NOT NULL         │
  │  tag_data     │  jsonb                         │
  └───────────────┴─────────────────────────────── ┘`

	fmt.Println(ui.Accent.Render(schema))
	fmt.Println()
	fmt.Println(ui.SectionHeader("🗃", "Admin Tables"))
	fmt.Println(ui.Bullet("admin.storage_schema_type  — schema type (postgres / timescale)"))
	fmt.Println(ui.Bullet("admin.all_distinct_dbname_metrics  — Grafana dropdown helper"))
	fmt.Println(ui.Bullet("admin.metrics_template  — template for new metric tables"))
	fmt.Println(ui.Bullet("admin.config  — configuration settings"))

	fmt.Println()
	fmt.Println(ui.SectionHeader("📦", "Common Metric JSONB Fields"))
	fields := [][]string{
		{"db_stats", "xact_commit, xact_rollback, deadlocks, conflicts, temp_bytes, blks_hit, blks_read"},
		{"stat_activity", "active, idle, idle_in_transaction, waiting, blocked_queries"},
		{"locks", "exclusive, access_exclusive, share, row_exclusive"},
		{"table_stats", "seq_scan, idx_scan, n_live_tup, n_dead_tup, last_vacuum"},
		{"bgwriter", "checkpoints_timed, checkpoints_req, buffers_checkpoint, buffers_backend"},
		{"wal", "wal_bytes, wal_records"},
	}
	fmt.Println()
	fmt.Println(ui.Table([]string{"Metric", "Key Fields (data jsonb)"}, fields))
	return nil
}

// ── Result Formatting ───────────────────────────────────────────────────────

func (r *repl) printAnalysisResult(res *analyzer.AnalysisResult) {
	fmt.Println()

	// Summary
	if res.Summary != "" {
		fmt.Println(ui.Bullet(res.Summary))
	}

	// Insights
	if len(res.Insights) > 0 {
		fmt.Println(ui.SectionHeader("📊", "Insights"))
		for _, ins := range res.Insights {
			fmt.Println(ui.SuccessBullet(ins))
		}
	}

	// Warnings
	if len(res.Warnings) > 0 {
		fmt.Println(ui.SectionHeader("⚠", "Warnings"))
		for _, w := range res.Warnings {
			fmt.Println(ui.WarningBullet(w))
		}
	}

	// Data points as table
	if len(res.DataPoints) > 0 {
		limit := len(res.DataPoints)
		if limit > 10 {
			limit = 10
		}
		fmt.Println(ui.SectionHeader("📋", fmt.Sprintf("Data (%d of %d rows)", limit, len(res.DataPoints))))

		// Detect if results are flat (custom SQL) or nested pgwatch format
		isNested := false
		for _, dp := range res.DataPoints[:limit] {
			if _, ok := dp["data"].(map[string]any); ok {
				isNested = true
				break
			}
		}

		var headers []string
		var tableRows [][]string

		if isNested {
			// Original pgwatch format: time, dbname, data JSONB
			headers = []string{"#", "time", "dbname"}
			dataKeys := collectDataKeys(res.DataPoints[:limit])
			headers = append(headers, dataKeys...)

			for i := 0; i < limit; i++ {
				dp := res.DataPoints[i]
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
		} else {
			// Flat results from generated/custom SQL — show all columns
			colKeys := collectFlatKeys(res.DataPoints[:limit])
			headers = append([]string{"#"}, colKeys...)

			for i := 0; i < limit; i++ {
				dp := res.DataPoints[i]
				row := []string{fmt.Sprintf("%d", i+1)}
				for _, k := range colKeys {
					if v, ok := dp[k]; ok {
						row = append(row, formatValue(v))
					} else {
						row = append(row, "")
					}
				}
				tableRows = append(tableRows, row)
			}
		}

		fmt.Println()
		fmt.Println(ui.Table(headers, tableRows))
	}

	// Raw SQL
	if res.RawSQL != "" {
		fmt.Printf("    %s %s\n\n", ui.Dim.Render("SQL:"), ui.Muted.Render(truncate(res.RawSQL, 100)))
	}
}

// ── Utilities ───────────────────────────────────────────────────────────────

func (r *repl) resolveDB(args []string) string {
	for _, a := range args {
		if !strings.HasSuffix(a, "m") && !strings.HasSuffix(a, "h") && !strings.HasSuffix(a, "d") {
			return a
		}
	}
	return r.dbName
}

// refreshContext gathers live DB state and caches it as a text block for AI prompts.
func (r *repl) refreshContext(ctx context.Context) {
	dc, err := ai.GatherContext(ctx, r.conn)
	if err != nil {
		r.dbContext = ""
		return
	}
	r.dbContext = dc.FormatForPrompt()
}

func collectDataKeys(rows []map[string]any) []string {
	seen := map[string]bool{}
	var keys []string
	for _, dp := range rows {
		if data, ok := dp["data"].(map[string]any); ok {
			for k := range data {
				if !seen[k] {
					seen[k] = true
					keys = append(keys, k)
				}
			}
		}
	}
	// Sort for consistency – keep first 8 keys max for readability
	if len(keys) > 8 {
		keys = keys[:8]
	}
	return keys
}

// collectFlatKeys returns column names from flat query results in stable insertion order.
func collectFlatKeys(rows []map[string]any) []string {
	seen := map[string]bool{}
	var keys []string
	for _, dp := range rows {
		for k := range dp {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	// Cap at 12 columns for readability
	if len(keys) > 12 {
		keys = keys[:12]
	}
	return keys
}

func formatTime(v any) string {
	if t, ok := v.(time.Time); ok {
		return t.Format("15:04:05")
	}
	return fmt.Sprintf("%v", v)
}

func formatValue(v any) string {
	switch n := v.(type) {
	case float64:
		if n == float64(int64(n)) {
			return fmt.Sprintf("%.0f", n)
		}
		return fmt.Sprintf("%.2f", n)
	case nil:
		return ""
	default:
		s := fmt.Sprintf("%v", v)
		if len(s) > 20 {
			return s[:17] + "…"
		}
		return s
	}
}

func truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > max {
		return s[:max-1] + "…"
	}
	return s
}

func parseDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "d") {
		s = strings.TrimSuffix(s, "d")
		var days int
		if _, err := fmt.Sscanf(s, "%d", &days); err == nil {
			return time.Duration(days) * 24 * time.Hour, nil
		}
	}
	return time.ParseDuration(s)
}

func looksLikeQuestion(s string) bool {
	lower := strings.ToLower(s)
	for _, prefix := range []string{
		"what", "why", "how", "when", "where", "which", "who",
		"is ", "are ", "can ", "could ", "should ", "would ",
		"show me", "tell me", "explain", "describe",
		"find", "check", "investigate",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return strings.HasSuffix(s, "?")
}

func cleanSQL(sql string) string {
	sql = strings.TrimPrefix(sql, "```sql")
	sql = strings.TrimPrefix(sql, "```")
	sql = strings.TrimSuffix(sql, "```")
	return strings.TrimSpace(sql)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

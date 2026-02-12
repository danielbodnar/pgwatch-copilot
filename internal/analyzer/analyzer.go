// Package analyzer provides metric analysis functions for pgwatch data.
package analyzer

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/pgwatch-copilot/internal/db"
)

// AnalysisResult holds a structured analysis of metric data.
type AnalysisResult struct {
	MetricName  string
	DBName      string
	TimeRange   string
	Summary     string
	DataPoints  []map[string]any
	Insights    []string
	Warnings    []string
	RawSQL      string
}

// Analyzer provides methods for analyzing pgwatch metrics.
type Analyzer struct {
	conn *db.Conn
}

// NewAnalyzer creates a new Analyzer instance.
func NewAnalyzer(conn *db.Conn) *Analyzer {
	return &Analyzer{conn: conn}
}

// AnalyzeDBStats retrieves and analyzes db_stats metrics.
func (a *Analyzer) AnalyzeDBStats(ctx context.Context, dbName string, since time.Duration) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MetricName: "db_stats",
		DBName:     dbName,
		TimeRange:  since.String(),
	}

	sql := buildMetricQuery("db_stats", dbName, since, 50)
	result.RawSQL = sql

	rows, err := a.conn.QueryRows(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("failed to query db_stats: %w", err)
	}

	result.DataPoints = rows

	if len(rows) == 0 {
		result.Summary = "No db_stats data available for the specified time range."
		return result, nil
	}

	result.Summary = fmt.Sprintf("Found %d db_stats data points over %s", len(rows), since)
	result.Insights = analyzeDBStatsData(rows)
	return result, nil
}

// AnalyzeStatActivity retrieves and analyzes stat_activity metrics.
func (a *Analyzer) AnalyzeStatActivity(ctx context.Context, dbName string, since time.Duration) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MetricName: "stat_activity",
		DBName:     dbName,
		TimeRange:  since.String(),
	}

	sql := buildMetricQuery("stat_activity", dbName, since, 50)
	result.RawSQL = sql

	rows, err := a.conn.QueryRows(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("failed to query stat_activity: %w", err)
	}

	result.DataPoints = rows
	if len(rows) == 0 {
		result.Summary = "No stat_activity data available."
		return result, nil
	}

	result.Summary = fmt.Sprintf("Found %d stat_activity data points over %s", len(rows), since)
	result.Insights = analyzeStatActivityData(rows)
	return result, nil
}

// AnalyzeWAL retrieves and analyzes WAL/replication metrics.
func (a *Analyzer) AnalyzeWAL(ctx context.Context, dbName string, since time.Duration) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MetricName: "wal",
		DBName:     dbName,
		TimeRange:  since.String(),
	}

	sql := buildMetricQuery("wal", dbName, since, 50)
	result.RawSQL = sql

	rows, err := a.conn.QueryRows(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("failed to query wal: %w", err)
	}

	result.DataPoints = rows
	if len(rows) == 0 {
		result.Summary = "No WAL data available."
		return result, nil
	}

	result.Summary = fmt.Sprintf("Found %d WAL data points over %s", len(rows), since)
	return result, nil
}

// AnalyzeLocksAndBlockers queries for blocking/locking information.
func (a *Analyzer) AnalyzeLocksAndBlockers(ctx context.Context, dbName string, since time.Duration) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MetricName: "locks",
		DBName:     dbName,
		TimeRange:  since.String(),
	}

	sql := buildMetricQuery("locks", dbName, since, 50)
	result.RawSQL = sql

	rows, err := a.conn.QueryRows(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("failed to query locks: %w", err)
	}

	result.DataPoints = rows
	if len(rows) == 0 {
		result.Summary = "No lock data available."
		return result, nil
	}

	result.Summary = fmt.Sprintf("Found %d lock data points over %s", len(rows), since)
	result.Insights = analyzeLockData(rows)
	return result, nil
}

// AnalyzeTableStats retrieves and analyzes table-level statistics.
func (a *Analyzer) AnalyzeTableStats(ctx context.Context, dbName string, since time.Duration) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MetricName: "table_stats",
		DBName:     dbName,
		TimeRange:  since.String(),
	}

	sql := buildMetricQuery("table_stats", dbName, since, 50)
	result.RawSQL = sql

	rows, err := a.conn.QueryRows(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("failed to query table_stats: %w", err)
	}

	result.DataPoints = rows
	if len(rows) == 0 {
		result.Summary = "No table_stats data available."
		return result, nil
	}

	result.Summary = fmt.Sprintf("Found %d table_stats data points over %s", len(rows), since)
	result.Insights = analyzeTableStatsData(rows)
	return result, nil
}

// AnalyzeIndexStats retrieves and analyzes index usage statistics.
func (a *Analyzer) AnalyzeIndexStats(ctx context.Context, dbName string, since time.Duration) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MetricName: "index_stats",
		DBName:     dbName,
		TimeRange:  since.String(),
	}

	sql := buildMetricQuery("index_stats", dbName, since, 50)
	result.RawSQL = sql

	rows, err := a.conn.QueryRows(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("failed to query index_stats: %w", err)
	}

	result.DataPoints = rows
	if len(rows) == 0 {
		result.Summary = "No index_stats data available."
		return result, nil
	}

	result.Summary = fmt.Sprintf("Found %d index_stats data points over %s", len(rows), since)
	return result, nil
}

// RunCustomQuery executes a user-specified SQL query against the metrics DB.
func (a *Analyzer) RunCustomQuery(ctx context.Context, sql string) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MetricName: "custom_query",
		RawSQL:     sql,
	}

	rows, err := a.conn.QueryRows(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("custom query failed: %w", err)
	}

	result.DataPoints = rows
	result.Summary = fmt.Sprintf("Query returned %d rows", len(rows))
	return result, nil
}

// GetHealthOverview provides a high-level health overview of a monitored database.
func (a *Analyzer) GetHealthOverview(ctx context.Context, dbName string) (*AnalysisResult, error) {
	result := &AnalysisResult{
		MetricName: "health_overview",
		DBName:     dbName,
	}

	var insights []string
	var warnings []string

	// 1. Check db_stats for general health
	dbStatsSQL := buildMetricQuery("db_stats", dbName, 15*time.Minute, 5)
	dbRows, err := a.conn.QueryRows(ctx, dbStatsSQL)
	if err == nil && len(dbRows) > 0 {
		insights = append(insights, fmt.Sprintf("db_stats: %d recent data points available", len(dbRows)))
		dbInsights := analyzeDBStatsData(dbRows)
		warnings = append(warnings, dbInsights...)
	} else {
		insights = append(insights, "db_stats: no recent data")
	}

	// 2. Check for lock activity
	lockSQL := buildMetricQuery("locks", dbName, 15*time.Minute, 5)
	lockRows, err := a.conn.QueryRows(ctx, lockSQL)
	if err == nil && len(lockRows) > 0 {
		lockInsights := analyzeLockData(lockRows)
		if len(lockInsights) > 0 {
			warnings = append(warnings, lockInsights...)
		} else {
			insights = append(insights, "locks: no concerning lock activity")
		}
	}

	// 3. Check stat_activity
	actSQL := buildMetricQuery("stat_activity", dbName, 15*time.Minute, 5)
	actRows, err := a.conn.QueryRows(ctx, actSQL)
	if err == nil && len(actRows) > 0 {
		actInsights := analyzeStatActivityData(actRows)
		if len(actInsights) > 0 {
			warnings = append(warnings, actInsights...)
		} else {
			insights = append(insights, "stat_activity: sessions look normal")
		}
	}

	result.Insights = insights
	result.Warnings = warnings

	if len(warnings) > 0 {
		result.Summary = fmt.Sprintf("⚠ Health overview for %q: %d insights, %d warnings", dbName, len(insights), len(warnings))
	} else {
		result.Summary = fmt.Sprintf("✓ Health overview for %q: %d insights, no warnings", dbName, len(insights))
	}

	return result, nil
}

// --- Helper functions ---

func buildMetricQuery(metric, dbName string, since time.Duration, limit int) string {
	quotedMetric := `"` + strings.ReplaceAll(metric, `"`, `""`) + `"`
	where := fmt.Sprintf("time > now() - interval '%d seconds'", int(since.Seconds()))
	if dbName != "" {
		where += fmt.Sprintf(" AND dbname = '%s'", strings.ReplaceAll(dbName, "'", "''"))
	}
	return fmt.Sprintf("SELECT time, dbname, data, tag_data FROM public.%s WHERE %s ORDER BY time DESC LIMIT %d", quotedMetric, where, limit)
}

func extractJSONBFloat(data any, key string) (float64, bool) {
	if m, ok := data.(map[string]any); ok {
		if v, ok := m[key]; ok {
			switch n := v.(type) {
			case float64:
				return n, true
			case int64:
				return float64(n), true
			case int32:
				return float64(n), true
			case int:
				return float64(n), true
			}
		}
	}
	return 0, false
}

func analyzeDBStatsData(rows []map[string]any) []string {
	var insights []string
	for _, row := range rows {
		data := row["data"]
		if deadlocks, ok := extractJSONBFloat(data, "deadlocks"); ok && deadlocks > 0 {
			insights = append(insights, fmt.Sprintf("⚠ Deadlocks detected: %.0f", deadlocks))
		}
		if rollbacks, ok := extractJSONBFloat(data, "xact_rollback"); ok {
			if commits, ok2 := extractJSONBFloat(data, "xact_commit"); ok2 && commits > 0 {
				ratio := rollbacks / (commits + rollbacks) * 100
				if ratio > 5 {
					insights = append(insights, fmt.Sprintf("⚠ High rollback ratio: %.1f%%", ratio))
				}
			}
		}
		if conflicts, ok := extractJSONBFloat(data, "conflicts"); ok && conflicts > 0 {
			insights = append(insights, fmt.Sprintf("⚠ Replication conflicts: %.0f", conflicts))
		}
		if tempBytes, ok := extractJSONBFloat(data, "temp_bytes"); ok && tempBytes > 100*1024*1024 {
			insights = append(insights, fmt.Sprintf("⚠ High temp file usage: %.1f MB", tempBytes/1024/1024))
		}
	}
	return insights
}

func analyzeStatActivityData(rows []map[string]any) []string {
	var insights []string
	for _, row := range rows {
		data := row["data"]
		if blocked, ok := extractJSONBFloat(data, "blocked_queries"); ok && blocked > 0 {
			insights = append(insights, fmt.Sprintf("⚠ Blocked queries: %.0f", blocked))
		}
		if idle, ok := extractJSONBFloat(data, "idle_in_transaction"); ok && idle > 5 {
			insights = append(insights, fmt.Sprintf("⚠ High idle-in-transaction sessions: %.0f", idle))
		}
		if active, ok := extractJSONBFloat(data, "active"); ok && active > 50 {
			insights = append(insights, fmt.Sprintf("⚠ High number of active sessions: %.0f", active))
		}
		if waiting, ok := extractJSONBFloat(data, "waiting"); ok && waiting > 5 {
			insights = append(insights, fmt.Sprintf("⚠ Waiting sessions: %.0f", waiting))
		}
	}
	return insights
}

func analyzeLockData(rows []map[string]any) []string {
	var insights []string
	for _, row := range rows {
		data := row["data"]
		if exclLocks, ok := extractJSONBFloat(data, "exclusive"); ok && exclLocks > 0 {
			insights = append(insights, fmt.Sprintf("⚠ Exclusive locks detected: %.0f", exclLocks))
		}
		if accessExcl, ok := extractJSONBFloat(data, "access_exclusive"); ok && accessExcl > 0 {
			insights = append(insights, fmt.Sprintf("🔒 AccessExclusive locks (DDL): %.0f", accessExcl))
		}
		if deadlocks, ok := extractJSONBFloat(data, "deadlocks"); ok && deadlocks > 0 {
			insights = append(insights, fmt.Sprintf("💀 Deadlocks: %.0f", deadlocks))
		}
	}
	return insights
}

func analyzeTableStatsData(rows []map[string]any) []string {
	var insights []string
	for _, row := range rows {
		data := row["data"]
		if seqScans, ok := extractJSONBFloat(data, "seq_scan"); ok {
			if idxScans, ok2 := extractJSONBFloat(data, "idx_scan"); ok2 && seqScans > 0 {
				ratio := seqScans / (seqScans + idxScans) * 100
				if ratio > 80 && seqScans > 100 {
					insights = append(insights, fmt.Sprintf("⚠ High sequential scan ratio: %.1f%% (consider adding indexes)", ratio))
				}
			}
		}
		if deadTuples, ok := extractJSONBFloat(data, "n_dead_tup"); ok && deadTuples > 10000 {
			insights = append(insights, fmt.Sprintf("⚠ High dead tuple count: %.0f (vacuum may be needed)", deadTuples))
		}
	}
	return insights
}

// FormatResult formats an AnalysisResult into a human-readable string.
func FormatResult(r *AnalysisResult) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("═══ %s Analysis ═══\n", r.MetricName))
	if r.DBName != "" {
		sb.WriteString(fmt.Sprintf("Database: %s\n", r.DBName))
	}
	if r.TimeRange != "" {
		sb.WriteString(fmt.Sprintf("Time Range: last %s\n", r.TimeRange))
	}
	sb.WriteString(fmt.Sprintf("\n%s\n", r.Summary))

	if len(r.Insights) > 0 {
		sb.WriteString("\n📊 Insights:\n")
		for _, insight := range r.Insights {
			sb.WriteString(fmt.Sprintf("  • %s\n", insight))
		}
	}

	if len(r.Warnings) > 0 {
		sb.WriteString("\n⚠ Warnings:\n")
		for _, w := range r.Warnings {
			sb.WriteString(fmt.Sprintf("  • %s\n", w))
		}
	}

	if len(r.DataPoints) > 0 && len(r.DataPoints) <= 10 {
		sb.WriteString(fmt.Sprintf("\n📋 Data Points (%d):\n", len(r.DataPoints)))
		for i, dp := range r.DataPoints {
			sb.WriteString(fmt.Sprintf("  [%d] time=%v dbname=%v\n", i+1, dp["time"], dp["dbname"]))
			if data, ok := dp["data"].(map[string]any); ok {
				for k, v := range data {
					sb.WriteString(fmt.Sprintf("       %s: %v\n", k, v))
				}
			}
		}
	} else if len(r.DataPoints) > 10 {
		sb.WriteString(fmt.Sprintf("\n📋 %d data points (showing first 3):\n", len(r.DataPoints)))
		for i := 0; i < 3 && i < len(r.DataPoints); i++ {
			dp := r.DataPoints[i]
			sb.WriteString(fmt.Sprintf("  [%d] time=%v dbname=%v\n", i+1, dp["time"], dp["dbname"]))
			if data, ok := dp["data"].(map[string]any); ok {
				for k, v := range data {
					sb.WriteString(fmt.Sprintf("       %s: %v\n", k, v))
				}
			}
		}
		sb.WriteString("  ...\n")
	}

	return sb.String()
}

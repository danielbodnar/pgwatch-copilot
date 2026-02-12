// Package ai – context.go gathers live database context to feed the LLM.
package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/pgwatch-copilot/internal/db"
)

// DBContext holds a rich snapshot of the pgwatch metrics database that
// can be serialised and injected into every LLM prompt so the model
// gives precise, data‑backed answers instead of generic advice.
type DBContext struct {
	Databases    []string              `json:"databases"`
	Metrics      []MetricContext       `json:"metrics"`
	RecentStats  map[string]any        `json:"recent_stats,omitempty"`
	TimeRange    string                `json:"time_range"`
	GatheredAt   time.Time             `json:"gathered_at"`
}

// MetricContext holds per-metric schema information.
type MetricContext struct {
	Name       string   `json:"name"`
	RowCount   int64    `json:"row_count"`
	JSONBKeys  []string `json:"jsonb_keys"`
	Databases  []string `json:"databases"`
	OldestTime string   `json:"oldest,omitempty"`
	NewestTime string   `json:"newest,omitempty"`
}

// GatherContext queries the live database and assembles a rich context
// object that can be embedded in the system prompt.
func GatherContext(ctx context.Context, conn *db.Conn) (*DBContext, error) {
	dc := &DBContext{GatheredAt: time.Now()}

	// ── 1.  Discover all metric tables ──────────────────────────────────
	metricSQL := `
		SELECT c.relname AS name
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public'
		  AND c.relkind IN ('r','p')
		  AND c.relname NOT LIKE 'pg_%'
		  AND c.relname NOT LIKE 'sql_%'
		ORDER BY c.relname`
	metricRows, err := conn.QueryRows(ctx, metricSQL)
	if err != nil {
		return nil, fmt.Errorf("discover metrics: %w", err)
	}

	for _, r := range metricRows {
		name, _ := r["name"].(string)
		if name == "" {
			continue
		}
		mc := MetricContext{Name: name}

		// row count (fast estimate)
		cnt, _ := conn.QueryScalar(ctx,
			fmt.Sprintf(`SELECT COALESCE(n_live_tup,0) FROM pg_stat_user_tables WHERE relname='%s'`, name))
		if v, ok := cnt.(int64); ok {
			mc.RowCount = v
		}

		// distinct dbnames
		dbRows, _ := conn.QueryRows(ctx,
			fmt.Sprintf(`SELECT DISTINCT dbname FROM public."%s" ORDER BY dbname LIMIT 20`, name))
		for _, dr := range dbRows {
			if d, ok := dr["dbname"].(string); ok {
				mc.Databases = append(mc.Databases, d)
				// also collect globally
				if !sliceContains(dc.Databases, d) {
					dc.Databases = append(dc.Databases, d)
				}
			}
		}

		// jsonb keys from the latest row's "data" column
		keyRows, _ := conn.QueryRows(ctx,
			fmt.Sprintf(`SELECT DISTINCT k FROM (
				SELECT jsonb_object_keys(data) AS k
				FROM public."%s" ORDER BY time DESC LIMIT 5
			) sub ORDER BY k`, name))
		for _, kr := range keyRows {
			if k, ok := kr["k"].(string); ok {
				mc.JSONBKeys = append(mc.JSONBKeys, k)
			}
		}

		// time range
		timeRows, _ := conn.QueryRows(ctx,
			fmt.Sprintf(`SELECT MIN(time) AS oldest, MAX(time) AS newest FROM public."%s"`, name))
		if len(timeRows) > 0 {
			if t, ok := timeRows[0]["oldest"].(time.Time); ok {
				mc.OldestTime = t.Format(time.RFC3339)
			}
			if t, ok := timeRows[0]["newest"].(time.Time); ok {
				mc.NewestTime = t.Format(time.RFC3339)
			}
		}

		dc.Metrics = append(dc.Metrics, mc)
	}

	// ── 2.  Gather quick recent stats summaries ─────────────────────────
	dc.RecentStats = make(map[string]any)

	// CPU load summary per DB
	cpuRows, _ := conn.QueryRows(ctx, `
		SELECT dbname,
			   ROUND(AVG((data->>'cpu_utilization')::numeric),2) AS avg_cpu,
			   ROUND(MAX((data->>'cpu_utilization')::numeric),2) AS max_cpu
		FROM public."cpu_load"
		WHERE time > now() - interval '1 hour'
		GROUP BY dbname ORDER BY avg_cpu DESC`)
	if len(cpuRows) > 0 {
		dc.RecentStats["cpu_load_1h"] = cpuRows
	}

	// Transaction rates per DB
	txRows, _ := conn.QueryRows(ctx, `
		SELECT dbname,
			   ROUND(AVG((data->>'xact_commit')::numeric),0) AS avg_commits,
			   ROUND(AVG((data->>'xact_rollback')::numeric),0) AS avg_rollbacks,
			   ROUND(AVG((data->>'deadlocks')::numeric),2) AS avg_deadlocks
		FROM public."db_stats"
		WHERE time > now() - interval '1 hour'
		GROUP BY dbname ORDER BY avg_commits DESC`)
	if len(txRows) > 0 {
		dc.RecentStats["db_stats_1h"] = txRows
	}

	// Lock summary
	lockRows, _ := conn.QueryRows(ctx, `
		SELECT dbname,
			   ROUND(AVG((data->>'exclusive')::numeric),2) AS avg_exclusive,
			   ROUND(AVG((data->>'access_exclusive')::numeric),2) AS avg_access_exclusive,
			   ROUND(AVG((data->>'row_exclusive')::numeric),2) AS avg_row_exclusive
		FROM public."locks"
		WHERE time > now() - interval '1 hour'
		GROUP BY dbname ORDER BY avg_exclusive DESC`)
	if len(lockRows) > 0 {
		dc.RecentStats["locks_1h"] = lockRows
	}

	// Session summary
	sessRows, _ := conn.QueryRows(ctx, `
		SELECT dbname,
			   ROUND(AVG((data->>'active')::numeric),0) AS avg_active,
			   ROUND(AVG((data->>'idle')::numeric),0) AS avg_idle,
			   ROUND(AVG((data->>'idle_in_transaction')::numeric),0) AS avg_idle_in_tx
		FROM public."stat_activity"
		WHERE time > now() - interval '1 hour'
		GROUP BY dbname ORDER BY avg_active DESC`)
	if len(sessRows) > 0 {
		dc.RecentStats["sessions_1h"] = sessRows
	}

	// Table bloat summary
	bloatRows, _ := conn.QueryRows(ctx, `
		SELECT dbname,
			   ROUND(AVG((data->>'n_dead_tup')::numeric),0) AS avg_dead_tuples,
			   ROUND(AVG((data->>'seq_scan')::numeric),0) AS avg_seq_scans,
			   ROUND(AVG((data->>'idx_scan')::numeric),0) AS avg_idx_scans
		FROM public."table_stats"
		WHERE time > now() - interval '1 hour'
		GROUP BY dbname ORDER BY avg_dead_tuples DESC`)
	if len(bloatRows) > 0 {
		dc.RecentStats["table_stats_1h"] = bloatRows
	}

	// Compute time range string
	if len(dc.Metrics) > 0 {
		var oldest, newest time.Time
		for _, m := range dc.Metrics {
			if m.OldestTime != "" {
				if t, err := time.Parse(time.RFC3339, m.OldestTime); err == nil {
					if oldest.IsZero() || t.Before(oldest) {
						oldest = t
					}
				}
			}
			if m.NewestTime != "" {
				if t, err := time.Parse(time.RFC3339, m.NewestTime); err == nil {
					if newest.IsZero() || t.After(newest) {
						newest = t
					}
				}
			}
		}
		if !oldest.IsZero() && !newest.IsZero() {
			dc.TimeRange = fmt.Sprintf("%s to %s (%.0f hours)",
				oldest.Format("2006-01-02 15:04"),
				newest.Format("2006-01-02 15:04"),
				newest.Sub(oldest).Hours())
		}
	}

	return dc, nil
}

// FormatForPrompt renders the context as a concise text block for the LLM.
func (dc *DBContext) FormatForPrompt() string {
	var sb strings.Builder

	sb.WriteString("=== LIVE DATABASE STATE ===\n")
	sb.WriteString(fmt.Sprintf("Databases monitored: %s\n", strings.Join(dc.Databases, ", ")))
	sb.WriteString(fmt.Sprintf("Data time range: %s\n\n", dc.TimeRange))

	sb.WriteString("=== METRIC TABLES (public schema) ===\n")
	for _, m := range dc.Metrics {
		sb.WriteString(fmt.Sprintf("• %s  (%d rows, dbs: %s)\n",
			m.Name, m.RowCount, strings.Join(m.Databases, ", ")))
		if len(m.JSONBKeys) > 0 {
			sb.WriteString(fmt.Sprintf("    data jsonb keys: %s\n", strings.Join(m.JSONBKeys, ", ")))
		}
	}

	if len(dc.RecentStats) > 0 {
		sb.WriteString("\n=== RECENT STATS (last 1 hour) ===\n")
		for label, data := range dc.RecentStats {
			j, _ := json.MarshalIndent(data, "  ", "  ")
			sb.WriteString(fmt.Sprintf("\n%s:\n  %s\n", label, string(j)))
		}
	}

	return sb.String()
}

// FormatMetricDetail returns a detailed view of one metric for the AI.
func FormatMetricDetail(ctx context.Context, conn *db.Conn, metricName, dbName string, rows []map[string]any) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("=== METRIC: %s", metricName))
	if dbName != "" {
		sb.WriteString(fmt.Sprintf(" (database: %s)", dbName))
	}
	sb.WriteString(" ===\n")

	// Get the actual JSONB keys for this metric
	keyRows, _ := conn.QueryRows(ctx,
		fmt.Sprintf(`SELECT DISTINCT k FROM (
			SELECT jsonb_object_keys(data) AS k
			FROM public."%s" ORDER BY time DESC LIMIT 10
		) sub ORDER BY k`, metricName))
	var keys []string
	for _, kr := range keyRows {
		if k, ok := kr["k"].(string); ok {
			keys = append(keys, k)
		}
	}
	sb.WriteString(fmt.Sprintf("Available JSONB keys in data column: %s\n", strings.Join(keys, ", ")))
	sb.WriteString(fmt.Sprintf("Number of data points provided: %d\n\n", len(rows)))

	// Format the actual data in a compact way
	sb.WriteString("DATA POINTS (most recent first):\n")
	for i, row := range rows {
		if i >= 15 { // cap at 15 rows for the AI
			sb.WriteString(fmt.Sprintf("... and %d more rows\n", len(rows)-15))
			break
		}
		t, _ := row["time"].(time.Time)
		dbN, _ := row["dbname"].(string)
		data, _ := row["data"].(map[string]any)

		sb.WriteString(fmt.Sprintf("[%s] db=%s ", t.Format("2006-01-02 15:04:05"), dbN))
		// Write key=value pairs compactly
		pairs := make([]string, 0, len(data))
		for k, v := range data {
			pairs = append(pairs, fmt.Sprintf("%s=%v", k, v))
		}
		sb.WriteString(strings.Join(pairs, " "))
		sb.WriteString("\n")
	}

	return sb.String()
}

func sliceContains(s []string, v string) bool {
	for _, item := range s {
		if item == v {
			return true
		}
	}
	return false
}

// Package metrics provides functions to discover and query pgwatch metric data.
package metrics

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/pgwatch-copilot/internal/db"
)

// MetricInfo describes a pgwatch metric table discovered in the measurements database.
type MetricInfo struct {
	Name       string
	DBNames    []string
	RowCount   int64
	OldestTime time.Time
	NewestTime time.Time
}

// DiscoverMetrics returns a list of all metric tables in the pgwatch measurements database.
// It looks at public schema tables that follow the pgwatch convention.
func DiscoverMetrics(ctx context.Context, conn *db.Conn) ([]MetricInfo, error) {
	// pgwatch stores metric tables in the public schema with a comment marker
	sql := `
		SELECT c.relname AS metric_name
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public'
		  AND c.relkind IN ('r', 'p')  -- regular and partitioned tables
		  AND c.relname NOT LIKE 'pg_%'
		  AND c.relname NOT LIKE 'sql_%'
		ORDER BY c.relname
	`
	rows, err := conn.QueryRows(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("failed to discover metrics: %w", err)
	}

	var metrics []MetricInfo
	for _, row := range rows {
		name, _ := row["metric_name"].(string)
		if name == "" {
			continue
		}
		metrics = append(metrics, MetricInfo{Name: name})
	}
	return metrics, nil
}

// GetMetricSummary returns summary information for a specific metric table.
func GetMetricSummary(ctx context.Context, conn *db.Conn, metricName string) (*MetricInfo, error) {
	info := &MetricInfo{Name: metricName}

	// Check if the metric table exists
	existsSQL := fmt.Sprintf(`SELECT to_regclass('public.%s') IS NOT NULL`, quoteIdent(metricName))
	exists, err := conn.QueryScalar(ctx, existsSQL)
	if err != nil {
		return nil, err
	}
	if exists != true {
		return nil, fmt.Errorf("metric table %q does not exist", metricName)
	}

	// Get row count estimate (fast, from pg_stat)
	countSQL := fmt.Sprintf(`SELECT COALESCE(
		(SELECT n_live_tup FROM pg_stat_user_tables WHERE relname = '%s'),
		0
	)`, metricName)
	count, err := conn.QueryScalar(ctx, countSQL)
	if err == nil {
		if v, ok := count.(int64); ok {
			info.RowCount = v
		}
	}

	// Get distinct dbnames
	dbSQL := fmt.Sprintf(`SELECT DISTINCT dbname FROM public.%s ORDER BY dbname LIMIT 100`, quoteIdent(metricName))
	dbRows, err := conn.QueryRows(ctx, dbSQL)
	if err == nil {
		for _, r := range dbRows {
			if d, ok := r["dbname"].(string); ok {
				info.DBNames = append(info.DBNames, d)
			}
		}
	}

	// Get time range
	timeSQL := fmt.Sprintf(`SELECT MIN(time), MAX(time) FROM public.%s`, quoteIdent(metricName))
	timeRows, err := conn.QueryRows(ctx, timeSQL)
	if err == nil && len(timeRows) > 0 {
		if v, ok := timeRows[0]["min"].(time.Time); ok {
			info.OldestTime = v
		}
		if v, ok := timeRows[0]["max"].(time.Time); ok {
			info.NewestTime = v
		}
	}

	return info, nil
}

// QueryMetricData queries raw metric data within a time window.
func QueryMetricData(ctx context.Context, conn *db.Conn, metricName string, dbName string, since time.Duration, limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 100
	}

	var conditions []string
	var args []any
	argIdx := 1

	conditions = append(conditions, fmt.Sprintf("time > now() - $%d::interval", argIdx))
	args = append(args, since.String())
	argIdx++

	if dbName != "" {
		conditions = append(conditions, fmt.Sprintf("dbname = $%d", argIdx))
		args = append(args, dbName)
		argIdx++
	}

	sql := fmt.Sprintf(
		`SELECT time, dbname, data, tag_data FROM public.%s WHERE %s ORDER BY time DESC LIMIT %d`,
		quoteIdent(metricName),
		strings.Join(conditions, " AND "),
		limit,
	)

	return conn.QueryRows(ctx, sql, args...)
}

// QueryLatestMetricValues returns the most recent metric values for a given database.
func QueryLatestMetricValues(ctx context.Context, conn *db.Conn, metricName string, dbName string) (map[string]any, error) {
	var sql string
	var args []any

	if dbName != "" {
		sql = fmt.Sprintf(
			`SELECT time, dbname, data, tag_data FROM public.%s WHERE dbname = $1 ORDER BY time DESC LIMIT 1`,
			quoteIdent(metricName),
		)
		args = append(args, dbName)
	} else {
		sql = fmt.Sprintf(
			`SELECT time, dbname, data, tag_data FROM public.%s ORDER BY time DESC LIMIT 1`,
			quoteIdent(metricName),
		)
	}

	rows, err := conn.QueryRows(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no data found for metric %q", metricName)
	}
	return rows[0], nil
}

// GetAvailableDBNames returns all distinct database names tracked across all metric tables.
func GetAvailableDBNames(ctx context.Context, conn *db.Conn) ([]string, error) {
	sql := `SELECT DISTINCT dbname, metric FROM admin.all_distinct_dbname_metrics ORDER BY dbname`
	rows, err := conn.QueryRows(ctx, sql)
	if err != nil {
		// Fallback: the admin table may not exist, return empty
		return nil, nil
	}

	seen := make(map[string]bool)
	var names []string
	for _, r := range rows {
		if d, ok := r["dbname"].(string); ok && !seen[d] {
			seen[d] = true
			names = append(names, d)
		}
	}
	return names, nil
}

// GetStorageSchemaType returns the pgwatch storage schema type (postgres or timescale).
func GetStorageSchemaType(ctx context.Context, conn *db.Conn) (string, error) {
	sql := `SELECT schema_type FROM admin.storage_schema_type LIMIT 1`
	val, err := conn.QueryScalar(ctx, sql)
	if err != nil {
		return "unknown", err
	}
	if s, ok := val.(string); ok {
		return s, nil
	}
	return "unknown", nil
}

func quoteIdent(s string) string {
	// Simple SQL identifier quoting — prevent injection
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

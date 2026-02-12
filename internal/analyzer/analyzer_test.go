package analyzer

import (
	"strings"
	"testing"
)

func TestAnalyzeDBStatsData(t *testing.T) {
	tests := []struct {
		name     string
		rows     []map[string]any
		wantAny  string // substring we expect in at least one insight
		wantNone string // substring we don't want
	}{
		{
			name: "deadlocks detected",
			rows: []map[string]any{
				{"data": map[string]any{"deadlocks": float64(3), "xact_commit": float64(1000), "xact_rollback": float64(10)}},
			},
			wantAny: "Deadlocks",
		},
		{
			name: "no issues",
			rows: []map[string]any{
				{"data": map[string]any{"deadlocks": float64(0), "xact_commit": float64(1000), "xact_rollback": float64(10)}},
			},
			wantNone: "Deadlocks",
		},
		{
			name: "high rollback ratio",
			rows: []map[string]any{
				{"data": map[string]any{"deadlocks": float64(0), "xact_commit": float64(100), "xact_rollback": float64(50)}},
			},
			wantAny: "rollback ratio",
		},
		{
			name: "high temp file usage",
			rows: []map[string]any{
				{"data": map[string]any{"temp_bytes": float64(500 * 1024 * 1024)}},
			},
			wantAny: "temp file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			insights := analyzeDBStatsData(tt.rows)
			joined := strings.Join(insights, " ")

			if tt.wantAny != "" {
				found := false
				for _, ins := range insights {
					if strings.Contains(strings.ToLower(ins), strings.ToLower(tt.wantAny)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected insight containing %q, got: %v", tt.wantAny, insights)
				}
			}

			if tt.wantNone != "" && strings.Contains(strings.ToLower(joined), strings.ToLower(tt.wantNone)) {
				t.Errorf("did not expect insight containing %q, got: %v", tt.wantNone, insights)
			}
		})
	}
}

func TestAnalyzeLockData(t *testing.T) {
	rows := []map[string]any{
		{"data": map[string]any{"exclusive": float64(2), "access_exclusive": float64(1), "deadlocks": float64(1)}},
	}

	insights := analyzeLockData(rows)
	if len(insights) < 2 {
		t.Errorf("expected at least 2 insights for lock data with issues, got %d", len(insights))
	}

	hasExclusive := false
	hasDeadlock := false
	for _, ins := range insights {
		if strings.Contains(ins, "Exclusive") {
			hasExclusive = true
		}
		if strings.Contains(ins, "Deadlock") {
			hasDeadlock = true
		}
	}

	if !hasExclusive {
		t.Error("expected exclusive lock insight")
	}
	if !hasDeadlock {
		t.Error("expected deadlock insight")
	}
}

func TestAnalyzeStatActivityData(t *testing.T) {
	rows := []map[string]any{
		{"data": map[string]any{
			"blocked_queries":      float64(5),
			"idle_in_transaction":  float64(10),
			"active":              float64(60),
			"waiting":             float64(8),
		}},
	}

	insights := analyzeStatActivityData(rows)
	if len(insights) < 3 {
		t.Errorf("expected at least 3 insights, got %d: %v", len(insights), insights)
	}
}

func TestAnalyzeTableStatsData(t *testing.T) {
	rows := []map[string]any{
		{"data": map[string]any{
			"seq_scan":   float64(900),
			"idx_scan":   float64(100),
			"n_dead_tup": float64(50000),
		}},
	}

	insights := analyzeTableStatsData(rows)
	if len(insights) < 2 {
		t.Errorf("expected at least 2 insights (seq scan ratio + dead tuples), got %d: %v", len(insights), insights)
	}
}

func TestFormatResult(t *testing.T) {
	result := &AnalysisResult{
		MetricName: "test_metric",
		DBName:     "testdb",
		TimeRange:  "1h",
		Summary:    "Test summary",
		Insights:   []string{"insight1", "insight2"},
		Warnings:   []string{"warning1"},
	}

	output := FormatResult(result)
	if !strings.Contains(output, "test_metric") {
		t.Error("output should contain metric name")
	}
	if !strings.Contains(output, "testdb") {
		t.Error("output should contain database name")
	}
	if !strings.Contains(output, "insight1") {
		t.Error("output should contain insights")
	}
	if !strings.Contains(output, "warning1") {
		t.Error("output should contain warnings")
	}
}

func TestBuildMetricQuery(t *testing.T) {
	sql := buildMetricQuery("db_stats", "mydb", 3600000000000, 10) // 1 hour in nanoseconds... let's fix
	if !strings.Contains(sql, `"db_stats"`) {
		t.Error("query should contain metric table name")
	}
	if !strings.Contains(sql, "mydb") {
		t.Error("query should contain dbname filter")
	}
	if !strings.Contains(sql, "LIMIT 10") {
		t.Error("query should contain LIMIT")
	}

	// Without dbname
	sqlNoDB := buildMetricQuery("locks", "", 3600000000000, 5)
	if strings.Contains(sqlNoDB, "dbname =") {
		t.Error("query without dbname should not have dbname filter")
	}
}

func TestExtractJSONBFloat(t *testing.T) {
	data := map[string]any{
		"float_val":  float64(42.5),
		"int64_val":  int64(100),
		"string_val": "hello",
	}

	if v, ok := extractJSONBFloat(data, "float_val"); !ok || v != 42.5 {
		t.Errorf("expected 42.5, got %v (ok=%v)", v, ok)
	}

	if v, ok := extractJSONBFloat(data, "int64_val"); !ok || v != 100 {
		t.Errorf("expected 100, got %v (ok=%v)", v, ok)
	}

	if _, ok := extractJSONBFloat(data, "string_val"); ok {
		t.Error("string value should not be extractable as float")
	}

	if _, ok := extractJSONBFloat(data, "missing"); ok {
		t.Error("missing key should not be extractable")
	}

	// Non-map input
	if _, ok := extractJSONBFloat("not a map", "key"); ok {
		t.Error("non-map input should not be extractable")
	}
}

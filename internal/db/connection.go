// Package db provides database connectivity and query helpers for pgwatch metrics.
package db

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config holds PostgreSQL connection parameters.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// ConnectionString returns the PostgreSQL connection string.
func (c *Config) ConnectionString() string {
	sslMode := c.SSLMode
	if sslMode == "" {
		sslMode = "prefer"
	}
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.DBName, sslMode,
	)
}

// Conn wraps a pgxpool connection with helper methods for querying pgwatch metrics.
type Conn struct {
	Pool *pgxpool.Pool
	Cfg  *Config
}

// Connect creates a new database connection pool.
func Connect(ctx context.Context, cfg *Config) (*Conn, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.ConnectionString())
	if err != nil {
		return nil, fmt.Errorf("invalid connection config: %w", err)
	}

	poolCfg.MaxConns = 5
	poolCfg.MinConns = 1
	poolCfg.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Conn{Pool: pool, Cfg: cfg}, nil
}

// Close closes the database connection pool.
func (c *Conn) Close() {
	if c.Pool != nil {
		c.Pool.Close()
	}
}

// QueryRows executes a query and returns the results as a slice of maps.
func (c *Conn) QueryRows(ctx context.Context, sql string, args ...any) ([]map[string]any, error) {
	rows, err := c.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	fieldDescs := rows.FieldDescriptions()
	var results []map[string]any

	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		row := make(map[string]any, len(fieldDescs))
		for i, fd := range fieldDescs {
			row[fd.Name] = normalizeValue(values[i])
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return results, nil
}

// normalizeValue converts pgx-specific types (pgtype.Numeric, etc.) to native Go types
// so consumers don't need to handle pgx internals.
func normalizeValue(v any) any {
	switch n := v.(type) {
	case pgtype.Numeric:
		if !n.Valid {
			return nil
		}
		// Convert to float64 via big.Float for precision
		if n.NaN {
			return "NaN"
		}
		if n.Int == nil {
			return float64(0)
		}
		bf := new(big.Float).SetInt(n.Int)
		if n.Exp > 0 {
			exp := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n.Exp)), nil))
			bf.Mul(bf, exp)
		} else if n.Exp < 0 {
			exp := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-n.Exp)), nil))
			bf.Quo(bf, exp)
		}
		f, _ := bf.Float64()
		return f
	case pgtype.Float8:
		if !n.Valid {
			return nil
		}
		return n.Float64
	case pgtype.Float4:
		if !n.Valid {
			return nil
		}
		return float64(n.Float32)
	case pgtype.Int8:
		if !n.Valid {
			return nil
		}
		return n.Int64
	case pgtype.Int4:
		if !n.Valid {
			return nil
		}
		return int64(n.Int32)
	case pgtype.Int2:
		if !n.Valid {
			return nil
		}
		return int64(n.Int16)
	case pgtype.Bool:
		if !n.Valid {
			return nil
		}
		return n.Bool
	case pgtype.Text:
		if !n.Valid {
			return nil
		}
		return n.String
	default:
		return v
	}
}

// QueryScalar executes a query and returns a single scalar value.
func (c *Conn) QueryScalar(ctx context.Context, sql string, args ...any) (any, error) {
	var result any
	err := c.Pool.QueryRow(ctx, sql, args...).Scan(&result)
	if err != nil {
		return nil, fmt.Errorf("scalar query failed: %w", err)
	}
	return result, nil
}

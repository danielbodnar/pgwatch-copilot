# 🐘🤖 pgwatch AI Copilot

**An AI-powered CLI copilot for PostgreSQL monitoring with [pgwatch](https://github.com/cybertec-postgresql/pgwatch)**

> GSoC 2026 Proposal Demo — _Implement AI copilot for pgwatch_

<p align="center">
  <img src="CLI.png" alt="pgwatch-copilot CLI Preview" width="700">
</p>

## Overview

pgwatch-copilot is a standalone, CLI-based AI copilot that allows engineers to analyze PostgreSQL metrics collected by pgwatch using **natural language prompts**. It connects directly to the pgwatch measurements database and provides intelligent analysis of performance metrics.

### Key Features

- **📊 Metric Discovery** — Automatically discover all metric tables and monitored databases
- **🏥 Health Overviews** — One-command health assessment with automatic anomaly detection
- **🔍 Deep Analysis** — Analyze specific metrics (db_stats, locks, sessions, tables, WAL, etc.)
- **🤖 AI-Powered Insights** — Natural language questions answered by LLM (OpenAI or Ollama)
- **⚡ SQL Generation** — Generate pgwatch metric queries from plain English
- **🔧 Raw SQL Access** — Execute custom queries against the metrics database
- **🎨 Beautiful CLI** — Interactive REPL with colored output and smart auto-detection

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    pgwatch-copilot CLI                       │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐ │
│  │   REPL   │  │ Analyzer │  │ AI/LLM   │  │  Metrics   │ │
│  │ (cli/)   │  │(analyzer)│  │ (ai/)    │  │ Discovery  │ │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └─────┬──────┘ │
│       │              │             │               │        │
│  ┌────┴──────────────┴─────────────┴───────────────┴──────┐ │
│  │              Database Connection Layer (db/)            │ │
│  └────────────────────────┬───────────────────────────────┘ │
└───────────────────────────┼─────────────────────────────────┘
                            │
                  ┌─────────▼─────────┐
                  │  pgwatch Metrics  │
                  │    PostgreSQL     │
                  │                   │
                  │ • admin schema    │
                  │ • public.db_stats │
                  │ • public.locks    │
                  │ • public.wal      │
                  │ • ...             │
                  └───────────────────┘
```

### Project Structure

```
pgwatch-copilot/
├── cmd/
│   └── pgwatch-copilot/
│       └── main.go              # Entry point
├── internal/
│   ├── ai/
│   │   ├── client.go            # LLM integration (OpenAI + Ollama)
│   │   ├── client_test.go       # AI client tests
│   │   └── context.go           # Context building for AI prompts
│   ├── analyzer/
│   │   ├── analyzer.go          # Metric analysis & insight generation
│   │   └── analyzer_test.go     # Analyzer tests
│   ├── cmd/
│   │   ├── root.go              # Root command & flag definitions
│   │   ├── interactive.go       # Interactive REPL
│   │   ├── analyze.go           # Analyze command
│   │   ├── ask.go               # AI ask command
│   │   ├── generate.go          # SQL generation command
│   │   ├── metrics.go           # Metrics listing
│   │   ├── status.go            # Health status command
│   │   ├── sql.go               # Raw SQL command
│   │   ├── load.go              # Data loading command
│   │   └── version.go           # Version command
│   ├── db/
│   │   ├── connection.go        # PostgreSQL connection & queries
│   │   └── connection_test.go   # Connection tests
│   ├── metrics/
│   │   └── discovery.go         # Metric table discovery
│   └── ui/
│       └── theme.go             # Terminal styling & ASCII art
├── scripts/
│   ├── sample_data.sql          # Sample pgwatch metrics
│   ├── create_ecommerce_db.sql  # Demo database setup
│   └── ...                      # Additional SQL scripts
├── run.bat                      # Windows quick-run script
├── go.mod
├── go.sum
└── README.md
```

## Dependencies

| Package | Version | Description |
|---------|---------|-------------|
| [github.com/spf13/cobra](https://github.com/spf13/cobra) | v1.10.2 | CLI framework |
| [github.com/jackc/pgx/v5](https://github.com/jackc/pgx) | v5.8.0 | PostgreSQL driver |
| [github.com/charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) | v1.1.0 | Terminal styling |

## Quick Start

### Prerequisites

- **Go 1.21+** — [Install Go](https://go.dev/dl/)
- **PostgreSQL 12+** — Running instance with pgwatch metrics database
- **OpenAI API key** _(optional)_ — For AI-powered analysis
- **Ollama** _(optional)_ — For local LLM inference without API costs

### Build

```bash
# Clone the repository
git clone https://github.com/AhmedOsamaAli/pgwatch-copilot
cd pgwatch-copilot

# Download dependencies
go mod download

# Build the binary
go build -o pgwatch-copilot ./cmd/pgwatch-copilot/

# Or build for Windows
go build -o pgwatch-copilot.exe ./cmd/pgwatch-copilot/
```

### Windows Quick Run

Double-click `run.bat` to build and launch the interactive REPL.

### Setup Sample Data (Demo)

If you don't have a running pgwatch instance, you can load sample data:

```bash
# Create the database
psql -U postgres -c "CREATE ROLE pgwatch WITH LOGIN PASSWORD 'pgwatchadmin';"
psql -U postgres -c "CREATE DATABASE pgwatch_metrics OWNER pgwatch;"

# Load sample metrics data
psql -U postgres -d pgwatch_metrics -f scripts/sample_data.sql

# Grant access
psql -U postgres -d pgwatch_metrics -c "
  GRANT ALL ON SCHEMA admin TO pgwatch;
  GRANT ALL ON SCHEMA public TO pgwatch;
  GRANT ALL ON ALL TABLES IN SCHEMA admin TO pgwatch;
  GRANT ALL ON ALL TABLES IN SCHEMA public TO pgwatch;"
```

### Run

```bash
# Basic connection (defaults: localhost:5432, user=pgwatch)
./pgwatch-copilot --dbname=pgwatch_metrics --password=pgwatchadmin

# With AI enabled (OpenAI)
export OPENAI_API_KEY=sk-...
./pgwatch-copilot --dbname=pgwatch_metrics --password=pgwatchadmin

# With AI enabled (Ollama - local)
./pgwatch-copilot --dbname=pgwatch_metrics --password=pgwatchadmin \
  --ai-provider=ollama --ai-model=llama3.2

# Full custom connection
./pgwatch-copilot \
  --host=10.0.0.42 --port=5432 \
  --user=pgwatch --password=pgwatchadmin \
  --dbname=measurements \
  --ai-provider=openai --ai-model=gpt-4o
```

## Usage Examples

### Interactive Session

```
pgwatch-copilot > metrics
📊 Discovering pgwatch metrics...
Found 11 metric tables:
   1. backends     5. db_stats    9. stat_activity
   2. bgwriter     6. index_stats 10. table_stats
   3. cpu_load     7. locks       11. wal
   4. db_size      8. replication

pgwatch-copilot > use production_app
✓ Active database set to: production_app

pgwatch-copilot [production_app] > status
🏥 Analyzing health for database: production_app
═══ health_overview Analysis ═══
✓ Health overview for "production_app": 3 insights, no warnings
📊 Insights:
  • db_stats: 5 recent data points available
  • locks: no concerning lock activity
  • stat_activity: sessions look normal

pgwatch-copilot [production_app] > analyze db_stats 1h
📊 Analyzing metric: db_stats (last 1h0m0s)
Found 50 data points...

pgwatch-copilot [production_app] > locks
🔒 Analyzing locks (last 30m0s)
📊 Insights:
  • 🔒 AccessExclusive locks (DDL): 1
  • ⚠ Exclusive locks detected: 1

pgwatch-copilot [production_app] > ask why are there deadlocks?
🤖 AI Analysis: Based on the metrics data...

pgwatch-copilot [production_app] > generate show top 5 tables by dead tuple count
🤖 Generated SQL:
SELECT ... FROM public.table_stats ...
Run this query? (y/n):
```

## Commands Reference

| Command                   | Description                              |
| ------------------------- | ---------------------------------------- |
| `metrics` / `ls`          | List all available pgwatch metric tables |
| `databases` / `dbs`       | List all monitored databases             |
| `use <dbname>`            | Set active database context              |
| `schema`                  | Show pgwatch metrics database schema     |
| `status [dbname]`         | Health overview with anomaly detection   |
| `analyze <metric> [time]` | Deep-dive into a specific metric         |
| `locks [dbname]`          | Analyze lock & blocking activity         |
| `sessions [dbname]`       | Analyze session/connection patterns      |
| `tables [dbname]`         | Analyze table statistics (bloat, scans)  |
| `ask <question>`          | AI-powered natural language question     |
| `generate <desc>`         | AI-generated SQL from plain English      |
| `sql <query>`             | Execute raw SQL against metrics DB       |
| `help`                    | Show available commands                  |
| `exit`                    | Exit the copilot                         |

## Environment Variables

| Variable              | Description                     | Default                  |
| --------------------- | ------------------------------- | ------------------------ |
| `PW_SINK_HOST`        | PostgreSQL host                 | `localhost`              |
| `PW_SINK_PORT`        | PostgreSQL port                 | `5432`                   |
| `PW_SINK_USER`        | PostgreSQL user                 | `pgwatch`                |
| `PW_SINK_PASSWORD`    | PostgreSQL password             |                          |
| `PW_SINK_DBNAME`      | Metrics database name           | `pgwatch_metrics`        |
| `OPENAI_API_KEY`      | OpenAI API key                  |                          |
| `COPILOT_AI_PROVIDER` | AI provider (`openai`/`ollama`) | `openai`                 |
| `COPILOT_AI_MODEL`    | AI model override               | auto-detect              |
| `OLLAMA_URL`          | Ollama base URL                 | `http://localhost:11434` |

## Development

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests verbosely
go test -v ./...
```

### Code Structure

The project follows Go best practices:

- **`cmd/`** — Application entry points
- **`internal/`** — Private application code (not importable by external packages)
  - **`ai/`** — AI/LLM client abstraction (supports OpenAI and Ollama)
  - **`analyzer/`** — Metric analysis logic and heuristics
  - **`cmd/`** — Cobra command definitions
  - **`db/`** — Database connection and query helpers
  - **`metrics/`** — Metric discovery and schema introspection
  - **`ui/`** — Terminal styling, colors, and ASCII art
- **`scripts/`** — SQL scripts for demo data

### Adding New Commands

1. Create a new file in `internal/cmd/` (e.g., `mycommand.go`)
2. Define the command using `cobra.Command`
3. Register it in `internal/cmd/root.go` via `rootCmd.AddCommand()`

### Adding New AI Providers

The AI client in `internal/ai/client.go` supports multiple providers:
- Implement the provider-specific API call
- Add a new `Provider` constant
- Update `IsConfigured()` and the chat completion logic

## How It Integrates with pgwatch

pgwatch-copilot connects to the **same metrics/measurements database** that pgwatch writes to:

1. **pgwatch** collects metrics from monitored PostgreSQL instances → writes to a PostgreSQL database
2. **pgwatch-copilot** reads from that same database → analyzes metrics using built-in heuristics + AI

The pgwatch metrics database stores each metric in its own table with a standard schema:

- `time` (timestamptz) — When the metric was collected
- `dbname` (text) — Which database it came from
- `data` (jsonb) — The actual metric values
- `tag_data` (jsonb) — Additional labels/tags

## GSoC 2026 Proposal Context

This project is a proof-of-concept for the **GSoC 2026** proposal: _"Implement AI copilot for pgwatch"_

### 🎯 Project Goals

- Allow engineers to analyze pgwatch metrics using natural language
- Reduce the manual effort of navigating dashboards and correlating data sources
- Provide actionable insights without requiring deep PostgreSQL expertise

### ✅ Implemented Features

- [x] Interactive REPL with colored output
- [x] Metric table discovery and listing
- [x] Database context switching
- [x] Health status overview with anomaly detection
- [x] Deep metric analysis (db_stats, locks, sessions, tables, WAL)
- [x] AI-powered natural language Q&A (OpenAI + Ollama)
- [x] SQL generation from plain English
- [x] Raw SQL execution
- [x] Beautiful ASCII art elephant mascot with lightbulb 🐘💡

### 🚧 Roadmap — Future Features

- [ ] **Time-series visualization** — Spark-line charts in terminal
- [ ] **Alerting integration** — Connect to pgwatch alerting system
- [ ] **Query plan analysis** — Explain analyze with AI suggestions
- [ ] **Index recommendations** — AI-powered index suggestions
- [ ] **Slow query analysis** — Identify and explain slow queries
- [ ] **Replication lag monitoring** — Real-time replica health
- [ ] **Export reports** — Generate PDF/HTML reports
- [ ] **Configuration tuning** — AI-suggested PostgreSQL config changes
- [ ] **Multi-cluster support** — Compare metrics across clusters
- [ ] **Historical trend analysis** — Long-term performance trends
- [ ] **Anomaly detection ML** — Machine learning based anomaly detection
- [ ] **Web UI** — Optional browser-based interface

### 🔐 Security Notes

- **No hardcoded credentials** — All sensitive data (API keys, passwords) are passed via environment variables or CLI flags
- **No secrets in code** — The codebase contains no API keys or passwords
- **Environment-based config** — Uses `OPENAI_API_KEY`, `PW_SINK_PASSWORD` etc.
- **SSL support** — Configurable SSL mode for database connections

### 💡 Skills Demonstrated

- **Go programming** — CLI, database, HTTP clients, testing
- **PostgreSQL** — pgx driver, JSONB queries, pgwatch schema
- **AI/LLM integration** — OpenAI API, Ollama, prompt engineering
- **Software architecture** — Clean separation of concerns, modular design
- **CLI/UX design** — Interactive REPL, colored output, ASCII art

## License

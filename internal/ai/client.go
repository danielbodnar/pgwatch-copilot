// Package ai provides LLM integration for natural language metric analysis.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Provider represents an AI/LLM provider.
type Provider string

const (
	ProviderOpenAI Provider = "openai"
	ProviderOllama Provider = "ollama"
)

// Config holds AI provider configuration.
type Config struct {
	Provider    Provider
	APIKey      string
	Model       string
	BaseURL     string
	MaxTokens   int
	Temperature float64
}

// DefaultOpenAIConfig returns a default OpenAI configuration.
func DefaultOpenAIConfig() *Config {
	return &Config{
		Provider:    ProviderOpenAI,
		APIKey:      os.Getenv("OPENAI_API_KEY"),
		Model:       "gpt-4o-mini",
		BaseURL:     "https://api.openai.com/v1",
		MaxTokens:   2048,
		Temperature: 0.3,
	}
}

// DefaultOllamaConfig returns a default Ollama configuration.
func DefaultOllamaConfig() *Config {
	return &Config{
		Provider:    ProviderOllama,
		Model:       "llama3.2",
		BaseURL:     "http://localhost:11434",
		MaxTokens:   2048,
		Temperature: 0.3,
	}
}

// Client provides methods for interacting with LLM providers.
type Client struct {
	cfg    *Config
	http   *http.Client
}

// NewClient creates a new AI client.
func NewClient(cfg *Config) *Client {
	timeout := 60 * time.Second
	if cfg.Provider == ProviderOllama {
		timeout = 5 * time.Minute // local LLMs need more time
	}
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: timeout,
		},
	}
}

// IsConfigured returns true if the AI client has valid configuration.
func (c *Client) IsConfigured() bool {
	switch c.cfg.Provider {
	case ProviderOpenAI:
		return c.cfg.APIKey != ""
	case ProviderOllama:
		return c.cfg.BaseURL != ""
	default:
		return false
	}
}

// ProviderName returns the display name of the configured provider.
func (c *Client) ProviderName() string {
	return string(c.cfg.Provider)
}

// ModelName returns the configured model name.
func (c *Client) ModelName() string {
	return c.cfg.Model
}

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatRequest represents an OpenAI-compatible chat completion request.
type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature"`
	Stream      bool      `json:"stream"`
}

// chatResponse represents an OpenAI-compatible chat completion response.
type chatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ollamaRequest represents an Ollama API request.
type ollamaRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Options  struct {
		Temperature float64 `json:"temperature"`
		NumPredict  int     `json:"num_predict"`
	} `json:"options"`
}

// ollamaResponse represents an Ollama API response.
type ollamaResponse struct {
	Message Message `json:"message"`
	Error   string  `json:"error,omitempty"`
}

// AnalyzeMetrics sends metric data to the LLM for natural language analysis.
// metricDetail should come from FormatMetricDetail() for best results.
func (c *Client) AnalyzeMetrics(ctx context.Context, metricDetail string, dbContext string, userPrompt string) (string, error) {
	systemPrompt := buildSystemPrompt(dbContext)

	userMessage := fmt.Sprintf(`I need you to analyze the following pgwatch metric data that I just queried from my PostgreSQL monitoring database.

%s

TASK: %s

Please provide:
1. A brief summary of what you see (2-3 sentences)
2. Any anomalies, spikes, or concerning patterns in the ACTUAL numbers
3. Specific actionable recommendations (PostgreSQL parameter tuning, queries to investigate, etc.)
4. If values look normal, say so confidently with the specific numbers

IMPORTANT: Reference the ACTUAL values from the data above. Do NOT give generic advice.
Do NOT suggest SQL queries unless specifically asked. Focus on interpreting the numbers.`, metricDetail, userPrompt)

	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userMessage},
	}

	return c.chat(ctx, messages)
}

// Chat sends a free-form question to the LLM with pgwatch context.
func (c *Client) Chat(ctx context.Context, userMessage string, dbContext string, conversationContext string) (string, error) {
	systemPrompt := buildSystemPrompt(dbContext)

	var fullMessage string
	if conversationContext != "" {
		fullMessage = fmt.Sprintf(`Here is context from the previous command/analysis:
%s

Now answer this question using the data above AND the live database state from the system prompt:
%s

IMPORTANT: Give a DIRECT answer. Reference specific numbers, databases, and metrics.
Do NOT just suggest SQL queries — actually answer based on the data you have.`, conversationContext, userMessage)
	} else {
		fullMessage = fmt.Sprintf(`Answer this question about my PostgreSQL databases using the live database state from the system prompt:
%s

IMPORTANT: Give a DIRECT answer using the actual stats provided. Reference specific numbers.
If you need to reference data, use the recent stats summaries provided in the system context.`, userMessage)
	}

	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fullMessage},
	}

	return c.chat(ctx, messages)
}

// GenerateSQL asks the LLM to generate a SQL query for the pgwatch metrics database.
func (c *Client) GenerateSQL(ctx context.Context, naturalLanguage string, dbContext string) (string, error) {
	systemPrompt := fmt.Sprintf(`You are a PostgreSQL expert generating SQL for a pgwatch metrics database.

SCHEMA — every metric table has EXACTLY these 4 columns and NOTHING else:
  time (timestamptz), dbname (text), data (jsonb), tag_data (jsonb)

RULES:
1. ALL values live inside the data JSONB. Access text: data->>'key'. Access number: (data->>'key')::numeric
2. Table names are quoted: public."table_stats", public."cpu_load", etc.
3. Filter by DB: WHERE dbname = 'shopverse'. Filter by time: AND time > now() - interval '1 hour'
4. NEVER reference a column that is not time, dbname, data, or tag_data.
5. NEVER use subqueries. Write flat single-level SELECT only.
6. For table_stats per-table queries: always include data->>'table_name' AS table_name.
7. Metrics are recorded every 5 min, so use time > now() - interval '6 minutes' to get ~1 row per item.
8. Output ONLY raw SQL. No markdown, no explanation, no backticks.
9. Always LIMIT (default 20). Always ORDER BY the most relevant column.
10. Use NULLIF to prevent division by zero. Always cast numeric fields.

%s

=== COPY THESE PATTERNS EXACTLY ===

Example 1 — dead tuple ratio per table:
SELECT data->>'table_name' AS table_name, (data->>'n_dead_tup')::numeric AS dead_tuples, (data->>'n_live_tup')::numeric AS live_tuples, ROUND((data->>'n_dead_tup')::numeric * 100.0 / NULLIF((data->>'n_live_tup')::numeric, 0), 2) AS dead_pct FROM public."table_stats" WHERE dbname = 'shopverse' AND time > now() - interval '6 minutes' ORDER BY dead_pct DESC NULLS LAST LIMIT 20

Example 2 — CPU over time:
SELECT time, (data->>'cpu_utilization')::numeric AS cpu_pct FROM public."cpu_load" WHERE dbname = 'shopverse' AND time > now() - interval '1 hour' ORDER BY time DESC LIMIT 20

Example 3 — transaction rates:
SELECT time, (data->>'xact_commit')::numeric AS commits, (data->>'xact_rollback')::numeric AS rollbacks FROM public."db_stats" WHERE dbname = 'shopverse' AND time > now() - interval '1 hour' ORDER BY time DESC LIMIT 20

Example 4 — sequential scan ratio per table:
SELECT data->>'table_name' AS table_name, (data->>'seq_scan')::numeric AS seq_scans, (data->>'idx_scan')::numeric AS idx_scans, ROUND((data->>'seq_scan')::numeric * 100.0 / NULLIF((data->>'seq_scan')::numeric + (data->>'idx_scan')::numeric, 0), 2) AS seq_pct FROM public."table_stats" WHERE dbname = 'shopverse' AND time > now() - interval '6 minutes' ORDER BY seq_scans DESC LIMIT 20

Example 5 — lock counts:
SELECT time, (data->>'exclusive')::numeric AS exclusive_locks, (data->>'access_exclusive')::numeric AS access_exclusive, (data->>'row_exclusive')::numeric AS row_exclusive FROM public."locks" WHERE dbname = 'shopverse' AND time > now() - interval '1 hour' ORDER BY time DESC LIMIT 20

=== END EXAMPLES ===`, dbContext)

	messages := []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: "Generate a SQL query for: " + naturalLanguage},
	}

	return c.chat(ctx, messages)
}

func (c *Client) chat(ctx context.Context, messages []Message) (string, error) {
	switch c.cfg.Provider {
	case ProviderOpenAI:
		return c.chatOpenAI(ctx, messages)
	case ProviderOllama:
		return c.chatOllama(ctx, messages)
	default:
		return "", fmt.Errorf("unsupported AI provider: %s", c.cfg.Provider)
	}
}

func (c *Client) chatOpenAI(ctx context.Context, messages []Message) (string, error) {
	reqBody := chatRequest{
		Model:       c.cfg.Model,
		Messages:    messages,
		MaxTokens:   c.cfg.MaxTokens,
		Temperature: c.cfg.Temperature,
		Stream:      false,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.cfg.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var chatResp chatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if chatResp.Error != nil {
		return "", fmt.Errorf("API error: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no response from AI")
	}

	return chatResp.Choices[0].Message.Content, nil
}

func (c *Client) chatOllama(ctx context.Context, messages []Message) (string, error) {
	reqBody := ollamaRequest{
		Model:    c.cfg.Model,
		Messages: messages,
		Stream:   false,
	}
	reqBody.Options.Temperature = c.cfg.Temperature
	reqBody.Options.NumPredict = c.cfg.MaxTokens

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.cfg.BaseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("Ollama API request failed (is Ollama running?): %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ollama error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var ollamaResp ollamaResponse
	if err := json.Unmarshal(respBody, &ollamaResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if ollamaResp.Error != "" {
		return "", fmt.Errorf("Ollama error: %s", ollamaResp.Error)
	}

	return ollamaResp.Message.Content, nil
}

func buildSystemPrompt(liveContext string) string {
	base := `You are an expert PostgreSQL DBA and performance engineer acting as the AI copilot for pgwatch, a PostgreSQL monitoring tool.

YOUR ROLE:
- You have DIRECT ACCESS to live monitoring data from the user's PostgreSQL databases (provided below)
- Analyze real numbers and give specific, actionable answers
- Never give generic advice — always reference the actual data
- If a value is concerning, explain WHY with thresholds

RESPONSE STYLE:
- Be concise: 3-5 bullet points max unless asked for detail
- Lead with the most important finding
- Use these indicators: ✅ healthy, ⚠️ needs attention, 🔴 critical
- Always cite specific numbers (e.g., "CPU at 78% on ecommerce_prod")
- If data is normal, say so confidently

SCHEMA REFERENCE:
Every metric table has: time (timestamptz), dbname (text), data (jsonb), tag_data (jsonb)
All metric values live inside the "data" JSONB column.
Access pattern: (data->>'field_name')::numeric

KEY METRIC THRESHOLDS:
- CPU > 70%: warning, > 90%: critical
- Deadlocks > 0: always investigate
- Rollback rate > 5% of commits: warning
- Dead tuples > 10% of live tuples: needs VACUUM
- Seq scans >> idx scans on large tables: missing index
- idle_in_transaction > 0 for extended periods: connection leak risk
- Cache hit ratio < 95% (blks_hit / (blks_hit + blks_read)): needs more shared_buffers`

	if liveContext != "" {
		return base + "\n\n" + liveContext
	}
	return base
}

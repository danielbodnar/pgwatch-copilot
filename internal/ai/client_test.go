package ai

import (
	"os"
	"testing"
)

func TestDefaultOpenAIConfig(t *testing.T) {
	cfg := DefaultOpenAIConfig()
	if cfg.Provider != ProviderOpenAI {
		t.Errorf("expected OpenAI provider, got %s", cfg.Provider)
	}
	if cfg.Model != "gpt-4o-mini" {
		t.Errorf("expected gpt-4o-mini model, got %s", cfg.Model)
	}
	if cfg.BaseURL != "https://api.openai.com/v1" {
		t.Errorf("unexpected base URL: %s", cfg.BaseURL)
	}
}

func TestDefaultOllamaConfig(t *testing.T) {
	cfg := DefaultOllamaConfig()
	if cfg.Provider != ProviderOllama {
		t.Errorf("expected Ollama provider, got %s", cfg.Provider)
	}
	if cfg.BaseURL != "http://localhost:11434" {
		t.Errorf("unexpected base URL: %s", cfg.BaseURL)
	}
}

func TestClientIsConfigured(t *testing.T) {
	// OpenAI without key
	client := NewClient(&Config{Provider: ProviderOpenAI, APIKey: ""})
	if client.IsConfigured() {
		t.Error("OpenAI client without API key should not be configured")
	}

	// OpenAI with key
	client = NewClient(&Config{Provider: ProviderOpenAI, APIKey: "sk-test"})
	if !client.IsConfigured() {
		t.Error("OpenAI client with API key should be configured")
	}

	// Ollama with URL
	client = NewClient(&Config{Provider: ProviderOllama, BaseURL: "http://localhost:11434"})
	if !client.IsConfigured() {
		t.Error("Ollama client with base URL should be configured")
	}

	// Unknown provider
	client = NewClient(&Config{Provider: "unknown"})
	if client.IsConfigured() {
		t.Error("unknown provider should not be configured")
	}
}

func TestBuildSystemPrompt(t *testing.T) {
	prompt := buildSystemPrompt("")
	if prompt == "" {
		t.Error("system prompt should not be empty")
	}
	if len(prompt) < 100 {
		t.Error("system prompt seems too short")
	}

	// With context
	promptWithCtx := buildSystemPrompt("=== LIVE DATABASE STATE ===\nDatabases: test_db")
	if len(promptWithCtx) <= len(prompt) {
		t.Error("prompt with context should be longer than without")
	}
}

func TestOpenAIConfigFromEnv(t *testing.T) {
	// Set and unset env var for testing
	original := os.Getenv("OPENAI_API_KEY")
	defer os.Setenv("OPENAI_API_KEY", original)

	os.Setenv("OPENAI_API_KEY", "sk-test-key")
	cfg := DefaultOpenAIConfig()
	if cfg.APIKey != "sk-test-key" {
		t.Errorf("expected API key from env, got %s", cfg.APIKey)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewMiMoClient(t *testing.T) {
	cfg := MiMoConfig{
		BaseURL: "http://localhost:9999",
		APIKey:  "test-key",
		Model:   "MiMo-7B-RL",
		Timeout: 30 * time.Second,
	}
	client := NewMiMoClient(cfg)
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.cfg.Model != "MiMo-7B-RL" {
		t.Errorf("expected model MiMo-7B-RL, got %s", client.cfg.Model)
	}
}

func TestMiMoChat_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}
		var req chatRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Model != "MiMo-7B-RL" {
			t.Errorf("unexpected model: %s", req.Model)
		}
		resp := chatResponse{
			Choices: []struct {
				Message chatMessage `json:"message"`
			}{{Message: chatMessage{Role: "assistant", Content: `{"output":"test output","summary":"test summary","need_more_context":false}`}}},
			Usage: &struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
				TotalTokens      int `json:"total_tokens"`
			}{PromptTokens: 100, CompletionTokens: 50, TotalTokens: 150},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewMiMoClient(MiMoConfig{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Model:   "MiMo-7B-RL",
		Timeout: 10 * time.Second,
	})

	content, tokens, err := client.Chat([]chatMessage{
		{Role: "user", Content: "hello"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens != 150 {
		t.Errorf("expected 150 tokens, got %d", tokens)
	}
	if content == "" {
		t.Error("expected non-empty content")
	}
}

func TestMiMoChat_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":{"message":"invalid api key","type":"auth_error"}}`))
	}))
	defer server.Close()

	client := NewMiMoClient(MiMoConfig{
		BaseURL: server.URL,
		APIKey:  "bad-key",
		Model:   "MiMo-7B-RL",
		Timeout: 10 * time.Second,
	})

	_, _, err := client.Chat([]chatMessage{
		{Role: "user", Content: "hello"},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMiMoChat_EmptyChoices(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(chatResponse{Choices: nil})
	}))
	defer server.Close()

	client := NewMiMoClient(MiMoConfig{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Model:   "MiMo-7B-RL",
		Timeout: 10 * time.Second,
	})

	_, _, err := client.Chat([]chatMessage{
		{Role: "user", Content: "hello"},
	})
	if err == nil {
		t.Fatal("expected error for empty choices")
	}
}

func TestMiMoChatStream_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Stream bool `json:"stream"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if !req.Stream {
			t.Error("expected stream=true")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"Hello"}}]}`)
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":" World"}}]}`)
		fmt.Fprintln(w, `data: [DONE]`)
	}))
	defer server.Close()

	client := NewMiMoClient(MiMoConfig{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Model:   "MiMo-7B-RL",
		Timeout: 10 * time.Second,
	})

	var chunks []string
	content, _, err := client.ChatStream([]chatMessage{
		{Role: "user", Content: "hello"},
	}, func(s string) { chunks = append(chunks, s) })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if content != "Hello World" {
		t.Errorf("expected 'Hello World', got '%s'", content)
	}
	if len(chunks) != 2 {
		t.Errorf("expected 2 chunks, got %d", len(chunks))
	}
}

func TestMaskKey(t *testing.T) {
	tests := []struct {
		key  string
		want string
	}{
		{"", "***"},
		{"abc", "***"},
		{"abcdefgh", "***"},
		{"abcdefghi", "abcd...fghi"},
		{"sk-1234567890abcdef", "sk-1...cdef"},
	}
	for _, tt := range tests {
		got := maskKey(tt.key)
		if got != tt.want {
			t.Errorf("maskKey(%q) = %q, want %q", tt.key, got, tt.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	if truncate("short", 10) != "short" {
		t.Error("short string should not be truncated")
	}
	if truncate("hello world", 5) != "hello..." {
		t.Errorf("expected 'hello...', got '%s'", truncate("hello world", 5))
	}
}

func TestLoadMiMoConfig_Defaults(t *testing.T) {
	cfg := LoadMiMoConfig()
	if cfg.Model != "MiMo-7B-RL" {
		t.Errorf("default model should be MiMo-7B-RL, got %s", cfg.Model)
	}
	if cfg.Timeout != 120*time.Second {
		t.Errorf("default timeout should be 120s, got %v", cfg.Timeout)
	}
}

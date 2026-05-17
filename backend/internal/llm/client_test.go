package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProviderConnectivityUsesDirectProviderConfig(t *testing.T) {
	var gotAuthorization string
	var gotModel string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		gotAuthorization = r.Header.Get("Authorization")
		var req ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		gotModel = req.Model
		_ = json.NewEncoder(w).Encode(ChatResponse{
			Choices: []struct {
				Message Message `json:"message"`
			}{
				{Message: Message{Role: "assistant", Content: "ok"}},
			},
			Usage: TokenUsage{TotalTokens: 3},
		})
	}))
	defer server.Close()

	client := New(5, "remote", "http://127.0.0.1:1", "gateway-key", 5)
	if err := client.Test(context.Background(), server.URL, "/v1/chat/completions", "provider-key", "direct-model"); err != nil {
		t.Fatalf("Test returned error: %v", err)
	}

	if gotAuthorization != "Bearer provider-key" {
		t.Fatalf("authorization header = %q, want provider API key", gotAuthorization)
	}
	if gotModel != "direct-model" {
		t.Fatalf("model = %q, want direct provider model", gotModel)
	}
}

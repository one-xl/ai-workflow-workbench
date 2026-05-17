package modelplunger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DTOs
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatOptions struct {
	Temperature    float64 `json:"temperature"`
	MaxTokens      int     `json:"max_tokens"`
	JSONMode       bool    `json:"json_mode"`
	TimeoutSeconds int     `json:"timeout_seconds"`
	Stream         bool    `json:"stream"`
	ResponseFormat string  `json:"response_format,omitempty"`
}

type TokenUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type StandardError struct {
	Type      string `json:"type"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	Diagnosis string `json:"diagnosis"`
	Retryable bool   `json:"retryable"`
}

type ModelPlungerChatRequest struct {
	ProviderID  string         `json:"provider_id,omitempty"`
	ModelItemID string         `json:"model_item_id,omitempty"`
	Model       string         `json:"model,omitempty"`
	Messages    []ChatMessage  `json:"messages"`
	Options     ChatOptions    `json:"options"`
	Metadata    map[string]any `json:"metadata"`
}

type ModelPlungerChatResponse struct {
	Content           string         `json:"content"`
	ProviderID        string         `json:"provider_id"`
	ModelItemID       string         `json:"model_item_id"`
	Model             string         `json:"model"`
	Usage             TokenUsage     `json:"usage"`
	LatencyMS         int64          `json:"latency_ms"`
	FinishReason      string         `json:"finish_reason"`
	RawResponse       any            `json:"raw_response"`
	StandardizedError *StandardError `json:"standardized_error"`
	Diagnosis         string         `json:"diagnosis"`
	Metadata          map[string]any `json:"metadata"`
}

type ModelSelectRequest struct {
	RequiredCapabilities []string       `json:"required_capabilities"`
	PreferredProviderID  string         `json:"preferred_provider_id,omitempty"`
	PreferredModelItemID string         `json:"preferred_model_item_id,omitempty"`
	PrivacyMode          bool           `json:"privacy_mode"`
	Caller               string         `json:"caller"`
	Metadata             map[string]any `json:"metadata"`
}

type ModelSelectResponse struct {
	ProviderID     string   `json:"provider_id"`
	ModelItemID    string   `json:"model_item_id"`
	Model          string   `json:"model"`
	Reason         string   `json:"reason"`
	CapabilityTags []string `json:"capability_tags"`
	FallbackUsed   bool     `json:"fallback_used"`
}

type APIResponse struct {
	Code    int             `json:"code"`
	Data    json.RawMessage `json:"data"`
	Message string          `json:"message"`
}

type ModelPlungerClient struct {
	BaseURL    string
	APIKey     string
	Timeout    time.Duration
	HTTPClient *http.Client
}

func NewClient(baseURL, apiKey string, timeoutSeconds int) *ModelPlungerClient {
	return &ModelPlungerClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		Timeout: time.Duration(timeoutSeconds) * time.Second,
		HTTPClient: &http.Client{
			Timeout:   time.Duration(timeoutSeconds) * time.Second,
			Transport: directTransport(),
		},
	}
}

func directTransport() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return transport
}

func (c *ModelPlungerClient) do(ctx context.Context, method, path string, body any, result any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("X-Internal-Token", c.APIKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("request to model plunger failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("model plunger returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var apiResp APIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return fmt.Errorf("failed to parse model plunger response: %w", err)
	}

	if apiResp.Code != 200 && apiResp.Code != 0 {
		return fmt.Errorf("model plunger error (code %d): %s", apiResp.Code, apiResp.Message)
	}

	if result != nil && len(apiResp.Data) > 0 {
		if err := json.Unmarshal(apiResp.Data, result); err != nil {
			return fmt.Errorf("failed to unmarshal data: %w", err)
		}
	}

	return nil
}

func (c *ModelPlungerClient) Health(ctx context.Context) error {
	return c.do(ctx, http.MethodGet, "/health", nil, nil)
}

func (c *ModelPlungerClient) ListProviders(ctx context.Context) (any, error) {
	var providers any
	err := c.do(ctx, http.MethodGet, "/api/providers", nil, &providers)
	return providers, err
}

func (c *ModelPlungerClient) ListModels(ctx context.Context, providerID string) (any, error) {
	var models any
	err := c.do(ctx, http.MethodGet, fmt.Sprintf("/api/providers/%s/models", providerID), nil, &models)
	return models, err
}

func (c *ModelPlungerClient) TestProvider(ctx context.Context, providerID string, req any) (any, error) {
	var res any
	err := c.do(ctx, http.MethodPost, fmt.Sprintf("/api/providers/%s/test", providerID), req, &res)
	return res, err
}

func (c *ModelPlungerClient) SelectModelRaw(ctx context.Context, req any) (any, error) {
	var res any
	err := c.do(ctx, http.MethodPost, "/api/models/select", req, &res)
	return res, err
}

func (c *ModelPlungerClient) ChatCompletionRaw(ctx context.Context, req any) (any, error) {
	var res any
	err := c.do(ctx, http.MethodPost, "/api/chat/completions", req, &res)
	return res, err
}

func (c *ModelPlungerClient) SelectModel(ctx context.Context, req ModelSelectRequest) (ModelSelectResponse, error) {
	var res ModelSelectResponse
	err := c.do(ctx, http.MethodPost, "/api/models/select", req, &res)
	return res, err
}

func (c *ModelPlungerClient) ChatCompletion(ctx context.Context, req ModelPlungerChatRequest) (ModelPlungerChatResponse, error) {
	var res ModelPlungerChatResponse
	err := c.do(ctx, http.MethodPost, "/api/chat/completions", req, &res)
	return res, err
}

func (c *ModelPlungerClient) GenerateConfig(ctx context.Context, req any) (any, error) {
	var res any
	err := c.do(ctx, http.MethodPost, "/api/config/generate", req, &res)
	return res, err
}

func (c *ModelPlungerClient) ListModelCallLogs(ctx context.Context, query url.Values) (any, error) {
	var logs any
	path := "/api/model-call-logs"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	err := c.do(ctx, http.MethodGet, path, nil, &logs)
	return logs, err
}

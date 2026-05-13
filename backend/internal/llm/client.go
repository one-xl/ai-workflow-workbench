package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
}

type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type ChatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Usage TokenUsage `json:"usage"`
}

type Client struct {
	HTTPClient *http.Client
}

func New(timeoutSeconds int) *Client {
	return &Client{HTTPClient: &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second}}
}

func (c *Client) Chat(ctx context.Context, baseURL, endpointPath, apiKey, model string, messages []Message) (string, TokenUsage, []byte, []byte, error) {
	reqBody := ChatRequest{Model: model, Messages: messages, Temperature: 0.7}
	payload, _ := json.Marshal(reqBody)
	url := strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(endpointPath, "/")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", TokenUsage{}, payload, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", TokenUsage{}, payload, nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", TokenUsage{}, payload, body, fmt.Errorf("模型服务返回状态码 %d: %s", resp.StatusCode, string(body))
	}

	var parsed ChatResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", TokenUsage{}, payload, body, err
	}
	if len(parsed.Choices) == 0 {
		return "", parsed.Usage, payload, body, errors.New("模型响应中没有 choices")
	}
	return parsed.Choices[0].Message.Content, parsed.Usage, payload, body, nil
}

func (c *Client) Test(ctx context.Context, baseURL, endpointPath, apiKey, model string) error {
	_, _, _, _, err := c.Chat(ctx, baseURL, endpointPath, apiKey, model, []Message{
		{Role: "system", Content: "You are a connection test assistant."},
		{Role: "user", Content: "Reply with ok."},
	})
	return err
}

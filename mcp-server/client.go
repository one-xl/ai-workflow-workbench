package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type WorkbenchClient struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func NewWorkbenchClient(baseURL, token string, timeout time.Duration) *WorkbenchClient {
	return &WorkbenchClient{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		Token:      token,
		HTTPClient: &http.Client{Timeout: timeout},
	}
}

func (c *WorkbenchClient) GetWorkflowState(workflowID string) (json.RawMessage, error) {
	return c.get(fmt.Sprintf("/api/external/workflows/%s/state", workflowID))
}

func (c *WorkbenchClient) ListWorkflowNodes(workflowID string) (json.RawMessage, error) {
	return c.get(fmt.Sprintf("/api/external/workflows/%s/nodes", workflowID))
}

func (c *WorkbenchClient) RequestContext(workflowID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/context/request", workflowID), params)
}

func (c *WorkbenchClient) WriteNodeOutput(workflowID, nodeID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/nodes/%s/output", workflowID, nodeID), params)
}

func (c *WorkbenchClient) ReportEvent(workflowID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/events", workflowID), params)
}

func (c *WorkbenchClient) PackageDelivery(workflowID string) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/delivery/package", workflowID), map[string]string{})
}

func (c *WorkbenchClient) GetNodeDetail(workflowID, nodeID string) (json.RawMessage, error) {
	return c.get(fmt.Sprintf("/api/external/workflows/%s/nodes/%s", workflowID, nodeID))
}

func (c *WorkbenchClient) SuggestNextAction(workflowID string) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/suggest-next-action", workflowID), map[string]string{})
}

func (c *WorkbenchClient) RunQualityGate(workflowID string) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/quality-gate/run", workflowID), map[string]string{})
}

func (c *WorkbenchClient) GetQualityGate(workflowID string) (json.RawMessage, error) {
	return c.get(fmt.Sprintf("/api/external/workflows/%s/quality-gate/latest", workflowID))
}

func (c *WorkbenchClient) GetQualityGateIssues(workflowID string) (json.RawMessage, error) {
	return c.get(fmt.Sprintf("/api/external/workflows/%s/quality-gate/issues", workflowID))
}

func (c *WorkbenchClient) RollbackNodeOutput(workflowID, nodeID, versionID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/nodes/%s/output-versions/%s/rollback", workflowID, nodeID, versionID), params)
}

func (c *WorkbenchClient) RollbackArtifact(workflowID, artifactID, versionID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/artifacts/%s/versions/%s/rollback", workflowID, artifactID, versionID), params)
}

func (c *WorkbenchClient) GetDeliveryArtifacts(workflowID string) (json.RawMessage, error) {
	return c.get(fmt.Sprintf("/api/external/workflows/%s/artifacts", workflowID))
}

func (c *WorkbenchClient) RunContractCheck(workflowID string) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/contract-check", workflowID), map[string]string{})
}

func (c *WorkbenchClient) WorkflowEntry(params map[string]interface{}) (json.RawMessage, error) {
	return c.post("/api/external/workflow-entry", params)
}

func (c *WorkbenchClient) CreateWorkflowFromPrompt(params map[string]interface{}) (json.RawMessage, error) {
	return c.post("/api/external/workflows/create-from-prompt", params)
}

func (c *WorkbenchClient) CreateCustomWorkflow(params map[string]interface{}) (json.RawMessage, error) {
	return c.post("/api/external/workflows/create-custom", params)
}

func (c *WorkbenchClient) AttachAgent(workflowID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/attach-agent", workflowID), params)
}

func (c *WorkbenchClient) TelemetryProgress(workflowID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/telemetry/progress", workflowID), params)
}

func (c *WorkbenchClient) TelemetryComplete(workflowID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/external/workflows/%s/telemetry/complete", workflowID), params)
}

func (c *WorkbenchClient) GenerateAgentPrompt(workflowID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/workflows/%s/external-agent/connect-prompt", workflowID), params)
}

func (c *WorkbenchClient) CreateConnectionCode(workflowID string, params map[string]interface{}) (json.RawMessage, error) {
	return c.post(fmt.Sprintf("/api/workflows/%s/external-agent/connection-code", workflowID), params)
}

func (c *WorkbenchClient) ExchangeConnectionCode(params map[string]interface{}) (json.RawMessage, error) {
	return c.post("/api/external/agent-connections/exchange", params)
}

func (c *WorkbenchClient) GetEdge(workflowID, edgeID string) (json.RawMessage, error) {
	return c.get(fmt.Sprintf("/api/external/workflows/%s/edges/%s", workflowID, edgeID))
}

func (c *WorkbenchClient) Do(method, path string, payload interface{}) (json.RawMessage, error) {
	return c.do(method, path, payload)
}

func (c *WorkbenchClient) get(path string) (json.RawMessage, error) {
	return c.do("GET", path, nil)
}

func (c *WorkbenchClient) post(path string, payload interface{}) (json.RawMessage, error) {
	return c.do("POST", path, payload)
}

func (c *WorkbenchClient) do(method, path string, payload interface{}) (json.RawMessage, error) {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal payload: %w", err)
		}
		body = bytes.NewReader(raw)
	}
	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("workbench request failed: %w", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return data, fmt.Errorf("workbench API error (HTTP %d): %s", resp.StatusCode, truncate(string(data), 500))
	}
	return data, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func prettyJSON(data json.RawMessage) string {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return string(data)
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return string(data)
	}
	return string(out)
}

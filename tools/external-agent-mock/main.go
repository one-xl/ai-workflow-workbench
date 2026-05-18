package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type config struct {
	baseURL    string
	workflowID uint
	token      string
	nodeID     uint
	traceID    string
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	cfg, fs := commonFlags(cmd)

	switch cmd {
	case "state":
		fs.Parse(os.Args[2:])
		callAPI(cfg, "GET", fmt.Sprintf("/api/external/workflows/%d/state", cfg.workflowID), nil)
	case "nodes":
		fs.Parse(os.Args[2:])
		callAPI(cfg, "GET", fmt.Sprintf("/api/external/workflows/%d/nodes", cfg.workflowID), nil)
	case "request-context":
		requestType := fs.String("request-type", "need_api_contract", "context request type")
		targetLevel := fs.Int("target-level", 2, "progressive disclosure target level")
		targetModule := fs.String("target-module", "workflow", "target module")
		targetKey := fs.String("target-key", "", "target context key")
		reason := fs.String("reason", "external-agent-mock needs context", "request reason")
		fs.Parse(os.Args[2:])
		body := map[string]interface{}{
			"node_id": cfg.nodeID, "request_type": *requestType, "target_level": *targetLevel,
			"target_module": *targetModule, "target_key": *targetKey, "reason": *reason,
			"external_trace_id": cfg.traceID,
		}
		callAPI(cfg, "POST", fmt.Sprintf("/api/external/workflows/%d/context/request", cfg.workflowID), body)
	case "event":
		eventType := fs.String("event-type", "external_progress", "event type")
		message := fs.String("message", "external-agent-mock progress", "event message")
		progress := fs.Int("progress", 50, "event progress 0-100")
		fs.Parse(os.Args[2:])
		body := map[string]interface{}{
			"event_type": *eventType, "node_id": optionalNodeID(cfg.nodeID), "message": *message,
			"progress": *progress, "external_trace_id": cfg.traceID,
		}
		callAPI(cfg, "POST", fmt.Sprintf("/api/external/workflows/%d/events", cfg.workflowID), body)
	case "write-output":
		output := fs.String("output", "external-agent-mock generated output", "node output")
		outputFile := fs.String("output-file", "", "read node output from file")
		summary := fs.String("summary", "", "output summary")
		generatedBy := fs.String("generated-by", "external-agent-mock", "generated_by")
		executorType := fs.String("executor-type", "external_agent", "executor_type")
		artifactType := fs.String("artifact-type", "", "optional artifact type")
		artifactTitle := fs.String("artifact-title", "mock-artifact", "optional artifact title")
		artifactText := fs.String("artifact-text", "", "optional artifact content")
		artifactFile := fs.String("artifact-file", "", "read optional artifact content from file")
		fs.Parse(os.Args[2:])
		out := *output
		if *outputFile != "" {
			out = mustReadFile(*outputFile)
		}
		artifacts := []map[string]string{}
		if *artifactType != "" {
			content := *artifactText
			if *artifactFile != "" {
				content = mustReadFile(*artifactFile)
			}
			artifacts = append(artifacts, map[string]string{
				"artifact_type": *artifactType,
				"title":         *artifactTitle,
				"content_text":  content,
				"format":        "plain",
			})
		}
		body := map[string]interface{}{
			"output": out, "output_summary": *summary, "generated_by": *generatedBy,
			"executor_type": *executorType, "executor_source": "external_tool",
			"external_executor_name": "external-agent-mock", "external_trace_id": cfg.traceID,
			"artifacts": artifacts,
		}
		callAPI(cfg, "POST", fmt.Sprintf("/api/external/workflows/%d/nodes/%d/output", cfg.workflowID, cfg.nodeID), body)
	case "package-delivery":
		fs.Parse(os.Args[2:])
		callAPI(cfg, "POST", fmt.Sprintf("/api/external/workflows/%d/delivery/package", cfg.workflowID), map[string]string{
			"external_trace_id": cfg.traceID,
		})
	case "run":
		provider := fs.String("provider", "mock", "execution provider: mock or mimo")
		maxRetries := fs.Int("max-retries", 2, "max retries for need_more_context (mimo mode)")
		fs.Parse(os.Args[2:])
		if *provider != "mock" && *provider != "mimo" {
			fatal("provider must be 'mock' or 'mimo'")
		}
		mimoCfg := LoadMiMoConfig()
		if *provider == "mimo" && mimoCfg.APIKey == "" {
			fatal("MIMO_API_KEY environment variable is required for mimo provider")
		}
		Run(RunnerConfig{
			BaseURL:    cfg.baseURL,
			WorkflowID: cfg.workflowID,
			Token:      cfg.token,
			NodeID:     cfg.nodeID,
			TraceID:    cfg.traceID,
			Provider:   *provider,
			MaxRetries: *maxRetries,
		}, mimoCfg)
	case "telemetry-demo":
		prompt := fs.String("prompt", "帮我做一个个人订阅管理系统", "user prompt for workflow creation")
		agentName := fs.String("agent-name", "MiMo", "agent name")
		fs.Parse(os.Args[2:])
		runTelemetryDemo(cfg, *prompt, *agentName)
	default:
		usage()
		os.Exit(2)
	}
}

func commonFlags(cmd string) (*config, *flag.FlagSet) {
	cfg := &config{}
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	fs.StringVar(&cfg.baseURL, "base-url", envOr("WORKBENCH_BASE_URL", "http://localhost:8080"), "Workbench base URL")
	fs.UintVar(&cfg.workflowID, "workflow-id", uintEnv("WORKBENCH_WORKFLOW_ID"), "workflow id")
	fs.StringVar(&cfg.token, "token", os.Getenv("WORKBENCH_EXTERNAL_TOKEN"), "external control token")
	fs.UintVar(&cfg.nodeID, "node-id", uintEnv("WORKBENCH_NODE_ID"), "node id")
	fs.StringVar(&cfg.traceID, "trace-id", envOr("WORKBENCH_TRACE_ID", fmt.Sprintf("external-agent-mock-%d", time.Now().Unix())), "external trace id")
	return cfg, fs
}

func callAPI(cfg *config, method, path string, payload interface{}) {
	if cfg.workflowID == 0 {
		fatal("workflow-id is required")
	}
	if cfg.token == "" {
		fatal("token is required")
	}
	url := strings.TrimRight(cfg.baseURL, "/") + path
	data, err := httpRequest(method, url, payload, cfg.token)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		if len(data) > 0 {
			fmt.Fprintf(os.Stderr, "Response: %s\n", prettyPrint(data))
		}
		os.Exit(1)
	}
	fmt.Printf("HTTP 200\n%s\n", prettyPrint(data))
}

func optionalNodeID(id uint) interface{} {
	if id == 0 {
		return nil
	}
	return id
}

func mustReadFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fatal(err.Error())
	}
	return string(data)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func uintEnv(key string) uint {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return 0
	}
	n, _ := strconv.ParseUint(v, 10, 64)
	return uint(n)
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "external-agent-mock:", msg)
	os.Exit(1)
}

func runTelemetryDemo(cfg *config, prompt, agentName string) {
	fmt.Println("=== Telemetry Demo ===")
	fmt.Printf("Prompt: %s\n", prompt)
	fmt.Printf("Agent: %s\n\n", agentName)

	// Step 1: workflow_entry
	fmt.Println("[1/5] workflow_entry...")
	entryBody := map[string]interface{}{
		"user_prompt": prompt,
		"agent_name":  agentName,
		"agent_source": "cli",
	}
	entryData, err := httpRequest("POST", cfg.baseURL+"/api/external/workflow-entry", entryBody, "")
	if err != nil {
		fatal(fmt.Sprintf("workflow_entry failed: %v", err))
	}
	fmt.Printf("  %s\n\n", compactJSON(entryData))

	// Step 2: create_workflow_from_prompt
	fmt.Println("[2/5] create_workflow_from_prompt...")
	createBody := map[string]interface{}{
		"user_prompt":  prompt,
		"agent_name":   agentName,
		"agent_source": "cli",
	}
	createData, err := httpRequest("POST", cfg.baseURL+"/api/external/workflows/create-from-prompt", createBody, "")
	if err != nil {
		fatal(fmt.Sprintf("create_workflow_from_prompt failed: %v", err))
	}
	fmt.Printf("  %s\n\n", compactJSON(createData))

	// Extract workflow_id and token from response
	var createResp struct {
		Code int `json:"code"`
		Data struct {
			Workflow struct {
				WorkflowID uint   `json:"workflow_id"`
				WebURL     string `json:"web_url"`
			} `json:"workflow"`
			Token string `json:"token"`
		} `json:"data"`
	}
	json.Unmarshal(createData, &createResp)
	wfID := createResp.Data.Workflow.WorkflowID
	token := createResp.Data.Token
	webURL := createResp.Data.Workflow.WebURL

	if wfID == 0 || token == "" {
		fatal("failed to extract workflow_id or token from response")
	}
	fmt.Printf("  Workflow ID: %d\n", wfID)
	fmt.Printf("  Token: %s...\n\n", token[:min(8, len(token))])

	// Step 3: Get nodes
	fmt.Println("[3/5] Reading nodes...")
	nodesData, err := httpRequest("GET", fmt.Sprintf("%s/api/external/workflows/%d/nodes", cfg.baseURL, wfID), nil, token)
	if err != nil {
		fatal(fmt.Sprintf("list nodes failed: %v", err))
	}

	var nodesResp struct {
		Code int `json:"code"`
		Data struct {
			Nodes []struct {
				ID       uint   `json:"id"`
				Title    string `json:"title"`
				NodeType string `json:"node_type"`
				Status   string `json:"status"`
			} `json:"nodes"`
		} `json:"data"`
	}
	json.Unmarshal(nodesData, &nodesResp)
	nodes := nodesResp.Data.Nodes
	fmt.Printf("  Found %d nodes\n", len(nodes))
	for _, n := range nodes {
		fmt.Printf("    [%d] %s (%s) - %s\n", n.ID, n.Title, n.NodeType, n.Status)
	}
	fmt.Println()

	// Step 4: report_progress (4 stages)
	fmt.Println("[4/5] Reporting progress...")
	progressStages := []struct {
		nodeIdx  int
		progress int
		message  string
	}{
		{0, 20, "正在分析需求"},
		{1, 40, "正在设计架构"},
		{4, 70, "正在生成后端代码"},
		{7, 90, "正在打包交付"},
	}
	for _, stage := range progressStages {
		if stage.nodeIdx >= len(nodes) {
			continue
		}
		node := nodes[stage.nodeIdx]
		progressBody := map[string]interface{}{
			"node_id":       node.ID,
			"status":        "running",
			"progress":      stage.progress,
			"message":       stage.message,
			"agent_name":    agentName,
			"executor_type": "external_mimo",
		}
		_, err := httpRequest("POST", fmt.Sprintf("%s/api/external/workflows/%d/telemetry/progress", cfg.baseURL, wfID), progressBody, token)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Warning: progress failed for node %d: %v\n", node.ID, err)
		} else {
			fmt.Printf("  [%d] %s: %d%% - %s\n", node.ID, node.Title, stage.progress, stage.message)
		}
		time.Sleep(300 * time.Millisecond)
	}
	fmt.Println()

	// Step 5: complete_node (first code_generation node)
	fmt.Println("[5/5] complete_node...")
	codeNodeIdx := -1
	for i, n := range nodes {
		if n.NodeType == "code_generation" {
			codeNodeIdx = i
			break
		}
	}
	if codeNodeIdx >= 0 {
		node := nodes[codeNodeIdx]
		completeBody := map[string]interface{}{
			"node_id":        node.ID,
			"status":         "completed",
			"output_summary": fmt.Sprintf("%s 完成，已生成完整代码", node.Title),
			"workspace": map[string]interface{}{
				"mode": "local_folder",
				"path": "/tmp/telemetry-demo-project",
			},
			"delivery": map[string]interface{}{
				"open_mode": "open_folder",
			},
			"artifacts": []map[string]string{
				{
					"artifact_type": "code_file",
					"title":         "main.go",
					"content_text":  "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, Telemetry Demo!\")\n}",
					"format":        "go",
				},
				{
					"artifact_type": "code_file",
					"title":         "README.md",
					"content_text":  "# Telemetry Demo Project\n\nGenerated by external-agent-mock telemetry-demo.",
					"format":        "markdown",
				},
			},
			"agent_name":    agentName,
			"executor_type": "external_mimo",
		}
		compData, err := httpRequest("POST", fmt.Sprintf("%s/api/external/workflows/%d/telemetry/complete", cfg.baseURL, wfID), completeBody, token)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  Warning: complete failed: %v\n", err)
		} else {
			fmt.Printf("  [%d] %s completed\n", node.ID, node.Title)
			fmt.Printf("  %s\n", compactJSON(compData))
		}
	} else {
		fmt.Println("  Skipped: no code_generation node found")
	}

	fmt.Println()
	fmt.Println("=== Demo Complete ===")
	fmt.Printf("Open Status Overview: %s\n", webURL)
	fmt.Printf("Open Full Canvas:     %s/workflows/%d?view=full_canvas\n", cfg.baseURL, wfID)
}

func compactJSON(data []byte) string {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		s := string(data)
		if len(s) > 200 {
			return s[:200] + "..."
		}
		return s
	}
	out, err := json.Marshal(v)
	if err != nil {
		return string(data)
	}
	s := string(out)
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func usage() {
	fmt.Println(`external-agent-mock commands:
  state                 Read workflow state
  nodes                 Read workflow nodes
  request-context       Request progressive context
  event                 Report external event
  write-output          Write node output (with optional artifacts)
  package-delivery      Trigger delivery packaging
  run                   Full execution flow (mock or mimo provider)
  telemetry-demo        End-to-end telemetry demo (create workflow, report progress, complete node)

Common flags:
  -base-url http://localhost:8080
  -workflow-id 1
  -token <external_control_token>
  -node-id 12
  -trace-id mock-run-001

Run command flags:
  -provider mock|mimo   Execution provider (default: mock)
  -max-retries 2        Max context retries for mimo mode

Telemetry-demo flags:
  -prompt "需求描述"     User prompt (default: 帮我做一个个人订阅管理系统)
  -agent-name MiMo      Agent name (default: MiMo)

Environment variables for mimo provider:
  MIMO_BASE_URL          MiMo API base URL (default: https://api.siliconflow.cn/v1)
  MIMO_API_KEY           MiMo API key (required for mimo provider)
  MIMO_MODEL             MiMo model name (default: MiMo-7B-RL)
  MIMO_TIMEOUT_SECONDS   MiMo request timeout (default: 120)`)
}

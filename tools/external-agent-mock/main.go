package main

import (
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

func usage() {
	fmt.Println(`external-agent-mock commands:
  state                 Read workflow state
  nodes                 Read workflow nodes
  request-context       Request progressive context
  event                 Report external event
  write-output          Write node output (with optional artifacts)
  package-delivery      Trigger delivery packaging
  run                   Full execution flow (mock or mimo provider)

Common flags:
  -base-url http://localhost:8080
  -workflow-id 1
  -token <external_control_token>
  -node-id 12
  -trace-id mock-run-001

Run command flags:
  -provider mock|mimo   Execution provider (default: mock)
  -max-retries 2        Max context retries for mimo mode

Environment variables for mimo provider:
  MIMO_BASE_URL          MiMo API base URL (default: https://api.siliconflow.cn/v1)
  MIMO_API_KEY           MiMo API key (required for mimo provider)
  MIMO_MODEL             MiMo model name (default: MiMo-7B-RL)
  MIMO_TIMEOUT_SECONDS   MiMo request timeout (default: 120)`)
}

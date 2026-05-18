package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// --- Permission Templates ---

var permissionScopes = map[string][]string{
	"readonly": {
		"read_state", "read_nodes",
	},
	"telemetry_progress": {
		"read_state", "read_nodes", "write_output",
	},
	"telemetry_executor": {
		"read_state", "read_nodes", "write_output", "write_artifact", "trigger_delivery", "trigger_quality_gate",
	},
	"external_orchestrator": {
		"read_state", "read_nodes", "request_context", "run_node", "write_output", "write_artifact",
		"trigger_delivery", "trigger_quality_gate", "trigger_self_optimization",
	},
}

// --- Connect Prompt ---

type ConnectPromptRequest struct {
	AgentType          string `json:"agent_type"`
	AgentName          string `json:"agent_name"`
	AgentSource        string `json:"agent_source"`
	ExecutorType       string `json:"executor_type"`
	Mode               string `json:"mode"`
	PermissionTemplate string `json:"permission_template"`
	ExpiresInSeconds   int    `json:"expires_in_seconds"`
	GenConnectionCode  bool   `json:"generate_connection_code"`
}

type ConnectPromptResponse struct {
	WorkflowID       uint     `json:"workflow_id"`
	WebURL           string   `json:"web_url"`
	BackendURL       string   `json:"backend_url"`
	ExternalTokenOnce string  `json:"external_token_once"`
	ExpiresAt        string   `json:"expires_at"`
	Scopes           []string `json:"scopes"`
	AgentPrompt      string   `json:"agent_prompt"`
	ConnectionJSON   any      `json:"connection_json"`
	ConnectionCode   string   `json:"connection_code,omitempty"`
}

func (h *Handler) GenerateConnectPrompt(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	userID := userID(c)

	var workflow model.Workflow
	if err := h.Service.DB.Where("id = ? AND user_id = ?", workflowID, userID).First(&workflow).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	var req ConnectPromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "Invalid request")
		return
	}

	if req.Mode == "" {
		req.Mode = "telemetry"
	}
	if req.PermissionTemplate == "" {
		req.PermissionTemplate = "telemetry_executor"
	}
	if req.ExpiresInSeconds <= 0 {
		req.ExpiresInSeconds = 86400
	}
	if req.AgentName == "" {
		req.AgentName = req.AgentType
	}
	if req.AgentSource == "" {
		req.AgentSource = req.AgentType
	}
	if req.ExecutorType == "" {
		req.ExecutorType = "external_agent"
	}

	scopes, ok := permissionScopes[req.PermissionTemplate]
	if !ok {
		response.Error(c, 400, "Invalid permission_template")
		return
	}

	token, hash, expiresAt := entryGenerateExternalTokenWithTTL(time.Duration(req.ExpiresInSeconds) * time.Second)

	// Update workflow external control
	updates := map[string]interface{}{
		"external_control_token_hash": hash,
		"external_control_enabled":    true,
		"external_control_expires_at": expiresAt,
		"external_control_scopes":     strings.Join(scopes, ","),
		"external_control_read_only":  req.Mode == "readonly",
		"agent_control_style":         req.Mode,
		"external_orchestrator_name":  req.AgentName,
		"external_orchestrator_source": req.AgentSource,
		"updated_at":                  time.Now(),
	}
	h.Service.DB.Model(&workflow).Updates(updates)

	baseURL := fmt.Sprintf("http://localhost:%s", h.Service.Config.AppPort)
	webBaseURL := strings.Replace(baseURL, ":8080", ":5173", 1)
	if webBaseURL == baseURL {
		webBaseURL = baseURL
	}
	webURL := fmt.Sprintf("%s/workflows/%d?view=status_overview", webBaseURL, workflowID)

	prompt := buildAgentPrompt(req.Mode, workflow, token, baseURL, req.AgentName, req.AgentSource, req.ExecutorType)

	connJSON := map[string]interface{}{
		"backend_url":    baseURL,
		"workflow_id":    workflowID,
		"web_url":        webURL,
		"agent_name":     req.AgentName,
		"agent_source":   req.AgentSource,
		"executor_type":  req.ExecutorType,
		"mode":           req.Mode,
		"allowed_tools":  scopesToTools(scopes),
		"external_token": token,
	}

	// Write event
	saveExternalEventSimple(h, workflowID, nil, "external_agent_connect_prompt_generated",
		fmt.Sprintf("Generated connect prompt for %s (%s mode)", req.AgentName, req.Mode),
		"", req.AgentName, req.AgentSource, req.ExecutorType)

	resp := ConnectPromptResponse{
		WorkflowID:       workflowID,
		WebURL:           webURL,
		BackendURL:       baseURL,
		ExternalTokenOnce: token,
		ExpiresAt:        expiresAt.Format(time.RFC3339),
		Scopes:           scopes,
		AgentPrompt:      prompt,
		ConnectionJSON:   connJSON,
	}

	response.OK(c, resp)
}

// --- Connection Code ---

type ConnectionCodeRequest struct {
	AgentName          string `json:"agent_name"`
	AgentSource        string `json:"agent_source"`
	ExecutorType       string `json:"executor_type"`
	Mode               string `json:"mode"`
	PermissionTemplate string `json:"permission_template"`
	ExpiresInSeconds   int    `json:"expires_in_seconds"`
}

type ConnectionCodeResponse struct {
	ConnectionCode string `json:"connection_code"`
	ExpiresAt      string `json:"expires_at"`
	Message        string `json:"message"`
}

func (h *Handler) CreateConnectionCode(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	userID := userID(c)

	var workflow model.Workflow
	if err := h.Service.DB.Where("id = ? AND user_id = ?", workflowID, userID).First(&workflow).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	var req ConnectionCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "Invalid request")
		return
	}

	if req.Mode == "" {
		req.Mode = "telemetry"
	}
	if req.PermissionTemplate == "" {
		req.PermissionTemplate = "telemetry_executor"
	}
	if req.ExpiresInSeconds <= 0 {
		req.ExpiresInSeconds = 300
	}
	if req.AgentName == "" {
		req.AgentName = "External Agent"
	}

	_, ok := permissionScopes[req.PermissionTemplate]
	if !ok {
		response.Error(c, 400, "Invalid permission_template")
		return
	}

	code := generateConnectionCode()
	expiresAt := time.Now().Add(time.Duration(req.ExpiresInSeconds) * time.Second)

	conn := model.AgentConnection{
		WorkflowID:         workflowID,
		ConnectionCode:     code,
		AgentName:          req.AgentName,
		AgentSource:        req.AgentSource,
		ExecutorType:       req.ExecutorType,
		Mode:               req.Mode,
		PermissionTemplate: req.PermissionTemplate,
		ExpiresAt:          expiresAt,
	}
	h.Service.DB.Create(&conn)

	saveExternalEventSimple(h, workflowID, nil, "connection_code_created",
		fmt.Sprintf("Connection code created for %s", req.AgentName),
		"", req.AgentName, req.AgentSource, req.ExecutorType)

	response.OK(c, ConnectionCodeResponse{
		ConnectionCode: code,
		ExpiresAt:      expiresAt.Format(time.RFC3339),
		Message:        fmt.Sprintf("连接码 %d 秒内有效", req.ExpiresInSeconds),
	})
}

// --- Exchange Connection Code ---

type ExchangeRequest struct {
	ConnectionCode string `json:"connection_code" binding:"required"`
	AgentName      string `json:"agent_name"`
	AgentSource    string `json:"agent_source"`
}

type ExchangeResponse struct {
	WorkflowID        uint     `json:"workflow_id"`
	BackendURL        string   `json:"backend_url"`
	WebURL            string   `json:"web_url"`
	ExternalTokenOnce string   `json:"external_token_once"`
	AgentControlStyle string   `json:"agent_control_style"`
	AllowedTools      []string `json:"allowed_tools"`
	ExpiresAt         string   `json:"expires_at"`
}

func (h *Handler) ExchangeConnectionCode(c *gin.Context) {
	var req ExchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "connection_code is required")
		return
	}

	var conn model.AgentConnection
	if err := h.Service.DB.Where("connection_code = ?", req.ConnectionCode).First(&conn).Error; err != nil {
		response.Error(c, 404, "Invalid connection code")
		return
	}

	if conn.UsedAt != nil {
		response.Error(c, 400, "Connection code already used")
		return
	}
	if conn.RevokedAt != nil {
		response.Error(c, 400, "Connection code revoked")
		return
	}
	if time.Now().After(conn.ExpiresAt) {
		response.Error(c, 400, "Connection code expired")
		return
	}

	scopes := permissionScopes[conn.PermissionTemplate]
	if len(scopes) == 0 {
		scopes = permissionScopes["telemetry_executor"]
	}

	token, hash, tokenExpiresAt := entryGenerateExternalTokenWithTTL(24 * time.Hour)

	// Mark as used
	now := time.Now()
	conn.TokenHash = hash
	conn.UsedAt = &now
	if req.AgentName != "" {
		conn.AgentName = req.AgentName
	}
	if req.AgentSource != "" {
		conn.AgentSource = req.AgentSource
	}
	h.Service.DB.Save(&conn)

	// Update workflow
	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, conn.WorkflowID).Error; err == nil {
		updates := map[string]interface{}{
			"external_control_token_hash":  hash,
			"external_control_enabled":     true,
			"external_control_expires_at":  tokenExpiresAt,
			"external_control_scopes":      strings.Join(scopes, ","),
			"agent_control_style":          conn.Mode,
			"external_orchestrator_name":   conn.AgentName,
			"external_orchestrator_source": conn.AgentSource,
			"updated_at":                   time.Now(),
		}
		h.Service.DB.Model(&workflow).Updates(updates)
	}

	baseURL := fmt.Sprintf("http://localhost:%s", h.Service.Config.AppPort)
	webBaseURL := strings.Replace(baseURL, ":8080", ":5173", 1)
	if webBaseURL == baseURL {
		webBaseURL = baseURL
	}

	saveExternalEventSimple(h, conn.WorkflowID, nil, "connection_code_exchanged",
		fmt.Sprintf("Connection code exchanged by %s", conn.AgentName),
		"", conn.AgentName, conn.AgentSource, conn.ExecutorType)

	response.OK(c, ExchangeResponse{
		WorkflowID:        conn.WorkflowID,
		BackendURL:        baseURL,
		WebURL:            fmt.Sprintf("%s/workflows/%d?view=status_overview", webBaseURL, conn.WorkflowID),
		ExternalTokenOnce: token,
		AgentControlStyle: conn.Mode,
		AllowedTools:      scopesToTools(scopes),
		ExpiresAt:         tokenExpiresAt.Format(time.RFC3339),
	})
}

// --- Prompt Templates ---

func buildAgentPrompt(mode string, workflow model.Workflow, token, baseURL, agentName, agentSource, executorType string) string {
	title := workflow.Title
	if title == "" {
		title = workflow.OriginalRequirement
	}
	if len(title) > 100 {
		title = title[:100]
	}

	if mode == "orchestrator" {
		return buildOrchestratorPrompt(title, token, baseURL, agentName, agentSource, executorType, workflow.ID)
	}
	return buildTelemetryPrompt(title, token, baseURL, agentName, agentSource, executorType, workflow.ID)
}

func buildTelemetryPrompt(title, token, baseURL, agentName, agentSource, executorType string, workflowID uint) string {
	var b strings.Builder
	b.WriteString("你是 AI Workflow Workbench 的外部执行 Agent，不是总控 Agent。\n\n")
	b.WriteString("任务：\n")
	b.WriteString(title)
	b.WriteString("\n\n")
	b.WriteString("Workbench 已经创建好 Workflow，请直接接入执行。\n\n")
	b.WriteString("连接信息：\n")
	b.WriteString(fmt.Sprintf("Backend: %s\n", baseURL))
	b.WriteString(fmt.Sprintf("Workflow ID: %d\n", workflowID))
	b.WriteString(fmt.Sprintf("External Token: %s\n", token))
	b.WriteString(fmt.Sprintf("Agent Name: %s\n", agentName))
	b.WriteString(fmt.Sprintf("Agent Source: %s\n", agentSource))
	b.WriteString(fmt.Sprintf("Executor Type: %s\n\n", executorType))
	b.WriteString("只允许使用以下动作：\n")
	b.WriteString("1. report_progress：上报简短进度（POST /api/external/workflows/{id}/telemetry/progress）\n")
	b.WriteString("2. complete_node：提交最终产物（POST /api/external/workflows/{id}/telemetry/complete）\n")
	b.WriteString("3. external_failed：失败时上报错误（POST /api/external/workflows/{id}/events）\n\n")
	b.WriteString("要求：\n")
	b.WriteString("- 不要创建 Workflow\n")
	b.WriteString("- 不要拆解 Workflow\n")
	b.WriteString("- 不要输出长篇解释\n")
	b.WriteString("- 不要展示思考过程\n")
	b.WriteString("- 不要在聊天中贴完整代码\n")
	b.WriteString("- 每条进度 message 不超过 30 个汉字\n")
	b.WriteString("- 完成后把产物提交到 Workbench\n")
	b.WriteString("- Web 端会自动显示进度和交付结果\n\n")
	b.WriteString("现在直接开始执行。")
	return b.String()
}

func buildOrchestratorPrompt(title, token, baseURL, agentName, agentSource, executorType string, workflowID uint) string {
	var b strings.Builder
	b.WriteString("你是 AI Workflow Workbench 的外部总控 Agent。\n\n")
	b.WriteString("任务：\n")
	b.WriteString(title)
	b.WriteString("\n\n")
	b.WriteString("连接信息：\n")
	b.WriteString(fmt.Sprintf("Backend: %s\n", baseURL))
	b.WriteString(fmt.Sprintf("Workflow ID: %d\n", workflowID))
	b.WriteString(fmt.Sprintf("External Token: %s\n", token))
	b.WriteString(fmt.Sprintf("Agent Name: %s\n", agentName))
	b.WriteString(fmt.Sprintf("Agent Source: %s\n", agentSource))
	b.WriteString(fmt.Sprintf("Executor Type: %s\n\n", executorType))
	b.WriteString("你可以使用以下动作：\n")
	b.WriteString("1. workflow_entry：检测任务类型（POST /api/external/workflow-entry）\n")
	b.WriteString("2. create_workflow_from_prompt：模板创建 Workflow（POST /api/external/workflows/create-from-prompt）\n")
	b.WriteString("3. create_custom_workflow：自定义 Workflow（POST /api/external/workflows/create-custom）\n")
	b.WriteString("4. report_progress：上报进度（POST /api/external/workflows/{id}/telemetry/progress）\n")
	b.WriteString("5. complete_node：提交产物（POST /api/external/workflows/{id}/telemetry/complete）\n")
	b.WriteString("6. request_context：请求上下文（POST /api/external/workflows/{id}/context/request）\n")
	b.WriteString("7. get_workflow_state：读取状态（GET /api/external/workflows/{id}/state）\n\n")
	b.WriteString("要求：\n")
	b.WriteString("- 不得绕过 contract / context / quality gate\n")
	b.WriteString("- 不得自动锁定契约，需用户确认\n")
	b.WriteString("- 不得生成危险命令\n")
	b.WriteString("- 不要在聊天中贴完整代码\n\n")
	b.WriteString("现在开始规划并执行。")
	return b.String()
}

// --- Helpers ---

func entryGenerateExternalTokenWithTTL(ttl time.Duration) (token string, hash string, expiresAt time.Time) {
	raw := make([]byte, 32)
	rand.Read(raw)
	token = base64RawURLEncoding(raw)
	sum := sha256.Sum256([]byte(token))
	hash = hex.EncodeToString(sum[:])
	expiresAt = time.Now().Add(ttl)
	return
}

func base64RawURLEncoding(data []byte) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	result := make([]byte, 0, 43)
	for i := 0; i < len(data); i += 3 {
		end := i + 3
		if end > len(data) {
			end = len(data)
		}
		chunk := data[i:end]
		var val uint32
		for _, b := range chunk {
			val = (val << 8) | uint32(b)
		}
		bits := len(chunk) * 8
		for bits >= 6 {
			bits -= 6
			idx := (val >> bits) & 0x3F
			result = append(result, alphabet[idx])
		}
	}
	return string(result)
}

func generateConnectionCode() string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 6)
	for i := range code {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		code[i] = chars[n.Int64()]
	}
	return string(code)
}

func scopesToTools(scopes []string) []string {
	scopeToTool := map[string]string{
		"write_output":           "report_progress",
		"write_artifact":         "complete_node",
		"trigger_delivery":       "package_delivery",
		"trigger_quality_gate":   "run_quality_gate",
		"request_context":        "request_context",
		"run_node":               "run_node",
		"trigger_self_optimization": "start_self_optimization",
	}
	var tools []string
	for _, s := range scopes {
		if t, ok := scopeToTool[s]; ok {
			tools = append(tools, t)
		}
	}
	if len(tools) == 0 {
		tools = []string{"get_workflow_state"}
	}
	return tools
}

func saveExternalEventSimple(h *Handler, workflowID uint, nodeID *uint, eventType, message, traceID, agentName, agentSource, executorType string) {
	event := model.ExternalEvent{
		WorkflowID:      workflowID,
		NodeID:          nodeID,
		EventType:       eventType,
		Message:         message,
		ExternalTraceID: traceID,
		ExternalSource:  agentSource,
		ExternalName:    agentName,
		ExecutorType:    executorType,
		Severity:        "info",
	}
	h.Service.DB.Create(&event)
}

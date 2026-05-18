package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/realtime"
	"ai-workflow-workbench/backend/internal/service"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// --- Workflow Entry ---

type WorkflowEntryRequest struct {
	UserPrompt    string `json:"user_prompt" binding:"required"`
	AgentName     string `json:"agent_name"`
	AgentSource   string `json:"agent_source"`
	PreferredMode string `json:"preferred_mode"`
	WorkflowID    *uint  `json:"workflow_id"`
}

type WorkflowEntryAction struct {
	Action      string `json:"action"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type WorkflowEntryResponse struct {
	EntryState                  string                `json:"entry_state"`
	DetectedTaskType            string                `json:"detected_task_type"`
	DetectedComplexity          string                `json:"detected_complexity"`
	RecommendedNodeGranularity  string                `json:"recommended_node_granularity"`
	TemplateName                string                `json:"template_name"`
	ComplexityReason            string                `json:"complexity_reason"`
	RecommendedDisplayMode      string                `json:"recommended_display_mode"`
	RecommendedDeliveryType     string                `json:"recommended_delivery_type"`
	RecommendedAgentCtrlStyle   string                `json:"recommended_agent_control_style"`
	AvailableActions            []WorkflowEntryAction `json:"available_actions"`
	Message                     string                `json:"message"`
}

func (h *Handler) WorkflowEntry(c *gin.Context) {
	var req WorkflowEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "user_prompt is required")
		return
	}

	detection := service.DetectTaskType(req.UserPrompt)

	actions := []WorkflowEntryAction{
		{Action: "create_workflow_from_prompt", Label: "新建 Workflow", Description: "根据当前需求创建新的可视化工作流"},
		{Action: "view_recent_workflows", Label: "查看最近 Workflow", Description: "查看最近创建或运行的工作流"},
		{Action: "attach_to_workflow", Label: "绑定已有 Workflow", Description: "将当前 Agent 绑定到已有工作流"},
	}

	resp := WorkflowEntryResponse{
		EntryState:                  "need_action_selection",
		DetectedTaskType:            detection.DetectedTaskType,
		DetectedComplexity:          detection.Complexity,
		RecommendedNodeGranularity:  detection.RecommendedNodeGranularity,
		TemplateName:                detection.TemplateName,
		ComplexityReason:            detection.Reason,
		RecommendedDisplayMode:      detection.RecommendedDisplayMode,
		RecommendedDeliveryType:     detection.RecommendedDeliveryType,
		RecommendedAgentCtrlStyle:   detection.RecommendedAgentCtrlStyle,
		AvailableActions:            actions,
		Message:                     "请选择要新建、查看还是绑定 Workflow",
	}

	response.OK(c, resp)
}

// --- Create From Prompt ---

type CreateFromPromptRequest struct {
	UserPrompt        string `json:"user_prompt" binding:"required"`
	AgentName         string `json:"agent_name"`
	AgentSource       string `json:"agent_source"`
	DisplayMode       string `json:"display_mode"`
	DeliveryType      string `json:"delivery_type"`
	AgentControlStyle string `json:"agent_control_style"`
	ControlMode       string `json:"control_mode"`
	OrchestratorMode  string `json:"orchestrator_mode"`
	ExecutorMode      string `json:"executor_mode"`
}

type CreateFromPromptResponse struct {
	WorkflowID        uint   `json:"workflow_id"`
	Title             string `json:"title"`
	TaskType          string `json:"task_type"`
	DetectedComplexity string `json:"detected_complexity"`
	TemplateName      string `json:"template_name"`
	NodeCount         int    `json:"node_count"`
	DisplayMode       string `json:"display_mode"`
	DeliveryType      string `json:"delivery_type"`
	AgentControlStyle string `json:"agent_control_style"`
	WebURL            string `json:"web_url"`
	NextAction        string `json:"next_action"`
	Message           string `json:"message"`
}

func (h *Handler) CreateFromPrompt(c *gin.Context) {
	var req CreateFromPromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "user_prompt is required")
		return
	}

	detection := service.DetectTaskType(req.UserPrompt)

	deliveryType := req.DeliveryType
	if deliveryType == "" {
		deliveryType = detection.RecommendedDeliveryType
	}
	displayMode := req.DisplayMode
	if displayMode == "" {
		displayMode = detection.RecommendedDisplayMode
	}
	agentCtrlStyle := req.AgentControlStyle
	if agentCtrlStyle == "" {
		agentCtrlStyle = detection.RecommendedAgentCtrlStyle
	}
	controlMode := req.ControlMode
	if controlMode == "" {
		controlMode = "web_external_controlled"
	}
	orchMode := req.OrchestratorMode
	if orchMode == "" {
		orchMode = "external"
	}
	execMode := req.ExecutorMode
	if execMode == "" {
		execMode = "external"
	}

	title := entryGenerateTitle(req.UserPrompt, detection.DetectedTaskType)

	workflow := model.Workflow{
		Title:                         title,
		Description:                   req.UserPrompt,
		OriginalRequirement:          req.UserPrompt,
		Status:                        "pending",
		Progress:                      0,
		ControlMode:                   controlMode,
		OrchestratorMode:              orchMode,
		ExecutorMode:                  execMode,
		ExternalOrchestratorName:      req.AgentName,
		ExternalOrchestratorSource:    req.AgentSource,
		DeliveryType:                  deliveryType,
		DeliveryStatus:                "not_started",
		DisplayMode:                   displayMode,
		AgentControlStyle:             agentCtrlStyle,
		TaskType:                      detection.DetectedTaskType,
		Complexity:                    detection.Complexity,
		TemplateName:                  detection.TemplateName,
		ComplexityReason:              detection.Reason,
		AllowExternalControl:          true,
		AllowExternalNodeOutput:       true,
		AllowExternalDeliveryTrigger:  true,
		AllowExternalSelfOptimization: true,
	}

	if err := h.Service.DB.Create(&workflow).Error; err != nil {
		response.Error(c, 500, "Failed to create workflow: "+err.Error())
		return
	}

	nodes := buildComplexityTemplateNodes(detection.TemplateName)
	for i := range nodes {
		nodes[i].WorkflowID = workflow.ID
		nodes[i].Depth = 0
		nodes[i].SortOrder = i
	}
	if len(nodes) > 0 {
		if err := h.Service.DB.Create(&nodes).Error; err != nil {
			response.Error(c, 500, "Failed to create template nodes: "+err.Error())
			return
		}
	}

	edges := buildSequentialEdges(nodes)
	for i := range edges {
		edges[i].WorkflowID = workflow.ID
	}
	if len(edges) > 0 {
		h.Service.DB.Create(&edges)
	}

	token, hash, expiresAt := entryGenerateExternalToken()
	workflow.ExternalControlTokenHash = hash
	workflow.ExternalControlEnabled = true
	workflow.ExternalControlExpiresAt = &expiresAt
	workflow.ExternalControlScopes = "read_state,read_nodes,request_context,run_node,write_output,write_artifact,trigger_delivery,trigger_quality_gate,trigger_self_optimization"
	h.Service.DB.Save(&workflow)

	baseURL := fmt.Sprintf("http://localhost:%s", h.Service.Config.AppPort)

	resp := CreateFromPromptResponse{
		WorkflowID:         workflow.ID,
		Title:              workflow.Title,
		TaskType:           detection.DetectedTaskType,
		DetectedComplexity: detection.Complexity,
		TemplateName:       detection.TemplateName,
		NodeCount:          len(nodes),
		DisplayMode:        workflow.DisplayMode,
		DeliveryType:       workflow.DeliveryType,
		AgentControlStyle:  workflow.AgentControlStyle,
		WebURL:             fmt.Sprintf("%s/workflows/%d?view=status_overview", baseURL, workflow.ID),
		NextAction:         "report_progress",
		Message:            fmt.Sprintf("Workflow 已创建（%s, %s, %d 个节点），可以在 Web 端查看进度", detection.DetectedTaskType, detection.Complexity, len(nodes)),
	}

	response.OK(c, gin.H{
		"workflow": resp,
		"token":    token,
	})
}

// --- Complexity-Based Template Node Builder ---

func buildComplexityTemplateNodes(templateName string) []model.WorkflowNode {
	switch templateName {
	// --- CODING ---
	case "coding_simple":
		return []model.WorkflowNode{
			{Title: "需求确认", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "代码生成", NodeType: "code_generation", Status: "pending", OrderIndex: 2, XPosition: 360, YPosition: 60},
			{Title: "使用说明与交付", NodeType: "delivery", Status: "pending", OrderIndex: 3, XPosition: 640, YPosition: 60},
		}
	case "coding_medium":
		return []model.WorkflowNode{
			{Title: "需求分析", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "功能/架构设计", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "数据结构/API/输入输出设计", NodeType: "design", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "代码生成", NodeType: "code_generation", Status: "pending", OrderIndex: 4, XPosition: 80, YPosition: 200},
			{Title: "测试验证", NodeType: "testing", Status: "pending", OrderIndex: 5, XPosition: 300, YPosition: 200},
			{Title: "README/使用说明", NodeType: "document_generation", Status: "pending", OrderIndex: 6, XPosition: 520, YPosition: 200},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 7, XPosition: 80, YPosition: 340},
			{Title: "Quality Gate", NodeType: "quality_gate", Status: "pending", OrderIndex: 8, XPosition: 300, YPosition: 340},
		}
	case "coding_complex":
		return []model.WorkflowNode{
			{Title: "需求分析", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "架构设计", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "数据库设计", NodeType: "design", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "API 契约", NodeType: "design", Status: "pending", OrderIndex: 4, XPosition: 740, YPosition: 60},
			{Title: "后端生成", NodeType: "code_generation", Status: "pending", OrderIndex: 5, XPosition: 80, YPosition: 200},
			{Title: "前端生成", NodeType: "code_generation", Status: "pending", OrderIndex: 6, XPosition: 300, YPosition: 200},
			{Title: "集成联调", NodeType: "testing", Status: "pending", OrderIndex: 7, XPosition: 520, YPosition: 200},
			{Title: "测试验证", NodeType: "testing", Status: "pending", OrderIndex: 8, XPosition: 740, YPosition: 200},
			{Title: "README/部署文档", NodeType: "document_generation", Status: "pending", OrderIndex: 9, XPosition: 80, YPosition: 340},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 10, XPosition: 300, YPosition: 340},
			{Title: "Quality Gate", NodeType: "quality_gate", Status: "pending", OrderIndex: 11, XPosition: 520, YPosition: 340},
		}

	// --- MEDIA IMAGE ---
	case "media_image_simple":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "Prompt 生成", NodeType: "prompt_generation", Status: "pending", OrderIndex: 2, XPosition: 360, YPosition: 60},
			{Title: "图片结果/交付", NodeType: "delivery", Status: "pending", OrderIndex: 3, XPosition: 640, YPosition: 60},
		}
	case "media_image_medium":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "风格分析", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "Prompt 生成", NodeType: "prompt_generation", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "参数设置", NodeType: "design", Status: "pending", OrderIndex: 4, XPosition: 80, YPosition: 200},
			{Title: "图片生成", NodeType: "media_generation", Status: "pending", OrderIndex: 5, XPosition: 300, YPosition: 200},
			{Title: "变体生成", NodeType: "media_generation", Status: "pending", OrderIndex: 6, XPosition: 520, YPosition: 200},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 7, XPosition: 300, YPosition: 340},
		}
	case "media_image_complex":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "风格体系设计", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "主 Prompt 设计", NodeType: "prompt_generation", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "参数与负面词设计", NodeType: "design", Status: "pending", OrderIndex: 4, XPosition: 740, YPosition: 60},
			{Title: "批量图片生成", NodeType: "media_generation", Status: "pending", OrderIndex: 5, XPosition: 80, YPosition: 200},
			{Title: "变体筛选", NodeType: "review", Status: "pending", OrderIndex: 6, XPosition: 300, YPosition: 200},
			{Title: "结果整理", NodeType: "review", Status: "pending", OrderIndex: 7, XPosition: 520, YPosition: 200},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 8, XPosition: 300, YPosition: 340},
			{Title: "Quality Gate", NodeType: "quality_gate", Status: "pending", OrderIndex: 9, XPosition: 520, YPosition: 340},
		}

	// --- MEDIA VIDEO ---
	case "media_video_simple":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "视频脚本/分镜", NodeType: "document_generation", Status: "pending", OrderIndex: 2, XPosition: 360, YPosition: 60},
			{Title: "交付", NodeType: "delivery", Status: "pending", OrderIndex: 3, XPosition: 640, YPosition: 60},
		}
	case "media_video_medium":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "脚本生成", NodeType: "document_generation", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "分镜生成", NodeType: "prompt_generation", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "画面 Prompt", NodeType: "prompt_generation", Status: "pending", OrderIndex: 4, XPosition: 80, YPosition: 200},
			{Title: "视频生成/结果回写", NodeType: "media_generation", Status: "pending", OrderIndex: 5, XPosition: 300, YPosition: 200},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 6, XPosition: 520, YPosition: 200},
		}
	case "media_video_complex":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "创意方案", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "脚本生成", NodeType: "document_generation", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "分镜生成", NodeType: "prompt_generation", Status: "pending", OrderIndex: 4, XPosition: 740, YPosition: 60},
			{Title: "镜头 Prompt", NodeType: "prompt_generation", Status: "pending", OrderIndex: 5, XPosition: 80, YPosition: 200},
			{Title: "配音文案", NodeType: "document_generation", Status: "pending", OrderIndex: 6, XPosition: 300, YPosition: 200},
			{Title: "视频生成", NodeType: "media_generation", Status: "pending", OrderIndex: 7, XPosition: 520, YPosition: 200},
			{Title: "结果整理", NodeType: "review", Status: "pending", OrderIndex: 8, XPosition: 740, YPosition: 200},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 9, XPosition: 300, YPosition: 340},
			{Title: "Quality Gate", NodeType: "quality_gate", Status: "pending", OrderIndex: 10, XPosition: 520, YPosition: 340},
		}

	// --- DOCUMENT ---
	case "document_simple":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "内容生成", NodeType: "document_generation", Status: "pending", OrderIndex: 2, XPosition: 360, YPosition: 60},
			{Title: "交付", NodeType: "delivery", Status: "pending", OrderIndex: 3, XPosition: 640, YPosition: 60},
		}
	case "document_medium":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "大纲生成", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "内容生成", NodeType: "document_generation", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "格式整理", NodeType: "review", Status: "pending", OrderIndex: 4, XPosition: 80, YPosition: 200},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 5, XPosition: 300, YPosition: 200},
		}
	case "document_complex":
		return []model.WorkflowNode{
			{Title: "需求分析", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "资料结构整理", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "大纲设计", NodeType: "design", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "章节内容生成", NodeType: "document_generation", Status: "pending", OrderIndex: 4, XPosition: 80, YPosition: 200},
			{Title: "格式统一", NodeType: "review", Status: "pending", OrderIndex: 5, XPosition: 300, YPosition: 200},
			{Title: "审校优化", NodeType: "review", Status: "pending", OrderIndex: 6, XPosition: 520, YPosition: 200},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 7, XPosition: 300, YPosition: 340},
			{Title: "Quality Gate", NodeType: "quality_gate", Status: "pending", OrderIndex: 8, XPosition: 520, YPosition: 340},
		}

	// --- FALLBACK ---
	case "fallback_simple":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "执行", NodeType: "code_generation", Status: "pending", OrderIndex: 2, XPosition: 360, YPosition: 60},
			{Title: "交付", NodeType: "delivery", Status: "pending", OrderIndex: 3, XPosition: 640, YPosition: 60},
		}
	case "fallback_medium":
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "方案设计", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "执行", NodeType: "code_generation", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "结果整理", NodeType: "review", Status: "pending", OrderIndex: 4, XPosition: 80, YPosition: 200},
			{Title: "交付", NodeType: "delivery", Status: "pending", OrderIndex: 5, XPosition: 300, YPosition: 200},
		}
	case "fallback_complex":
		return []model.WorkflowNode{
			{Title: "需求分析", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "任务拆分", NodeType: "design", Status: "pending", OrderIndex: 2, XPosition: 300, YPosition: 60},
			{Title: "子任务执行", NodeType: "code_generation", Status: "pending", OrderIndex: 3, XPosition: 520, YPosition: 60},
			{Title: "结果整合", NodeType: "review", Status: "pending", OrderIndex: 4, XPosition: 80, YPosition: 200},
			{Title: "交付打包", NodeType: "delivery", Status: "pending", OrderIndex: 5, XPosition: 300, YPosition: 200},
			{Title: "Quality Gate", NodeType: "quality_gate", Status: "pending", OrderIndex: 6, XPosition: 520, YPosition: 200},
		}

	default:
		return []model.WorkflowNode{
			{Title: "需求理解", NodeType: "planning", Status: "pending", OrderIndex: 1, XPosition: 80, YPosition: 60},
			{Title: "执行", NodeType: "code_generation", Status: "pending", OrderIndex: 2, XPosition: 360, YPosition: 60},
			{Title: "交付", NodeType: "delivery", Status: "pending", OrderIndex: 3, XPosition: 640, YPosition: 60},
		}
	}
}

func buildSequentialEdges(nodes []model.WorkflowNode) []model.WorkflowEdge {
	if len(nodes) <= 1 {
		return nil
	}
	edges := make([]model.WorkflowEdge, 0, len(nodes)-1)
	for i := 0; i < len(nodes)-1; i++ {
		edges = append(edges, model.WorkflowEdge{
			SourceNodeID: nodes[i].ID,
			TargetNodeID: nodes[i+1].ID,
			EdgeType:     "dependency",
		})
	}
	return edges
}

// --- Node Split APIs ---

type SplitSuggestRequest struct {
	Reason            string `json:"reason"`
	TargetGranularity string `json:"target_granularity"`
}

type SplitSuggestResponse struct {
	ShouldSplit       bool                       `json:"should_split"`
	Reason            string                     `json:"reason"`
	SuggestedChildren []SplitSuggestChildItem    `json:"suggested_children"`
}

type SplitSuggestChildItem struct {
	Title       string `json:"title"`
	NodeType    string `json:"node_type"`
	Description string `json:"description"`
}

func (h *Handler) SplitSuggest(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")

	var req SplitSuggestRequest
	c.ShouldBindJSON(&req)

	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	var node model.WorkflowNode
	if err := h.Service.DB.Where("id = ? AND workflow_id = ?", nodeID, workflowID).First(&node).Error; err != nil {
		response.Error(c, 404, "Node not found")
		return
	}

	if node.SplitStatus == "split_completed" {
		response.Error(c, 400, "Node already split")
		return
	}

	shouldSplit, reason, children := analyzeNodeSplit(node, workflow.TaskType, workflow.Complexity)

	response.OK(c, SplitSuggestResponse{
		ShouldSplit:       shouldSplit,
		Reason:            reason,
		SuggestedChildren: children,
	})
}

func analyzeNodeSplit(node model.WorkflowNode, taskType, complexity string) (bool, string, []SplitSuggestChildItem) {
	title := strings.ToLower(node.Title)
	nodeType := node.NodeType

	if node.ChildCount > 0 {
		return false, "该节点已有子节点", nil
	}

	if complexity == "simple" && (nodeType == "code_generation" || nodeType == "document_generation" || nodeType == "prompt_generation") {
		return false, "简单任务的单一生成节点不需要拆分", nil
	}

	if nodeType == "planning" || nodeType == "delivery" || nodeType == "quality_gate" {
		return false, "该类型节点通常不需要拆分", nil
	}

	splitIndicators := 0
	if strings.Contains(title, "后端") && strings.Contains(title, "前端") {
		splitIndicators += 2
	}
	if strings.Contains(title, "代码") && strings.Contains(title, "测试") {
		splitIndicators += 2
	}
	if nodeType == "code_generation" && (complexity == "complex" || complexity == "medium") {
		splitIndicators += 1
	}

	if splitIndicators < 2 && complexity != "complex" {
		return false, "当前节点粒度合理，不需要拆分", nil
	}

	children := suggestChildrenForNode(node, taskType)
	if len(children) == 0 {
		return false, "无法生成有效的子节点建议", nil
	}

	return true, "该节点包含多个可独立执行的子任务，建议拆分以提高可追踪性", children
}

func suggestChildrenForNode(node model.WorkflowNode, taskType string) []SplitSuggestChildItem {
	switch node.NodeType {
	case "code_generation":
		if strings.Contains(strings.ToLower(node.Title), "后端") || strings.Contains(strings.ToLower(node.Title), "前端") {
			return []SplitSuggestChildItem{
				{Title: "后端代码生成", NodeType: "code_generation", Description: "生成后端服务代码"},
				{Title: "前端代码生成", NodeType: "code_generation", Description: "生成前端页面代码"},
				{Title: "测试用例生成", NodeType: "testing", Description: "生成测试用例"},
			}
		}
		return []SplitSuggestChildItem{
			{Title: "核心逻辑实现", NodeType: "code_generation", Description: "实现核心业务逻辑"},
			{Title: "辅助功能实现", NodeType: "code_generation", Description: "实现辅助功能和工具函数"},
			{Title: "测试用例", NodeType: "testing", Description: "生成单元测试"},
		}
	case "design":
		return []SplitSuggestChildItem{
			{Title: "数据结构设计", NodeType: "design", Description: "设计数据模型和结构"},
			{Title: "接口设计", NodeType: "design", Description: "设计 API 接口"},
		}
	case "media_generation":
		return []SplitSuggestChildItem{
			{Title: "主图生成", NodeType: "media_generation", Description: "生成主图片/视频"},
			{Title: "变体生成", NodeType: "media_generation", Description: "生成变体版本"},
		}
	default:
		return []SplitSuggestChildItem{
			{Title: node.Title + " - 子任务 1", NodeType: node.NodeType, Description: "子任务 1"},
			{Title: node.Title + " - 子任务 2", NodeType: node.NodeType, Description: "子任务 2"},
		}
	}
}

type SplitApplyRequest struct {
	Children                []SplitApplyChildItem `json:"children" binding:"required,min=1"`
	ReplaceParentExecution  bool                  `json:"replace_parent_execution"`
}

type SplitApplyChildItem struct {
	Title       string `json:"title" binding:"required"`
	NodeType    string `json:"node_type"`
	Description string `json:"description"`
}

type SplitApplyResponse struct {
	ParentNodeID uint                    `json:"parent_node_id"`
	Children     []model.WorkflowNode    `json:"children"`
	Edges        []model.WorkflowEdge    `json:"edges"`
	Message      string                  `json:"message"`
}

func (h *Handler) SplitApply(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")

	var req SplitApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "children array is required with at least 1 item")
		return
	}

	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	var parent model.WorkflowNode
	if err := h.Service.DB.Where("id = ? AND workflow_id = ?", nodeID, workflowID).First(&parent).Error; err != nil {
		response.Error(c, 404, "Node not found")
		return
	}

	childDepth := parent.Depth + 1
	children := make([]model.WorkflowNode, len(req.Children))
	for i, ch := range req.Children {
		children[i] = model.WorkflowNode{
			WorkflowID:   workflowID,
			ParentNodeID: &nodeID,
			Title:        ch.Title,
			Description:  ch.Description,
			NodeType:     ch.NodeType,
			Status:       "pending",
			Depth:        childDepth,
			SortOrder:    i,
			OrderIndex:   parent.OrderIndex*100 + i + 1,
			XPosition:    parent.XPosition + float64(i)*280,
			YPosition:    parent.YPosition + 180,
		}
	}

	if err := h.Service.DB.Create(&children).Error; err != nil {
		response.Error(c, 500, "Failed to create child nodes: "+err.Error())
		return
	}

	edges := make([]model.WorkflowEdge, 0)
	for i := 0; i < len(children)-1; i++ {
		edges = append(edges, model.WorkflowEdge{
			WorkflowID:   workflowID,
			SourceNodeID: children[i].ID,
			TargetNodeID: children[i+1].ID,
			EdgeType:     "dependency",
		})
	}
	if len(edges) > 0 {
		h.Service.DB.Create(&edges)
	}

	isGroup := req.ReplaceParentExecution
	splitStatus := "split_completed"
	h.Service.DB.Model(&parent).Updates(map[string]interface{}{
		"child_count":  len(children),
		"is_group":     isGroup,
		"split_status": splitStatus,
		"split_reason": fmt.Sprintf("拆分为 %d 个子节点", len(children)),
	})

	h.saveExternalEventWithAgent(workflowID, &nodeID, "node_split_completed",
		fmt.Sprintf("节点 '%s' 已拆分为 %d 个子节点", parent.Title, len(children)),
		"", 0, "", "", "", "info", nil)

	h.Service.Events.Publish(workflowID, realtime.Event{Type: "node", Data: parent})

	response.OK(c, SplitApplyResponse{
		ParentNodeID: nodeID,
		Children:     children,
		Edges:        edges,
		Message:      fmt.Sprintf("已将节点拆分为 %d 个子节点", len(children)),
	})
}

func (h *Handler) ListChildren(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")

	var parent model.WorkflowNode
	if err := h.Service.DB.Where("id = ? AND workflow_id = ?", nodeID, workflowID).First(&parent).Error; err != nil {
		response.Error(c, 404, "Node not found")
		return
	}

	var children []model.WorkflowNode
	h.Service.DB.Where("parent_node_id = ? AND workflow_id = ?", nodeID, workflowID).Order("sort_order ASC").Find(&children)

	response.OK(c, gin.H{
		"parent_node_id": nodeID,
		"child_count":    len(children),
		"children":       children,
	})
}

// --- Create Custom Workflow ---

type CustomNodeInput struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	NodeType    string  `json:"node_type"`
	Prompt      string  `json:"prompt"`
	OrderIndex  int     `json:"order_index"`
	XPosition   float64 `json:"x_position"`
	YPosition   float64 `json:"y_position"`
}

type CustomEdgeInput struct {
	SourceIndex int    `json:"source_index"`
	TargetIndex int    `json:"target_index"`
	EdgeType    string `json:"edge_type"`
}

type WorkflowSchemaInput struct {
	Nodes []CustomNodeInput `json:"nodes" binding:"required,min=1"`
	Edges []CustomEdgeInput `json:"edges"`
}

type CreateCustomRequest struct {
	UserPrompt        string              `json:"user_prompt"`
	AgentName         string              `json:"agent_name"`
	AgentSource       string              `json:"agent_source"`
	DisplayMode       string              `json:"display_mode"`
	DeliveryType      string              `json:"delivery_type"`
	AgentControlStyle string              `json:"agent_control_style"`
	WorkflowSchema    WorkflowSchemaInput `json:"workflow_schema" binding:"required"`
}

var validNodeTypes = map[string]bool{
	"planning": true, "design": true, "code_generation": true,
	"review": true, "testing": true, "deployment": true,
	"prompt_generation": true, "media_generation": true,
	"document_generation": true, "quality_gate": true,
	"delivery": true, "decomposition": true,
	"frontend_generation": true,
}

func (h *Handler) CreateCustomWorkflow(c *gin.Context) {
	var req CreateCustomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "Invalid request: "+err.Error())
		return
	}

	if req.AgentControlStyle != "orchestrator" {
		response.Error(c, 403, "create_custom_workflow requires agent_control_style = orchestrator")
		return
	}

	schema := req.WorkflowSchema
	for i, node := range schema.Nodes {
		if node.Title == "" {
			response.Error(c, 400, fmt.Sprintf("Node %d: title is required", i))
			return
		}
		if node.NodeType != "" && !validNodeTypes[node.NodeType] {
			response.Error(c, 400, fmt.Sprintf("Node %d: invalid node_type '%s'", i, node.NodeType))
			return
		}
	}

	for i, edge := range schema.Edges {
		if edge.SourceIndex < 0 || edge.SourceIndex >= len(schema.Nodes) {
			response.Error(c, 400, fmt.Sprintf("Edge %d: source_index out of range", i))
			return
		}
		if edge.TargetIndex < 0 || edge.TargetIndex >= len(schema.Nodes) {
			response.Error(c, 400, fmt.Sprintf("Edge %d: target_index out of range", i))
			return
		}
		if edge.SourceIndex == edge.TargetIndex {
			response.Error(c, 400, fmt.Sprintf("Edge %d: self-loop not allowed", i))
			return
		}
	}

	if entryHasCycle(schema.Edges, len(schema.Nodes)) {
		response.Error(c, 400, "Workflow schema contains a cycle")
		return
	}

	title := req.UserPrompt
	if title == "" {
		title = "Custom Workflow"
	}
	if len(title) > 200 {
		title = title[:200]
	}

	displayMode := req.DisplayMode
	if displayMode == "" {
		displayMode = "status_overview"
	}

	workflow := model.Workflow{
		Title:                         title,
		Description:                   req.UserPrompt,
		OriginalRequirement:          req.UserPrompt,
		Status:                        "pending",
		ControlMode:                   "web_external_controlled",
		OrchestratorMode:              "external",
		ExecutorMode:                  "external",
		ExternalOrchestratorName:      req.AgentName,
		ExternalOrchestratorSource:    req.AgentSource,
		DeliveryType:                  req.DeliveryType,
		DeliveryStatus:                "not_started",
		DisplayMode:                   displayMode,
		AgentControlStyle:             req.AgentControlStyle,
		AllowExternalControl:          true,
		AllowExternalNodeOutput:       true,
		AllowExternalDeliveryTrigger:  true,
	}

	if err := h.Service.DB.Create(&workflow).Error; err != nil {
		response.Error(c, 500, "Failed to create workflow: "+err.Error())
		return
	}

	nodes := make([]model.WorkflowNode, len(schema.Nodes))
	for i, n := range schema.Nodes {
		nodes[i] = model.WorkflowNode{
			WorkflowID:  workflow.ID,
			Title:       n.Title,
			Description: n.Description,
			NodeType:    n.NodeType,
			Status:      "pending",
			Prompt:      n.Prompt,
			OrderIndex:  n.OrderIndex,
			XPosition:   n.XPosition,
			YPosition:   n.YPosition,
		}
	}
	h.Service.DB.Create(&nodes)

	for _, e := range schema.Edges {
		edgeType := e.EdgeType
		if edgeType == "" {
			edgeType = "dependency"
		}
		edge := model.WorkflowEdge{
			WorkflowID:   workflow.ID,
			SourceNodeID: nodes[e.SourceIndex].ID,
			TargetNodeID: nodes[e.TargetIndex].ID,
			EdgeType:     edgeType,
		}
		h.Service.DB.Create(&edge)
	}

	token, hash, expiresAt := entryGenerateExternalToken()
	workflow.ExternalControlTokenHash = hash
	workflow.ExternalControlEnabled = true
	workflow.ExternalControlExpiresAt = &expiresAt
	workflow.ExternalControlScopes = "read_state,read_nodes,request_context,run_node,write_output,write_artifact,trigger_delivery,trigger_quality_gate,trigger_self_optimization"
	h.Service.DB.Save(&workflow)

	response.OK(c, gin.H{
		"workflow_id": workflow.ID,
		"title":       workflow.Title,
		"token":       token,
		"web_url":     fmt.Sprintf("/workflows/%d?view=status_overview", workflow.ID),
		"message":     "Custom workflow created",
	})
}

// --- Telemetry Progress ---

type TelemetryProgressRequest struct {
	NodeID          uint   `json:"node_id"`
	Stage           string `json:"stage"`
	Status          string `json:"status" binding:"required"`
	Progress        int    `json:"progress"`
	Message         string `json:"message"`
	AgentName       string `json:"agent_name"`
	AgentSource     string `json:"agent_source"`
	ExecutorType    string `json:"executor_type"`
	ExternalTraceID string `json:"external_trace_id"`
}

func (h *Handler) TelemetryProgress(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var req TelemetryProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "status is required")
		return
	}

	if len(req.Message) > 100 {
		req.Message = req.Message[:100]
	}
	if req.Progress < 0 {
		req.Progress = 0
	}
	if req.Progress > 100 {
		req.Progress = 100
	}

	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	if req.NodeID > 0 {
		var node model.WorkflowNode
		if err := h.Service.DB.Where("id = ? AND workflow_id = ?", req.NodeID, workflowID).First(&node).Error; err == nil {
			updates := map[string]interface{}{
				"status":     req.Status,
				"updated_at": time.Now(),
			}
			h.Service.DB.Model(&node).Updates(updates)
			h.Service.Events.Publish(workflowID, realtime.Event{Type: "node", Data: node})

			if node.ParentNodeID != nil {
				h.aggregateParentStatus(workflowID, *node.ParentNodeID)
			}
		}
	}

	agentName := req.AgentName
	if agentName == "" {
		agentName = workflow.ExternalOrchestratorName
	}
	agentSource := req.AgentSource
	if agentSource == "" {
		agentSource = workflow.ExternalOrchestratorSource
	}

	var nodeIDPtr *uint
	if req.NodeID > 0 {
		nodeIDPtr = &req.NodeID
	}

	h.saveExternalEventWithAgent(workflowID, nodeIDPtr, "external_progress", req.Message, req.ExternalTraceID, req.Progress, agentName, agentSource, req.ExecutorType, "info", nil)

	h.refreshWorkflowProgress(workflowID)

	response.OK(c, gin.H{"recorded": true})
}

// --- Telemetry Complete ---

type TelemetryCompleteRequest struct {
	NodeID          uint                      `json:"node_id"`
	Status          string                    `json:"status" binding:"required"`
	OutputSummary   string                    `json:"output_summary"`
	Workspace       *externalWorkspacePayload `json:"workspace"`
	Delivery        *externalDeliveryPayload  `json:"delivery"`
	Artifacts       []externalArtifactPayload `json:"artifacts"`
	AgentName       string                    `json:"agent_name"`
	AgentSource     string                    `json:"agent_source"`
	ExecutorType    string                    `json:"executor_type"`
	ExternalTraceID string                    `json:"external_trace_id"`
}

func (h *Handler) TelemetryComplete(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var req TelemetryCompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "status is required")
		return
	}

	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	agentName := req.AgentName
	if agentName == "" {
		agentName = workflow.ExternalOrchestratorName
	}
	executorType := req.ExecutorType
	if executorType == "" {
		executorType = "external_agent"
	}

	if req.NodeID > 0 {
		var node model.WorkflowNode
		if err := h.Service.DB.Where("id = ? AND workflow_id = ?", req.NodeID, workflowID).First(&node).Error; err == nil {
			saveNodeOutputSnapshot(h, workflowID, req.NodeID, node, 0, nil, "pre-telemetry-complete")

			updates := map[string]interface{}{
				"status":             req.Status,
				"output_summary":     req.OutputSummary,
				"generated_by":       agentName,
				"executor_type":      executorType,
				"external_trace_id":  req.ExternalTraceID,
				"updated_at":         time.Now(),
			}
			h.Service.DB.Model(&node).Updates(updates)

			execLog := model.ExecutionLog{
				WorkflowID: workflowID,
				NodeID:     &req.NodeID,
				Status:     req.Status,
				Source:     "external",
			}
			h.Service.DB.Create(&execLog)

			h.Service.Events.Publish(workflowID, realtime.Event{Type: "node", Data: node})

			if node.ParentNodeID != nil {
				h.aggregateParentStatus(workflowID, *node.ParentNodeID)
			}
		}
	}

	if req.Workspace != nil {
		workspaceUpdates := map[string]interface{}{}
		if req.Workspace.Path != "" {
			workspaceUpdates["local_workspace_path"] = req.Workspace.Path
		}
		if req.Workspace.Mode != "" {
			workspaceUpdates["delivery_open_mode"] = req.Workspace.Mode
		}
		if len(workspaceUpdates) > 0 {
			h.Service.DB.Model(&workflow).Updates(workspaceUpdates)
		}
	}

	if req.Delivery != nil && req.Delivery.OpenMode != "" {
		h.Service.DB.Model(&workflow).Update("delivery_open_mode", req.Delivery.OpenMode)
	}

	for _, art := range req.Artifacts {
		artifact := model.Artifact{
			UserID:          workflow.UserID,
			WorkflowID:      workflowID,
			Name:            art.Title,
			ArtifactType:    art.ArtifactType,
			Content:         art.ContentText,
			ContentJSON:     art.ContentJSON,
			Format:          art.Format,
			Source:          "external",
			GeneratedBy:     agentName,
			ExecutorType:    executorType,
			PreviewURL:      art.PreviewURL,
			DownloadURL:     art.DownloadURL,
			ExternalTraceID: req.ExternalTraceID,
		}
		if req.NodeID > 0 {
			artifact.NodeID = &req.NodeID
		}
		h.Service.DB.Create(&artifact)
		h.Service.Events.Publish(workflowID, realtime.Event{Type: "artifact", Data: artifact})
	}

	var nodeIDPtr *uint
	if req.NodeID > 0 {
		nodeIDPtr = &req.NodeID
	}
	h.saveExternalEventWithAgent(workflowID, nodeIDPtr, "external_writeback_completed", req.OutputSummary, req.ExternalTraceID, 0, agentName, req.AgentSource, executorType, "info", nil)

	h.refreshWorkflowProgress(workflowID)

	response.OK(c, gin.H{"recorded": true, "node_id": req.NodeID})
}

// --- Attach Agent ---

type AttachAgentRequest struct {
	AgentName   string `json:"agent_name" binding:"required"`
	AgentSource string `json:"agent_source"`
	SessionID   string `json:"session_id"`
}

func (h *Handler) AttachAgent(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var req AttachAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "agent_name is required")
		return
	}

	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	updates := map[string]interface{}{
		"external_orchestrator_name":   req.AgentName,
		"external_orchestrator_source": req.AgentSource,
		"external_session_id":          req.SessionID,
		"updated_at":                   time.Now(),
	}
	h.Service.DB.Model(&workflow).Updates(updates)

	response.OK(c, gin.H{
		"workflow_id": workflowID,
		"agent_name":  req.AgentName,
		"message":     "Agent attached to workflow",
	})
}

// --- aggregateParentStatus ---
// When a child node's status changes, recompute the parent's status from all children.

func (h *Handler) aggregateParentStatus(workflowID, parentNodeID uint) {
	var parent model.WorkflowNode
	if err := h.Service.DB.First(&parent, parentNodeID).Error; err != nil {
		return
	}

	var children []model.WorkflowNode
	h.Service.DB.Where("parent_node_id = ? AND workflow_id = ?", parentNodeID, workflowID).Find(&children)
	if len(children) == 0 {
		return
	}

	total := len(children)
	completed := 0
	failed := 0
	running := 0
	for _, ch := range children {
		switch ch.Status {
		case "completed":
			completed++
		case "failed", "blocked":
			failed++
		case "running":
			running++
		}
	}

	newStatus := "pending"
	if completed == total {
		newStatus = "completed"
	} else if failed > 0 {
		newStatus = "failed"
	} else if running > 0 {
		newStatus = "running"
	} else if completed > 0 {
		newStatus = "running"
	}

	if parent.Status != newStatus {
		h.Service.DB.Model(&parent).Update("status", newStatus)
		h.Service.Events.Publish(workflowID, realtime.Event{Type: "node", Data: parent})
	}
}

// --- Entry Helpers ---

func entryGenerateExternalToken() (token string, hash string, expiresAt time.Time) {
	raw := make([]byte, 32)
	rand.Read(raw)
	token = base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))
	hash = hex.EncodeToString(sum[:])
	expiresAt = time.Now().Add(24 * time.Hour)
	return
}

func entryGenerateTitle(prompt, taskType string) string {
	title := prompt
	if len(title) > 80 {
		title = title[:80]
	}
	title = strings.TrimSpace(title)
	if title == "" {
		switch taskType {
		case "coding":
			return "代码项目"
		case "media_image":
			return "图片生成"
		case "media_video":
			return "视频生成"
		case "document":
			return "文档生成"
		default:
			return "新工作流"
		}
	}
	return title
}

func entryHasCycle(edges []CustomEdgeInput, nodeCount int) bool {
	adj := make([][]int, nodeCount)
	inDegree := make([]int, nodeCount)
	for _, e := range edges {
		adj[e.SourceIndex] = append(adj[e.SourceIndex], e.TargetIndex)
		inDegree[e.TargetIndex]++
	}
	queue := []int{}
	for i := 0; i < nodeCount; i++ {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}
	visited := 0
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		visited++
		for _, next := range adj[node] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return visited != nodeCount
}

package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

type displayModeRequest struct {
	DisplayMode       string `json:"display_mode"`
	DeliveryOpenMode  string `json:"delivery_open_mode"`
	ResultPreviewMode string `json:"result_preview_mode"`
}

func (h *Handler) GetWorkflowDisplaySummary(c *gin.Context) {
	workflow, ok := h.userWorkflow(c)
	if !ok {
		return
	}

	var nodes []model.WorkflowNode
	h.Service.DB.Where("workflow_id = ?", workflow.ID).Order("order_index asc, id asc").Find(&nodes)

	var latestEvent model.ExternalEvent
	h.Service.DB.Where("workflow_id = ?", workflow.ID).Order("created_at desc").First(&latestEvent)

	artifactCounts := map[string]int{}
	var artifacts []model.Artifact
	h.Service.DB.Where("workflow_id = ?", workflow.ID).Find(&artifacts)
	for _, artifact := range artifacts {
		artifactCounts[artifact.ArtifactType]++
	}

	var gate model.QualityGateResult
	gateSummary := gin.H{"status": "not_checked", "issue_count": 0}
	if err := h.Service.DB.Where("workflow_id = ?", workflow.ID).Order("ran_at desc, id desc").First(&gate).Error; err == nil {
		gateSummary = gin.H{
			"status":      gate.Status,
			"issue_count": gate.IssueCount,
			"ran_at":      gate.RanAt,
		}
	}

	response.OK(c, gin.H{
		"workflow_id":           workflow.ID,
		"display_mode":          resolveDisplayMode(workflow),
		"configured_mode":       defaultString(workflow.DisplayMode, "auto"),
		"delivery_type":         workflow.DeliveryType,
		"delivery_status":       workflow.DeliveryStatus,
		"progress":              workflow.Progress,
		"current_node":          displayNodeSummary(nodes),
		"latest_external_event": latestEvent,
		"delivery_open_mode":    defaultString(workflow.DeliveryOpenMode, "none"),
		"workspace":             workflowWorkspaceSummary(workflow),
		"quality_gate":          gateSummary,
		"artifact_summary": gin.H{
			"counts":              artifactCounts,
			"total":               len(artifacts),
			"result_preview_mode": defaultString(workflow.ResultPreviewMode, inferPreviewMode(workflow.DeliveryType)),
		},
	})
}

func (h *Handler) UpdateWorkflowDisplayMode(c *gin.Context) {
	workflow, ok := h.userWorkflow(c)
	if !ok {
		return
	}
	var req displayModeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	updates := map[string]interface{}{}
	if req.DisplayMode != "" {
		if !validDisplayMode(req.DisplayMode) {
			response.Error(c, 400, "unsupported display_mode")
			return
		}
		updates["display_mode"] = req.DisplayMode
	}
	if req.DeliveryOpenMode != "" {
		if !validDeliveryOpenMode(req.DeliveryOpenMode) {
			response.Error(c, 400, "unsupported delivery_open_mode")
			return
		}
		updates["delivery_open_mode"] = req.DeliveryOpenMode
	}
	if req.ResultPreviewMode != "" {
		if !validResultPreviewMode(req.ResultPreviewMode) {
			response.Error(c, 400, "unsupported result_preview_mode")
			return
		}
		updates["result_preview_mode"] = req.ResultPreviewMode
	}
	if len(updates) == 0 {
		response.OK(c, gin.H{"workflow": workflow})
		return
	}
	if err := h.Service.DB.Model(&workflow).Updates(updates).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.Service.DB.First(&workflow, workflow.ID)
	response.OK(c, gin.H{"workflow": workflow, "display_mode": resolveDisplayMode(workflow)})
}

func (h *Handler) GetWorkflowArtifactTree(c *gin.Context) {
	workflow, ok := h.userWorkflow(c)
	if !ok {
		return
	}
	var artifacts []model.Artifact
	h.Service.DB.Where("workflow_id = ? AND artifact_type IN ?", workflow.ID, codeArtifactTypes()).
		Order("name asc, id asc").Find(&artifacts)

	files := make([]gin.H, 0, len(artifacts))
	for _, artifact := range artifacts {
		filePath := normalizeArtifactPath(artifact.Name)
		files = append(files, gin.H{
			"artifact_id":     artifact.ID,
			"name":            path.Base(filePath),
			"path":            filePath,
			"artifact_type":   artifact.ArtifactType,
			"format":          artifact.Format,
			"download_url":    artifact.DownloadURL,
			"content_preview": limitRunes(artifact.Content, 6000),
			"updated_at":      artifact.CreatedAt,
		})
	}
	response.OK(c, gin.H{"workflow_id": workflow.ID, "files": files, "total": len(files)})
}

func (h *Handler) GetWorkflowMediaPreview(c *gin.Context) {
	workflow, ok := h.userWorkflow(c)
	if !ok {
		return
	}
	var artifacts []model.Artifact
	h.Service.DB.Where("workflow_id = ? AND artifact_type IN ?", workflow.ID, mediaArtifactTypes()).
		Order("created_at asc").Find(&artifacts)

	items := make([]gin.H, 0, len(artifacts))
	realMediaReady := false
	for _, artifact := range artifacts {
		if (artifact.ArtifactType == "image" || artifact.ArtifactType == "image_variation" || artifact.ArtifactType == "video") &&
			(artifact.PreviewURL != "" || artifact.DownloadURL != "" || strings.HasPrefix(artifact.Content, "http")) {
			realMediaReady = true
		}
		items = append(items, gin.H{
			"artifact_id":   artifact.ID,
			"name":          artifact.Name,
			"artifact_type": artifact.ArtifactType,
			"format":        artifact.Format,
			"content":       limitRunes(artifact.Content, 12000),
			"content_json":  artifact.ContentJSON,
			"preview_url":   artifact.PreviewURL,
			"download_url":  artifact.DownloadURL,
			"created_at":    artifact.CreatedAt,
		})
	}
	response.OK(c, gin.H{
		"workflow_id":      workflow.ID,
		"delivery_type":    workflow.DeliveryType,
		"real_media_ready": realMediaReady,
		"preview_mode":     defaultString(workflow.ResultPreviewMode, inferPreviewMode(workflow.DeliveryType)),
		"items":            items,
		"total":            len(items),
	})
}

func (h *Handler) userWorkflow(c *gin.Context) (model.Workflow, bool) {
	workflowID, err := paramUint(c, "id")
	if err != nil || workflowID == 0 {
		response.Error(c, 400, "invalid workflow id")
		return model.Workflow{}, false
	}
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return model.Workflow{}, false
	}
	return workflow, true
}

func resolveDisplayMode(workflow model.Workflow) string {
	mode := defaultString(workflow.DisplayMode, "auto")
	if mode != "auto" {
		return mode
	}
	hint := strings.ToLower(strings.Join([]string{
		workflow.DeliveryType,
		workflow.Title,
		workflow.Description,
		workflow.OriginalRequirement,
	}, " "))
	switch {
	case strings.Contains(hint, "code_project") ||
		strings.Contains(hint, "vibe_coding") ||
		strings.Contains(hint, "vibe coding") ||
		strings.Contains(hint, "code") ||
		strings.Contains(hint, "代码") ||
		strings.Contains(hint, "项目开发") ||
		strings.Contains(hint, "源码") ||
		strings.Contains(hint, "前端") ||
		strings.Contains(hint, "后端"):
		return "coding"
	case strings.Contains(hint, "image_result") ||
		strings.Contains(hint, "video_result") ||
		strings.Contains(hint, "image") ||
		strings.Contains(hint, "video") ||
		strings.Contains(hint, "图片") ||
		strings.Contains(hint, "图像") ||
		strings.Contains(hint, "画面") ||
		strings.Contains(hint, "视频") ||
		strings.Contains(hint, "分镜") ||
		strings.Contains(hint, "配音"):
		return "media"
	case strings.Contains(hint, "document_result") ||
		strings.Contains(hint, "document") ||
		strings.Contains(hint, "文档") ||
		strings.Contains(hint, "markdown") ||
		strings.Contains(hint, "pdf"):
		return "document"
	default:
		return "debug"
	}
}

func inferPreviewMode(deliveryType string) string {
	switch {
	case deliveryType == "code_project" || strings.Contains(deliveryType, "code"):
		return "file_tree"
	case deliveryType == "image_result" || strings.Contains(deliveryType, "image"):
		return "image_gallery"
	case deliveryType == "video_result" || strings.Contains(deliveryType, "video"):
		return "video_player"
	case deliveryType == "document_result" || strings.Contains(deliveryType, "document"):
		return "markdown_preview"
	default:
		return "mixed"
	}
}

func displayNodeSummary(nodes []model.WorkflowNode) gin.H {
	if len(nodes) == 0 {
		return gin.H{}
	}
	pick := nodes[0]
	for _, node := range nodes {
		if node.Status == "running" || node.Status == "waiting_user" || node.Status == "blocked" || node.Status == "failed" {
			pick = node
			break
		}
		if pick.Status == "completed" && node.Status == "pending" {
			pick = node
		}
	}
	return gin.H{
		"id":             pick.ID,
		"title":          pick.Title,
		"description":    pick.Description,
		"status":         pick.Status,
		"executor_type":  pick.ExecutorType,
		"generated_by":   pick.GeneratedBy,
		"external_trace": pick.ExternalTraceID,
		"updated_at":     pick.UpdatedAt,
	}
}

func workflowWorkspaceSummary(workflow model.Workflow) gin.H {
	pathValue := workflow.LocalWorkspacePath
	if pathValue == "" {
		pathValue = workflow.ExternalWorkspacePath
	}
	mode := "none"
	if pathValue != "" {
		mode = "local_folder"
	}
	return gin.H{
		"mode":          mode,
		"path":          pathValue,
		"local_path":    workflow.LocalWorkspacePath,
		"external_path": workflow.ExternalWorkspacePath,
		"openable":      workflow.DeliveryOpenMode == "open_folder" || workflow.DeliveryOpenMode == "both",
	}
}

func validDisplayMode(value string) bool {
	switch value {
	case "auto", "coding", "media", "document", "debug":
		return true
	default:
		return false
	}
}

func validResultPreviewMode(value string) bool {
	switch value {
	case "file_tree", "image_gallery", "video_player", "markdown_preview", "mixed":
		return true
	default:
		return false
	}
}

func codeArtifactTypes() []string {
	return []string{"code_file", "code_patch", "code_zip", "readme", "api_doc", "database_design", "deployment_doc", "test_case"}
}

func mediaArtifactTypes() []string {
	return []string{"image", "prompt", "negative_prompt", "image_params", "image_variation", "video", "storyboard", "video_script", "voiceover", "shot_prompt", "video_params"}
}

func normalizeArtifactPath(name string) string {
	value := strings.TrimSpace(strings.ReplaceAll(name, "\\", "/"))
	if value == "" {
		return "artifact.txt"
	}
	return strings.TrimPrefix(path.Clean(value), "/")
}

func limitRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "..."
}

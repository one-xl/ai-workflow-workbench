package handler

import (
	"ai-workflow-workbench/backend/internal/dto"
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) AnalyzeWorkflow(c *gin.Context) {
	var req dto.AnalyzeWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	data, err := h.Service.AnalyzeWorkflow(c.Request.Context(), userID(c), req)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.OK(c, data)
}

func (h *Handler) ListWorkflows(c *gin.Context) {
	var items []model.Workflow
	h.Service.DB.Where("user_id = ?", userID(c)).Order("created_at desc").Find(&items)
	response.OK(c, items)
}

func (h *Handler) GetWorkflow(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uID := userID(c)
	var workflow model.Workflow
	var nodes []model.WorkflowNode
	var edges []model.WorkflowEdge
	if err := h.Service.DB.Where("user_id = ?", uID).First(&workflow, id).Error; err != nil {
		response.Error(c, 404, "工作流不存在")
		return
	}
	h.Service.DB.Where("workflow_id = ?", id).Order("order_index asc").Find(&nodes)
	h.Service.DB.Where("workflow_id = ?", id).Find(&edges)
	response.OK(c, dto.WorkflowDetail{Workflow: workflow, Nodes: nodes, Edges: edges})
}

func (h *Handler) DeleteWorkflow(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uID := userID(c)
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", uID).First(&workflow, id).Error; err != nil {
		response.Error(c, 404, "工作流不存在")
		return
	}
	h.Service.DB.Where("workflow_id = ?", id).Delete(&model.WorkflowNode{})
	h.Service.DB.Where("workflow_id = ?", id).Delete(&model.WorkflowEdge{})
	h.Service.DB.Where("workflow_id = ?", id).Delete(&model.ExecutionLog{})
	h.Service.DB.Where("workflow_id = ?", id).Delete(&model.Artifact{})
	h.Service.DB.Delete(&model.Workflow{}, id)
	response.OK(c, gin.H{"deleted": true})
}

func (h *Handler) RunWorkflow(c *gin.Context) {
	id, _ := paramUint(c, "id")
	if err := h.Service.RunWorkflow(c.Request.Context(), userID(c), id); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.OK(c, gin.H{"status": "completed"})
}

func (h *Handler) CancelWorkflow(c *gin.Context) {
	id, _ := paramUint(c, "id")
	canceled := h.Service.CancelWorkflow(id)
	response.OK(c, gin.H{"canceled": canceled})
}

func (h *Handler) GetProgress(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uID := userID(c)
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", uID).First(&workflow, id).Error; err != nil {
		response.Error(c, 404, "工作流不存在")
		return
	}
	snapshot, err := h.Service.ProgressSnapshot(id)
	if err != nil {
		response.Error(c, 404, "工作流不存在")
		return
	}
	response.OK(c, snapshot)
}

func (h *Handler) WorkflowEvents(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uID := userID(c)
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", uID).First(&workflow, id).Error; err != nil {
		response.Error(c, 404, "工作流不存在")
		return
	}
	snapshot, err := h.Service.ProgressSnapshot(id)
	if err != nil {
		response.Error(c, 404, "工作流不存在")
		return
	}

	events := h.Service.SubscribeWorkflow(id)
	defer h.Service.UnsubscribeWorkflow(id, events)

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	c.SSEvent("snapshot", snapshot)
	c.Writer.Flush()

	for {
		select {
		case <-c.Request.Context().Done():
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			c.SSEvent(event.Type, event.Data)
			c.Writer.Flush()
		}
	}
}

func (h *Handler) ExportWorkflow(c *gin.Context) {
	id, _ := paramUint(c, "id")
	format := c.DefaultQuery("format", "markdown")
	contentType, body, err := h.Service.Export(userID(c), id, format)
	if err != nil {
		response.Error(c, 404, err.Error())
		return
	}
	c.Header("Content-Type", contentType)
	c.String(200, body)
}

package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListExecutionLogs(c *gin.Context) {
	uID := userID(c)
	var items []model.ExecutionLog
	// Filter by workflows owned by the user
	q := h.Service.DB.Joins("JOIN workflows ON workflows.id = execution_logs.workflow_id").
		Where("workflows.user_id = ?", uID).
		Order("execution_logs.created_at desc")

	if workflowID := c.Query("workflow_id"); workflowID != "" {
		q = q.Where("execution_logs.workflow_id = ?", workflowID)
	}
	if status := c.Query("status"); status != "" {
		q = q.Where("execution_logs.status = ?", status)
	}
	q.Limit(200).Find(&items)
	response.OK(c, items)
}

func (h *Handler) ListWorkflowExecutionLogs(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uID := userID(c)
	// Verify workflow ownership
	var workflow model.Workflow
	if err := h.Service.DB.Where("id = ? AND user_id = ?", id, uID).First(&workflow).Error; err != nil {
		response.Error(c, 403, "无权访问该工作流日志")
		return
	}
	var items []model.ExecutionLog
	h.Service.DB.Where("workflow_id = ?", id).Order("created_at desc").Find(&items)
	response.OK(c, items)
}

func (h *Handler) ListNodeExecutionLogs(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	uID := userID(c)

	var workflow model.Workflow
	if err := h.Service.DB.Where("id = ? AND user_id = ?", workflowID, uID).First(&workflow).Error; err != nil {
		response.Error(c, 403, "无权访问该节点日志")
		return
	}

	var items []model.ExecutionLog
	h.Service.DB.Where("workflow_id = ? AND node_id = ?", workflowID, nodeID).Order("created_at desc").Find(&items)
	response.OK(c, items)
}

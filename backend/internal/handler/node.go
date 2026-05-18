package handler

import (
	"ai-workflow-workbench/backend/internal/dto"
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListNodes(c *gin.Context) {
	id, _ := paramUint(c, "id")
	showDeleted := c.Query("show_deleted") == "true"
	var nodes []model.WorkflowNode
	q := h.Service.DB.Where("workflow_id = ?", id)
	if !showDeleted {
		q = q.Where("deleted_at IS NULL")
	}
	q.Order("order_index asc").Find(&nodes)
	response.OK(c, nodes)
}

func (h *Handler) GetNode(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	var node model.WorkflowNode
	if err := h.Service.DB.Where("workflow_id = ?", workflowID).First(&node, nodeID).Error; err != nil {
		response.Error(c, 404, "节点不存在")
		return
	}
	response.OK(c, node)
}

func (h *Handler) UpdateNode(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	var node model.WorkflowNode
	if err := h.Service.DB.Where("workflow_id = ?", workflowID).First(&node, nodeID).Error; err != nil {
		response.Error(c, 404, "节点不存在")
		return
	}
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	updates := map[string]interface{}{}
	for jsonKey, dbKey := range map[string]string{
		"title":                      "title",
		"description":                "description",
		"prompt":                     "prompt",
		"input":                      "input",
		"status":                     "status",
		"output":                     "output",
		"output_summary":             "output_summary",
		"context_digest":             "context_digest",
		"contract_check_result_json": "contract_check_result_json",
		"preferred_provider_id":      "preferred_provider_id",
		"preferred_model_item_id":    "preferred_model_item_id",
		"orchestrator_agent_label":   "orchestrator_agent_label",
		"executor_type":              "executor_type",
		"executor_source":            "executor_source",
		"external_executor_name":     "external_executor_name",
		"external_task_id":           "external_task_id",
		"external_trace_id":          "external_trace_id",
		"generated_by":               "generated_by",
		"output_origin":              "output_origin",
		"output_validation_status":   "output_validation_status",
		"artifact_type":              "artifact_type",
		"expected_delivery_type":     "expected_delivery_type",
	} {
		if value, ok := req[jsonKey]; ok {
			updates[dbKey] = value
		}
	}
	if len(updates) > 0 {
		h.Service.DB.Model(&node).Updates(updates)
	}
	h.Service.DB.First(&node, nodeID)
	response.OK(c, node)
}

func (h *Handler) UpdateNodePosition(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	var req dto.PositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	h.Service.DB.Model(&model.WorkflowNode{}).Where("workflow_id = ? AND id = ?", workflowID, nodeID).Updates(map[string]interface{}{"x_position": req.XPosition, "y_position": req.YPosition})
	response.OK(c, gin.H{"saved": true})
}

func (h *Handler) DecomposeNode(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	nodes, err := h.Service.DecomposeNode(c.Request.Context(), userID(c), workflowID, nodeID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.OK(c, nodes)
}

func (h *Handler) RunNode(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	node, err := h.Service.RunNode(c.Request.Context(), userID(c), workflowID, nodeID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.OK(c, node)
}

func (h *Handler) SkipNode(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	node, err := h.Service.SkipNode(userID(c), workflowID, nodeID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.OK(c, node)
}

package handler

import (
	"ai-workflow-workbench/backend/internal/dto"
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListNodes(c *gin.Context) {
	id, _ := paramUint(c, "id")
	var nodes []model.WorkflowNode
	h.Service.DB.Where("workflow_id = ?", id).Order("order_index asc").Find(&nodes)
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
	var req model.WorkflowNode
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	h.Service.DB.Model(&node).Updates(map[string]interface{}{
		"title": req.Title, "description": req.Description, "prompt": req.Prompt,
		"input": req.Input, "status": req.Status, "output": req.Output,
	})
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

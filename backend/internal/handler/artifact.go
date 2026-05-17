package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type artifactWithNode struct {
	model.Artifact
	NodeTitle  string `json:"node_title"`
	NodeStatus string `json:"node_status"`
}

func (h *Handler) ListArtifacts(c *gin.Context) {
	workflowID, _ := paramUint(c, "workflow_id")
	var items []model.Artifact
	query := h.Service.DB.Where("user_id = ?", userID(c))
	if workflowID > 0 {
		query = query.Where("workflow_id = ?", workflowID)
	}
	query.Order("created_at desc").Find(&items)
	response.OK(c, items)
}

func (h *Handler) ListWorkflowArtifacts(c *gin.Context) {
	workflowID, err := paramUint(c, "id")
	if err != nil || workflowID == 0 {
		response.Error(c, 400, "invalid workflow id")
		return
	}
	var items []model.Artifact
	h.Service.DB.Where("user_id = ? AND workflow_id = ?", userID(c), workflowID).
		Order("created_at desc").Find(&items)

	nodeIDs := make(map[uint]bool)
	for _, a := range items {
		if a.NodeID != nil {
			nodeIDs[*a.NodeID] = true
		}
	}
	nodeMap := make(map[uint]model.WorkflowNode)
	if len(nodeIDs) > 0 {
		ids := make([]uint, 0, len(nodeIDs))
		for id := range nodeIDs {
			ids = append(ids, id)
		}
		var nodes []model.WorkflowNode
		h.Service.DB.Where("id IN ?", ids).Find(&nodes)
		for _, n := range nodes {
			nodeMap[n.ID] = n
		}
	}

	result := make([]artifactWithNode, 0, len(items))
	for _, a := range items {
		row := artifactWithNode{Artifact: a}
		if a.NodeID != nil {
			if n, ok := nodeMap[*a.NodeID]; ok {
				row.NodeTitle = n.Title
				row.NodeStatus = n.Status
			}
		}
		result = append(result, row)
	}

	var workflow model.Workflow
	h.Service.DB.Select("delivery_type", "delivery_status").First(&workflow, workflowID)

	response.OK(c, gin.H{
		"artifacts":       result,
		"delivery_type":   workflow.DeliveryType,
		"delivery_status": workflow.DeliveryStatus,
		"total":           len(result),
	})
}

func (h *Handler) GetArtifact(c *gin.Context) {
	id, _ := paramUint(c, "id")
	var item model.Artifact
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&item, id).Error; err != nil {
		response.Error(c, 404, "成果资产不存在")
		return
	}
	response.OK(c, item)
}

func (h *Handler) DownloadArtifact(c *gin.Context) {
	id, _ := paramUint(c, "id")
	var item model.Artifact
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&item, id).Error; err != nil {
		response.Error(c, 404, "成果资产不存在")
		return
	}

	ext := "txt"
	switch item.Format {
	case "markdown":
		ext = "md"
	case "json":
		ext = "json"
	case "python":
		ext = "py"
	case "javascript":
		ext = "js"
	case "go":
		ext = "go"
	case "diff":
		ext = "patch"
	}

	fileName := fmt.Sprintf("%s.%s", item.Name, ext)
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(item.Content))
}

func (h *Handler) DeleteArtifact(c *gin.Context) {
	id, _ := paramUint(c, "id")
	h.Service.DB.Where("user_id = ?", userID(c)).Delete(&model.Artifact{}, id)
	response.OK(c, gin.H{"deleted": true})
}

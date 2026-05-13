package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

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
	}

	c.Header("Content-Disposition", "attachment; filename="+item.Name+"."+ext)
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(item.Content))
}

func (h *Handler) DeleteArtifact(c *gin.Context) {
	id, _ := paramUint(c, "id")
	h.Service.DB.Where("user_id = ?", userID(c)).Delete(&model.Artifact{}, id)
	response.OK(c, gin.H{"deleted": true})
}

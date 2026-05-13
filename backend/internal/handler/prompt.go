package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListPromptTemplates(c *gin.Context) {
	var items []model.PromptTemplate
	h.Service.DB.Where("user_id = ?", userID(c)).Order("scene asc, created_at desc").Find(&items)
	response.OK(c, items)
}

func (h *Handler) CreatePromptTemplate(c *gin.Context) {
	var item model.PromptTemplate
	if err := c.ShouldBindJSON(&item); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	item.ID = 0
	item.UserID = userID(c)
	if item.Version == "" {
		item.Version = "v1"
	}
	if err := h.Service.DB.Create(&item).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.OK(c, item)
}

func (h *Handler) UpdatePromptTemplate(c *gin.Context) {
	id, _ := paramUint(c, "id")
	var item model.PromptTemplate
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&item, id).Error; err != nil {
		response.Error(c, 404, "模板不存在")
		return
	}
	var req model.PromptTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	h.Service.DB.Model(&item).Updates(map[string]interface{}{"name": req.Name, "scene": req.Scene, "content": req.Content, "version": req.Version})
	response.OK(c, item)
}

func (h *Handler) DeletePromptTemplate(c *gin.Context) {
	id, _ := paramUint(c, "id")
	h.Service.DB.Where("user_id = ?", userID(c)).Delete(&model.PromptTemplate{}, id)
	response.OK(c, gin.H{"deleted": true})
}

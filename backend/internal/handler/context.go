package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func (h *Handler) ListContexts(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var contexts []model.ProjectContext
	if err := h.Service.DB.Where("workflow_id = ?", uint(workflowID)).Find(&contexts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, contexts)
}

func (h *Handler) GetContext(c *gin.Context) {
	contextID, _ := strconv.ParseUint(c.Param("context_id"), 10, 64)
	var ctx model.ProjectContext
	if err := h.Service.DB.First(&ctx, uint(contextID)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Context not found"})
		return
	}
	c.JSON(http.StatusOK, ctx)
}

func (h *Handler) CreateContext(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		ContextType string `json:"context_type"`
		Scope       string `json:"scope"`
		Key         string `json:"key"`
		ValueJSON   string `json:"value_json"`
		IsLocked    bool   `json:"is_locked"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.Service.Context.SaveContext(uint(workflowID), req.ContextType, req.Scope, req.Key, req.ValueJSON, req.IsLocked, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Context created"})
}

func (h *Handler) UpdateContext(c *gin.Context) {
	contextID, _ := strconv.ParseUint(c.Param("context_id"), 10, 64)
	var req struct {
		ValueJSON string `json:"value_json"`
		Reason    string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var ctx model.ProjectContext
	if err := h.Service.DB.First(&ctx, uint(contextID)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Context not found"})
		return
	}

	if ctx.IsLocked {
		if req.Reason == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Reason required for updating locked context"})
			return
		}
		err := h.Service.Contract.UpdateLockedContext(uint(contextID), req.ValueJSON, req.Reason, "user")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		ctx.ValueJSON = req.ValueJSON
		ctx.Version++
		if err := h.Service.DB.Save(&ctx).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Context updated"})
}

func (h *Handler) LockContext(c *gin.Context) {
	contextID, _ := strconv.ParseUint(c.Param("context_id"), 10, 64)
	if err := h.Service.Contract.LockContext(uint(contextID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Context locked"})
}

func (h *Handler) UnlockContext(c *gin.Context) {
	contextID, _ := strconv.ParseUint(c.Param("context_id"), 10, 64)
	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Reason == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Reason required for unlocking"})
		return
	}

	if err := h.Service.Contract.UnlockContext(uint(contextID), req.Reason, "user"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Context unlocked"})
}

func (h *Handler) ListContracts(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var contexts []model.ProjectContext
	if err := h.Service.DB.Where("workflow_id = ? AND is_locked = ?", uint(workflowID), true).Find(&contexts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, contexts)
}

func (h *Handler) CheckContractConsistency(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	result, err := h.Service.Contract.CheckContractConsistency(uint(workflowID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

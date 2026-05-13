package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func (h *Handler) GetMinimalContext(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	nodeID, _ := strconv.ParseUint(c.Param("node_id"), 10, 64)
	
	pack, err := h.Service.ContextDisclosure.BuildMinimalContextPack(uint(workflowID), uint(nodeID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, pack)
}

func (h *Handler) RequestContext(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	nodeID, _ := strconv.ParseUint(c.Param("node_id"), 10, 64)
	
	var req model.ContextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pack, err := h.Service.ContextDisclosure.RequestMoreContext(uint(workflowID), uint(nodeID), req)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, pack)
}

func (h *Handler) ListNodeDisclosures(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	nodeID, _ := strconv.ParseUint(c.Param("node_id"), 10, 64)
	
	var logs []model.ContextDisclosureLog
	h.Service.DB.Where("workflow_id = ? AND node_id = ?", uint(workflowID), uint(nodeID)).Find(&logs)
	c.JSON(http.StatusOK, logs)
}

func (h *Handler) ListWorkflowContextRequests(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	
	var requests []model.ContextRequest
	h.Service.DB.Where("workflow_id = ?", uint(workflowID)).Find(&requests)
	c.JSON(http.StatusOK, requests)
}

func (h *Handler) ApproveContextRequest(c *gin.Context) {
	requestID, _ := strconv.ParseUint(c.Param("request_id"), 10, 64)
	
	if err := h.Service.DB.Model(&model.ContextRequest{}).Where("id = ?", uint(requestID)).Update("status", "approved").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Request approved"})
}

func (h *Handler) RejectContextRequest(c *gin.Context) {
	requestID, _ := strconv.ParseUint(c.Param("request_id"), 10, 64)
	
	if err := h.Service.DB.Model(&model.ContextRequest{}).Where("id = ?", uint(requestID)).Update("status", "rejected").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Request rejected"})
}

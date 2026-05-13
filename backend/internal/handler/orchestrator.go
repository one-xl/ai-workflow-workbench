package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func (h *Handler) OrchestratorPlan(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	userID := c.MustGet("userID").(uint)
	decision, err := h.Service.Orchestrator.PlanNextAction(c.Request.Context(), userID, uint(workflowID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, decision)
}

func (h *Handler) OrchestratorRunNode(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	nodeID, _ := strconv.ParseUint(c.Param("node_id"), 10, 64)
	userID := c.MustGet("userID").(uint)
	
	node, err := h.Service.Orchestrator.RunNodeWithOrchestrator(c.Request.Context(), userID, uint(workflowID), uint(nodeID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, node)
}

func (h *Handler) OrchestratorRunWorkflow(c *gin.Context) {
	// For now, this is a placeholder. 
	// Real implementation would loop through nodes and call RunNodeWithOrchestrator
	c.JSON(http.StatusNotImplemented, gin.H{"error": "Run entire workflow with orchestrator not fully implemented yet"})
}

func (h *Handler) ListOrchestratorDecisions(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var decisions []model.OrchestratorDecision
	if err := h.Service.DB.Where("workflow_id = ?", uint(workflowID)).Order("created_at desc").Find(&decisions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, decisions)
}

func (h *Handler) GetAgentState(c *gin.Context) {
	workflowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var state model.AgentState
	err := h.Service.DB.Where("workflow_id = ?", uint(workflowID)).First(&state).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent state not found"})
		return
	}
	c.JSON(http.StatusOK, state)
}

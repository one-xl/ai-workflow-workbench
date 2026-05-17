package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrchestratorConfigRequest struct {
	ProviderID  string `json:"orchestrator_provider_id"`
	ModelItemID string `json:"orchestrator_model_item_id"`
	Model       string `json:"orchestrator_model"`
	AgentLabel  string `json:"orchestrator_agent_label"`
}

func (h *Handler) OrchestratorPlan(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	uid := userID(c)
	decision, err := h.Service.Orchestrator.PlanNextAction(c.Request.Context(), uid, workflowID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, decision)
}

func (h *Handler) OrchestratorRunNode(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	uid := userID(c)

	node, err := h.Service.Orchestrator.RunNodeWithOrchestrator(c.Request.Context(), uid, workflowID, nodeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, node)
}

func (h *Handler) OrchestratorRunWorkflow(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uid := userID(c)
	if err := h.Service.Orchestrator.RunWorkflowWithOrchestrator(c.Request.Context(), uid, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "completed"})
}

func (h *Handler) ListOrchestratorDecisions(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var decisions []model.OrchestratorDecision
	if err := h.Service.DB.Where("workflow_id = ?", workflowID).Order("created_at desc").Find(&decisions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, decisions)
}

func (h *Handler) GetAgentState(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var state model.AgentState
	err := h.Service.DB.Where("workflow_id = ?", workflowID).First(&state).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent state not found"})
		return
	}
	c.JSON(http.StatusOK, state)
}

func (h *Handler) UpdateOrchestratorConfig(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "工作流不存在")
		return
	}

	var req OrchestratorConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	if err := h.Service.DB.Model(&workflow).Updates(map[string]interface{}{
		"orchestrator_provider_id":   req.ProviderID,
		"orchestrator_model_item_id": req.ModelItemID,
		"orchestrator_model":         req.Model,
		"orchestrator_agent_label":   req.AgentLabel,
	}).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.Service.DB.First(&workflow, workflowID)
	response.OK(c, workflow)
}

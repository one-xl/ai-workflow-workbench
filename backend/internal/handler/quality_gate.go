package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"
	"fmt"
	"github.com/gin-gonic/gin"
)

func (h *Handler) RunQualityGate(c *gin.Context) {
	workflowID, err := paramUint(c, "id")
	if err != nil {
		response.Error(c, 400, "invalid workflow id")
		return
	}

	// Verify workflow belongs to user
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return
	}

	result, issues, err := h.Service.QualityGate.RunQualityGate(workflowID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	response.OK(c, gin.H{
		"result": result,
		"issues": issues,
	})
}

func (h *Handler) GetLatestQualityGate(c *gin.Context) {
	workflowID, err := paramUint(c, "id")
	if err != nil {
		response.Error(c, 400, "invalid workflow id")
		return
	}

	// Verify workflow belongs to user
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return
	}

	result, err := h.Service.QualityGate.GetLatestResult(workflowID)
	if err != nil {
		response.Error(c, 404, "no quality gate result found")
		return
	}

	issues, _ := h.Service.QualityGate.GetIssues(result.ID)
	response.OK(c, gin.H{
		"result": result,
		"issues": issues,
	})
}

func (h *Handler) GetQualityGateIssues(c *gin.Context) {
	workflowID, err := paramUint(c, "id")
	if err != nil {
		response.Error(c, 400, "invalid workflow id")
		return
	}

	// Verify workflow belongs to user
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return
	}

	result, err := h.Service.QualityGate.GetLatestResult(workflowID)
	if err != nil {
		// Return empty if no result exists
		response.OK(c, gin.H{"issues": []model.QualityGateIssue{}})
		return
	}

	issues, _ := h.Service.QualityGate.GetIssues(result.ID)
	response.OK(c, gin.H{"issues": issues})
}

func (h *Handler) ForcePassQualityGate(c *gin.Context) {
	workflowID, err := paramUint(c, "id")
	if err != nil {
		response.Error(c, 400, "invalid workflow id")
		return
	}

	// Verify workflow belongs to user
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return
	}

	var req struct {
		ResultID uint   `json:"result_id"`
		Reason   string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	if req.ResultID == 0 {
		// Get latest result
		result, err := h.Service.QualityGate.GetLatestResult(workflowID)
		if err != nil {
			response.Error(c, 404, "no quality gate result found, run quality gate first")
			return
		}
		req.ResultID = result.ID
	}

	if req.Reason == "" {
		response.Error(c, 400, "force reason is required")
		return
	}

	forcedBy := fmt.Sprintf("user_%d", userID(c))

	if err := h.Service.QualityGate.ForcePass(req.ResultID, req.Reason, forcedBy); err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	// Audit event
	h.saveExternalEvent(workflowID, nil, "quality_gate_force_passed",
		fmt.Sprintf("Quality gate force passed: %s", req.Reason), "", nil)

	response.OK(c, gin.H{"force_passed": true})
}

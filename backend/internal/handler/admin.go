package handler

import (
	"ai-workflow-workbench/backend/internal/dto"
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetSystemStats(c *gin.Context) {
	var stats dto.SystemStats

	h.Service.DB.Model(&model.User{}).Count(&stats.TotalUsers)
	h.Service.DB.Model(&model.Workflow{}).Count(&stats.TotalWorkflows)
	h.Service.DB.Model(&model.WorkflowNode{}).Count(&stats.TotalNodes)
	h.Service.DB.Model(&model.ExecutionLog{}).Count(&stats.TotalLogs)
	h.Service.DB.Model(&model.Artifact{}).Count(&stats.TotalArtifacts)
	h.Service.DB.Model(&model.Workflow{}).Where("status = ?", "running").Count(&stats.ActiveWorkflows)

	// Token usage
	h.Service.DB.Model(&model.ExecutionLog{}).Select("SUM(token_usage)").Row().Scan(&stats.TotalTokens)

	// Success rate from logs
	var totalLogs, successLogs int64
	h.Service.DB.Model(&model.ExecutionLog{}).Count(&totalLogs)
	h.Service.DB.Model(&model.ExecutionLog{}).Where("status = ?", "completed").Count(&successLogs)
	if totalLogs > 0 {
		stats.SuccessRate = float64(successLogs) / float64(totalLogs) * 100
	}

	response.OK(c, stats)
}

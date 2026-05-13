package handler

import (
	"ai-workflow-workbench/backend/internal/dto"
	tokenestimate "ai-workflow-workbench/backend/internal/token"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) EstimateTokens(c *gin.Context) {
	var req dto.TokenEstimateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	result, err := tokenestimate.Estimate(req)
	if err != nil {
		response.Error(c, 500, "token 预估失败："+err.Error())
		return
	}
	response.OK(c, result)
}

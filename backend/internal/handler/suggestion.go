package handler

import (
	"ai-workflow-workbench/backend/internal/service"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

func (h *Handler) SuggestNextAction(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var req service.SuggestNextActionRequest
	_ = c.ShouldBindJSON(&req)

	suggestion, err := h.Service.Suggestion.SuggestNextAction(userID(c), workflowID, req.SelectedNodeID)
	if err != nil {
		response.Error(c, 404, err.Error())
		return
	}
	response.OK(c, suggestion)
}

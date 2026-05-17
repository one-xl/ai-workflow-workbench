package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) MPHealth(c *gin.Context) {
	if h.Service.LLM.Mode != "remote" || h.Service.LLM.ModelPlungerClient == nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Model Plunger mode is not remote or not configured"})
		return
	}
	err := h.Service.LLM.ModelPlungerClient.Health(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "ok"})
}

func (h *Handler) MPListProviders(c *gin.Context) {
	if h.Service.LLM.Mode != "remote" || h.Service.LLM.ModelPlungerClient == nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Model Plunger mode is not remote"})
		return
	}
	res, err := h.Service.LLM.ModelPlungerClient.ListProviders(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res})
}

func (h *Handler) MPListModels(c *gin.Context) {
	id := c.Param("id")
	res, err := h.Service.LLM.ModelPlungerClient.ListModels(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res})
}

func (h *Handler) MPTestProvider(c *gin.Context) {
	id := c.Param("id")
	var req interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	res, err := h.Service.LLM.ModelPlungerClient.TestProvider(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res})
}

func (h *Handler) MPSelectModel(c *gin.Context) {
	var req interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	res, err := h.Service.LLM.ModelPlungerClient.SelectModelRaw(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res})
}

func (h *Handler) MPChatCompletion(c *gin.Context) {
	var req interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	res, err := h.Service.LLM.ModelPlungerClient.ChatCompletionRaw(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res})
}

func (h *Handler) MPGenerateConfig(c *gin.Context) {
	var req interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	res, err := h.Service.LLM.ModelPlungerClient.GenerateConfig(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res})
}

func (h *Handler) MPListModelCallLogs(c *gin.Context) {
	res, err := h.Service.LLM.ModelPlungerClient.ListModelCallLogs(c.Request.Context(), c.Request.URL.Query())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res})
}

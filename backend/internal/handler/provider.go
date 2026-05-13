package handler

import (
	"ai-workflow-workbench/backend/internal/dto"
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/security"
	"ai-workflow-workbench/backend/pkg/response"
	"fmt"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ListProviders(c *gin.Context) {
	var items []model.ModelProvider
	h.Service.DB.Where("user_id = ?", userID(c)).Order("created_at desc").Find(&items)
	response.OK(c, items)
}

func (h *Handler) CreateProvider(c *gin.Context) {
	var req dto.ProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	if err := security.ValidateProviderURL(req.ProviderType, req.BaseURL); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	encrypted, err := security.Encrypt(h.Service.Config.AESSecret, req.APIKey)
	if err != nil {
		response.Error(c, 500, "API Key 加密失败")
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	uID := userID(c)
	item := model.ModelProvider{
		UserID: uID, Name: req.Name, ProviderType: req.ProviderType,
		BaseURL: req.BaseURL, APIKeyEncrypted: encrypted, DefaultModel: req.DefaultModel,
		EndpointPath: defaultEndpoint(req.EndpointPath), IsActive: active,
	}
	if err := h.Service.DB.Create(&item).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.OK(c, item)
}

func (h *Handler) UpdateProvider(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uID := userID(c)
	var item model.ModelProvider
	if err := h.Service.DB.Where("user_id = ?", uID).First(&item, id).Error; err != nil {
		response.Error(c, 404, "模型平台不存在")
		return
	}
	var req dto.ProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	if err := security.ValidateProviderURL(req.ProviderType, req.BaseURL); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	updates := map[string]interface{}{
		"name": req.Name, "provider_type": req.ProviderType, "base_url": req.BaseURL,
		"default_model": req.DefaultModel, "endpoint_path": defaultEndpoint(req.EndpointPath),
	}
	if req.APIKey != "" {
		encrypted, err := security.Encrypt(h.Service.Config.AESSecret, req.APIKey)
		if err != nil {
			response.Error(c, 500, "API Key 加密失败")
			return
		}
		updates["api_key_encrypted"] = encrypted
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	h.Service.DB.Model(&item).Updates(updates)
	h.Service.DB.First(&item, id)
	response.OK(c, item)
}

func (h *Handler) DeleteProvider(c *gin.Context) {
	id, _ := paramUint(c, "id")
	h.Service.DB.Where("user_id = ?", userID(c)).Delete(&model.ModelProvider{}, id)
	response.OK(c, gin.H{"deleted": true})
}

func (h *Handler) TestProvider(c *gin.Context) {
	id, _ := paramUint(c, "id")
	provider, apiKey, err := h.Service.ProviderForHandler(userID(c), id)
	if err != nil {
		response.Error(c, 404, "模型平台不存在")
		return
	}
	if err := h.Service.LLM.Test(c.Request.Context(), provider.BaseURL, provider.EndpointPath, apiKey, provider.DefaultModel); err != nil {
		response.Error(c, 500, "连通性测试失败："+security.SanitizeText(err.Error()))
		return
	}
	response.OK(c, gin.H{"ok": true, "message": "模型连通性正常"})
}

func (h *Handler) GenerateProviderConfig(c *gin.Context) {
	id, _ := paramUint(c, "id")
	var req dto.GenerateConfigRequest
	_ = c.ShouldBindJSON(&req)
	var p model.ModelProvider
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&p, id).Error; err != nil {
		response.Error(c, 404, "模型平台不存在")
		return
	}

	tool := req.Tool
	if tool == "" {
		tool = "cursor"
	}

	var config string
	switch tool {
	case "cursor":
		config = fmt.Sprintf(`// Cursor Custom Model Settings
{
  "model": "%s",
  "baseUrl": "%s",
  "apiKey": "PASTE_YOUR_API_KEY_HERE",
  "isCustom": true
}`, p.DefaultModel, p.BaseURL)
	case "continue":
		config = fmt.Sprintf(`// Continue config.json snippet
{
  "title": "%s",
  "provider": "openai",
  "model": "%s",
  "apiKey": "PASTE_YOUR_API_KEY_HERE",
  "apiBase": "%s"
}`, p.Name, p.DefaultModel, p.BaseURL)
	case "openwebui":
		config = fmt.Sprintf(`# Open WebUI Connection Settings
URL: %s
Model: %s
Key: (填入你的 API Key)
注意：Open WebUI 通常在「设置 -> 外部连接 -> OpenAI API」中配置。`, p.BaseURL, p.DefaultModel)
	default:
		config = fmt.Sprintf(`{
  "tool": "%s",
  "base_url": "%s",
  "model": "%s",
  "api_key": "请在工具中填入真实 API Key",
  "note": "本配置片段不会返回数据库中的密钥"
}`, tool, p.BaseURL, p.DefaultModel)
	}

	response.OK(c, gin.H{"config": config})
}

func defaultEndpoint(v string) string {
	if v == "" {
		return "/v1/chat/completions"
	}
	return v
}

package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/security"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuthRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Register(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	hashed, _ := security.HashPassword(req.Password)
	user := model.User{
		Username:          req.Username,
		PasswordEncrypted: hashed,
	}

	if err := h.Service.DB.Create(&user).Error; err != nil {
		response.Error(c, 400, "用户名已存在")
		return
	}

	token, _ := security.GenerateToken(user.ID, h.Service.Config.JWTSecret)
	response.OK(c, gin.H{"token": token, "username": user.Username})
}

func (h *Handler) Login(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	var user model.User
	if err := h.Service.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		response.Error(c, 401, "用户名或密码错误")
		return
	}

	if !security.CheckPasswordHash(req.Password, user.PasswordEncrypted) {
		response.Error(c, 401, "用户名或密码错误")
		return
	}

	token, _ := security.GenerateToken(user.ID, h.Service.Config.JWTSecret)
	response.OK(c, gin.H{"token": token, "username": user.Username})
}

func (h *Handler) Me(c *gin.Context) {
	userID := c.GetUint("user_id")
	var user model.User
	h.Service.DB.First(&user, userID)
	response.OK(c, user)
}

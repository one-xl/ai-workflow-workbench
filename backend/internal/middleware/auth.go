package middleware

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/security"
	"strings"

	"github.com/gin-gonic/gin"
)

func Auth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, gin.H{"message": "未登录"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(401, gin.H{"message": "认证格式错误"})
			c.Abort()
			return
		}

		userID, err := security.ValidateToken(parts[1], jwtSecret)
		if err != nil {
			c.JSON(401, gin.H{"message": "会话已过期或无效"})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}

// LocalUser is kept for backward compatibility but should be migrated to Auth
func LocalUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", model.LocalUserID)
		c.Next()
	}
}

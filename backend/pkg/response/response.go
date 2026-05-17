package response

import "github.com/gin-gonic/gin"

type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(200, Body{Code: 0, Message: "ok", Data: data})
}

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, Body{Code: status, Message: message})
}

// ErrorDetail returns an error response with additional structured detail fields.
func ErrorDetail(c *gin.Context, status int, message string, detail map[string]interface{}) {
	body := gin.H{"code": status, "message": message}
	for k, v := range detail {
		body[k] = v
	}
	c.JSON(status, body)
}

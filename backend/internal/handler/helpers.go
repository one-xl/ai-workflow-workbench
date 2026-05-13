package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func paramUint(c *gin.Context, name string) (uint, error) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(v), err
}

func userID(c *gin.Context) uint {
	v, _ := c.Get("user_id")
	if id, ok := v.(uint); ok {
		return id
	}
	return 0
}

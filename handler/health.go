package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h Handler) HealthHandler(c *gin.Context) {
	if err := h.DB.Ping(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"status": "OK",
	})
}

package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthHdl interface {
	Health(c *gin.Context)
}

type healthHdl struct{}

func NewHealthHdl() HealthHdl {
	return &healthHdl{}
}

func (h healthHdl) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Service is healthy",
	})
}

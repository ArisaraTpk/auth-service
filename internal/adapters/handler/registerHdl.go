package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"net/http"
	"os"
	"simple-gateway/internal/core/domains"
)

type RegisterHdl interface {
	Register(c *gin.Context)
}

type registerHdl struct {
	svc domains.RegisterSvc
}

func NewRegisterHdl(svc domains.RegisterSvc) RegisterHdl {
	return &registerHdl{
		svc: svc,
	}
}

func (h registerHdl) Register(c *gin.Context) {
	l := zerolog.New(os.Stdout).With().Timestamp().Logger()

	var req domains.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": err.Error(),
		})
		return
	}
	res, err := h.svc.Execute(req, c, l)
	if err != nil {
		c.JSON(err.GetCode(), gin.H{
			"errors": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

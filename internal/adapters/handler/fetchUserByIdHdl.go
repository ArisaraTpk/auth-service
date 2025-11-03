package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"net/http"
	"os"
	"simple-gateway/internal/core/domains"
)

type FetchUserByIdHdl interface {
	FetchUserById(c *gin.Context)
}

type fetchUserByIdHdl struct {
	svc domains.FetchUserByIdSvc
}

func NewFetchUserByIdHdl(svc domains.FetchUserByIdSvc) FetchUserByIdHdl {
	return &fetchUserByIdHdl{
		svc: svc,
	}
}

func (h fetchUserByIdHdl) FetchUserById(c *gin.Context) {
	l := zerolog.New(os.Stdout).With().Timestamp().Logger()

	userID := c.Param("id")
	req := domains.FetchUserByIdReq{
		UserID: userID,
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

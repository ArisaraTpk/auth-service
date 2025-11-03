package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"net/http"
	"os"
	"simple-gateway/internal/core/domains"
)

type FetchListUserHdl interface {
	FetchListUser(c *gin.Context)
}

type fetchListUserHdl struct {
	svc domains.FetchListUserSvc
}

func NewFetchListUserHdl(svc domains.FetchListUserSvc) FetchListUserHdl {
	return &fetchListUserHdl{
		svc: svc,
	}
}

func (h fetchListUserHdl) FetchListUser(c *gin.Context) {
	l := zerolog.New(os.Stdout).With().Timestamp().Logger()

	req := domains.FetchListUserReq{}

	res, err := h.svc.Execute(req, c, l)
	if err != nil {
		c.JSON(err.GetCode(), gin.H{
			"errors": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

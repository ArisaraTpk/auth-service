package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"net/http"
	"os"
	"simple-gateway/internal/core/domains"
)

type DeleteUserHdl interface {
	DeleteUser(c *gin.Context)
}

type deleteUserHdl struct {
	svc domains.DeleteUserSvc
}

func NewDeleteUserHdl(svc domains.DeleteUserSvc) DeleteUserHdl {
	return &deleteUserHdl{
		svc: svc,
	}
}

func (h deleteUserHdl) DeleteUser(c *gin.Context) {
	l := zerolog.New(os.Stdout).With().Timestamp().Logger()

	userID := c.Param("id")
	req := domains.DeleteUserReq{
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

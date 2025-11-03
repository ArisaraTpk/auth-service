package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"net/http"
	"os"
	"simple-gateway/internal/core/domains"
)

type UpdateUserHdl interface {
	UpdateUser(c *gin.Context)
}

type updateUserHdl struct {
	svc domains.UpdateUserSvc
}

func NewUpdateUserHdl(svc domains.UpdateUserSvc) UpdateUserHdl {
	return &updateUserHdl{
		svc: svc,
	}
}

func (h updateUserHdl) UpdateUser(c *gin.Context) {
	l := zerolog.New(os.Stdout).With().Timestamp().Logger()

	userID := c.Param("id")

	var req domains.UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errors": err.Error(),
		})
		return
	}

	// Set userID from URL parameter
	req.UserID = userID

	res, err := h.svc.Execute(req, c, l)
	if err != nil {
		c.JSON(err.GetCode(), gin.H{
			"errors": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, res)
}

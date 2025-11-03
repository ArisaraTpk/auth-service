package domains

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"simple-gateway/middleware/errors"
)

type DeleteUserSvc interface {
	Execute(req DeleteUserReq, ctx *gin.Context, l zerolog.Logger) (*DeleteUserRes, *errors.APIError)
}

type DeleteUserReq struct {
	UserID string `json:"userId" validate:"required"`
}

type DeleteUserRes struct {
	UserID  string `json:"userId"`
	Message string `json:"message"`
}

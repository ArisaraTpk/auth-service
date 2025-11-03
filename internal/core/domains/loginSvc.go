package domains

import (
	"auth-service/middleware/errors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type LoginSvc interface {
	Execute(req LoginReq, ctx *gin.Context, l zerolog.Logger) (*LoginRes, *errors.APIError)
}

type LoginReq struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginRes struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Token  string `json:"token"`
}

package domains

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"simple-gateway/middleware/errors"
)

type UpdateUserSvc interface {
	Execute(req UpdateUserReq, ctx *gin.Context, l zerolog.Logger) (*UpdateUserRes, *errors.APIError)
}

type UpdateUserReq struct {
	UserID string `json:"userId" validate:"required"`
	Name   string `json:"name" validate:"omitempty"`
	Email  string `json:"email" validate:"omitempty,email"`
}

type UpdateUserRes struct {
	UserID  string `json:"userId"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

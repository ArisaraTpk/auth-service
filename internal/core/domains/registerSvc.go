package domains

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"simple-gateway/middleware/errors"
)

type RegisterSvc interface {
	Execute(req RegisterReq, ctx *gin.Context, l zerolog.Logger) (*RegisterRes, *errors.APIError)
}

type RegisterReq struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type RegisterRes struct {
	UserID  string `json:"userId"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

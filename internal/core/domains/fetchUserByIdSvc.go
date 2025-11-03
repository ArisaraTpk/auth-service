package domains

import (
	"auth-service/middleware/errors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type FetchUserByIdSvc interface {
	Execute(req FetchUserByIdReq, ctx *gin.Context, l zerolog.Logger) (*FetchUserByIdRes, *errors.APIError)
}

type FetchUserByIdReq struct {
	UserID string `json:"userId" validate:"required"`
}

type FetchUserByIdRes struct {
	UserID    string `json:"userId"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
}

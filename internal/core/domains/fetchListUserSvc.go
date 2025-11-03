package domains

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"simple-gateway/middleware/errors"
)

type FetchListUserSvc interface {
	Execute(req FetchListUserReq, ctx *gin.Context, l zerolog.Logger) (*FetchListUserRes, *errors.APIError)
}

type FetchListUserReq struct {
	// Can add pagination parameters here in the future if needed
}

type FetchListUserRes struct {
	Users []UserInfo `json:"users"`
	Total int        `json:"total"`
}

type UserInfo struct {
	UserID    string `json:"userId"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
}

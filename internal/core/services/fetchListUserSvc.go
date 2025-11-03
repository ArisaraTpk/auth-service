package services

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"github.com/rs/zerolog"
	"simple-gateway/internal/core/domains"
	"simple-gateway/internal/core/ports"
	"simple-gateway/middleware/errors"
)

type fetchListUserSvc struct {
	userRepo  ports.UserRepo
	validator *validator.Validate
}

func NewFetchListUserSvc(userRepo ports.UserRepo, validator *validator.Validate) domains.FetchListUserSvc {
	return &fetchListUserSvc{
		userRepo:  userRepo,
		validator: validator,
	}
}

func (s fetchListUserSvc) Execute(req domains.FetchListUserReq, ctx *gin.Context, l zerolog.Logger) (*domains.FetchListUserRes, *errors.APIError) {

	// Fetch all users from repository
	users, err := s.userRepo.FindAllUsers()
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("Error fetching users: %v", err.Error()))
		return nil, errors.ErrTechnical
	}

	return s.buildFetchListUserRes(users), nil
}

func (s fetchListUserSvc) buildFetchListUserRes(users []*ports.User) *domains.FetchListUserRes {
	userInfos := make([]domains.UserInfo, 0, len(users))

	for _, user := range users {
		userInfos = append(userInfos, domains.UserInfo{
			UserID:    user.ID.Hex(),
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &domains.FetchListUserRes{
		Users: userInfos,
		Total: len(userInfos),
	}
}

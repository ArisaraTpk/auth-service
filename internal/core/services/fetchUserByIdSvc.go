package services

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"simple-gateway/internal/core/domains"
	"simple-gateway/internal/core/ports"
	"simple-gateway/middleware/errors"
)

type fetchUserByIdSvc struct {
	userRepo  ports.UserRepo
	validator *validator.Validate
}

func NewFetchUserByIdSvc(userRepo ports.UserRepo, validator *validator.Validate) domains.FetchUserByIdSvc {
	return &fetchUserByIdSvc{
		userRepo:  userRepo,
		validator: validator,
	}
}

func (s fetchUserByIdSvc) Execute(req domains.FetchUserByIdReq, ctx *gin.Context, l zerolog.Logger) (*domains.FetchUserByIdRes, *errors.APIError) {

	if err := s.validate(req, l); err != nil {
		return nil, err
	}

	// Convert string ID to ObjectID
	objectID, err := primitive.ObjectIDFromHex(req.UserID)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("Invalid user ID format: %s", req.UserID))
		return nil, errors.NewError(400, "Invalid user ID format")
	}

	// Find user by ID
	user, err := s.userRepo.FindUserByID(objectID)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("User not found with ID: %s", req.UserID))
		return nil, errors.NewError(404, "User not found")
	}

	return s.buildFetchUserByIdRes(user), nil
}

func (s fetchUserByIdSvc) validate(req domains.FetchUserByIdReq, l zerolog.Logger) *errors.APIError {
	if err := s.validator.Struct(req); err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("validate errors %v", err))
		return errors.ErrBadRequest
	}
	return nil
}

func (s fetchUserByIdSvc) buildFetchUserByIdRes(user *ports.User) *domains.FetchUserByIdRes {
	return &domains.FetchUserByIdRes{
		UserID:    user.ID.Hex(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

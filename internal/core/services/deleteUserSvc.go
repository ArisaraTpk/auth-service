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

type deleteUserSvc struct {
	userRepo  ports.UserRepo
	validator *validator.Validate
}

func NewDeleteUserSvc(userRepo ports.UserRepo, validator *validator.Validate) domains.DeleteUserSvc {
	return &deleteUserSvc{
		userRepo:  userRepo,
		validator: validator,
	}
}

func (s deleteUserSvc) Execute(req domains.DeleteUserReq, ctx *gin.Context, l zerolog.Logger) (*domains.DeleteUserRes, *errors.APIError) {

	if err := s.validate(req, l); err != nil {
		return nil, err
	}

	// Convert string ID to ObjectID
	objectID, err := primitive.ObjectIDFromHex(req.UserID)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("Invalid user ID format: %s", req.UserID))
		return nil, errors.NewError(400, "Invalid user ID format")
	}

	// Check if user exists
	existingUser, err := s.userRepo.FindUserByID(objectID)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("User not found with ID: %s", req.UserID))
		return nil, errors.NewError(404, "User not found")
	}

	// Delete user
	err = s.userRepo.DeleteUser(objectID)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("Error deleting user: %v", err.Error()))
		return nil, errors.ErrTechnical
	}

	return s.buildDeleteUserRes(existingUser.ID.Hex()), nil
}

func (s deleteUserSvc) validate(req domains.DeleteUserReq, l zerolog.Logger) *errors.APIError {
	if err := s.validator.Struct(req); err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("validate errors %v", err))
		return errors.ErrBadRequest
	}
	return nil
}

func (s deleteUserSvc) buildDeleteUserRes(userID string) *domains.DeleteUserRes {
	return &domains.DeleteUserRes{
		UserID:  userID,
		Message: "User deleted successfully",
	}
}

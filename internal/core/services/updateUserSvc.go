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

type updateUserSvc struct {
	userRepo  ports.UserRepo
	validator *validator.Validate
}

func NewUpdateUserSvc(userRepo ports.UserRepo, validator *validator.Validate) domains.UpdateUserSvc {
	return &updateUserSvc{
		userRepo:  userRepo,
		validator: validator,
	}
}

func (s updateUserSvc) Execute(req domains.UpdateUserReq, ctx *gin.Context, l zerolog.Logger) (*domains.UpdateUserRes, *errors.APIError) {

	if err := s.validate(req, l); err != nil {
		return nil, err
	}

	// Validate at least one field is provided for update
	if req.Name == "" && req.Email == "" {
		l.Error().Msg("No fields provided for update")
		return nil, errors.NewError(400, "At least one field (name or email) must be provided for update")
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

	// If email is being updated, check if new email is already taken by another user
	if req.Email != "" && req.Email != existingUser.Email {
		emailUser, err := s.userRepo.FindUserByEmail(req.Email)
		if err == nil && emailUser != nil {
			l.Error().Msg(fmt.Sprintf("Email already in use: %s", req.Email))
			return nil, errors.NewError(400, "Email already in use")
		}
	}

	// Prepare update data
	updateData := make(map[string]interface{})
	if req.Name != "" {
		updateData["name"] = req.Name
	}
	if req.Email != "" {
		updateData["email"] = req.Email
	}

	// Update user
	updatedUser, err := s.userRepo.UpdateUser(objectID, updateData)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("Error updating user: %v", err.Error()))
		return nil, errors.ErrTechnical
	}

	return s.buildUpdateUserRes(updatedUser), nil
}

func (s updateUserSvc) validate(req domains.UpdateUserReq, l zerolog.Logger) *errors.APIError {
	if err := s.validator.Struct(req); err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("validate errors %v", err))
		return errors.ErrBadRequest
	}
	return nil
}

func (s updateUserSvc) buildUpdateUserRes(user *ports.User) *domains.UpdateUserRes {
	return &domains.UpdateUserRes{
		UserID:  user.ID.Hex(),
		Name:    user.Name,
		Email:   user.Email,
		Message: "User updated successfully",
	}
}

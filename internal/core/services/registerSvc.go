package services

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
	"simple-gateway/internal/core/domains"
	"simple-gateway/internal/core/ports"
	"simple-gateway/middleware/errors"
)

type registerSvc struct {
	userRepo  ports.UserRepo
	validator *validator.Validate
}

func NewRegisterSvc(userRepo ports.UserRepo, validator *validator.Validate) domains.RegisterSvc {
	return &registerSvc{
		userRepo:  userRepo,
		validator: validator,
	}
}

func (s registerSvc) Execute(req domains.RegisterReq, ctx *gin.Context, l zerolog.Logger) (*domains.RegisterRes, *errors.APIError) {

	if err := s.validate(req, l); err != nil {
		return nil, err
	}

	// Check if user already exists
	existingUser, err := s.userRepo.FindUserByEmail(req.Email)
	if err == nil && existingUser != nil {
		l.Error().Msg(fmt.Sprintf("User already exists with email: %s", req.Email))
		return nil, errors.NewError(400, "User already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("Error hashing password %v", err.Error()))
		return nil, errors.ErrTechnical
	}

	// Create user entity
	user := ports.User{
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	// Save user to database
	createdUser, err := s.userRepo.CreateUser(user)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("Error creating user %v", err.Error()))
		return nil, errors.ErrTechnical
	}

	return s.buildRegisterRes(createdUser), nil
}

func (s registerSvc) validate(req domains.RegisterReq, l zerolog.Logger) *errors.APIError {
	if err := s.validator.Struct(req); err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("validate errors %v", err))
		return errors.ErrBadRequest
	}
	return nil
}

func (s registerSvc) buildRegisterRes(user *ports.User) *domains.RegisterRes {
	return &domains.RegisterRes{
		UserID:  user.ID.Hex(),
		Name:    user.Name,
		Email:   user.Email,
		Message: "User registered successfully",
	}
}

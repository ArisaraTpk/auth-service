package services

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"simple-gateway/internal/core/domains"
	"simple-gateway/internal/core/ports"
	"simple-gateway/middleware/auth"
	"simple-gateway/middleware/errors"
)

type loginSvc struct {
	userRepo  ports.UserRepo
	validator *validator.Validate
}

func NewLoginSvc(userRepo ports.UserRepo, validator *validator.Validate) domains.LoginSvc {
	return &loginSvc{
		userRepo:  userRepo,
		validator: validator,
	}
}

func (s loginSvc) Execute(req domains.LoginReq, ctx *gin.Context, l zerolog.Logger) (*domains.LoginRes, *errors.APIError) {

	if err := s.validate(req, l); err != nil {
		return nil, err
	}

	// Find user by email
	user, err := s.userRepo.FindUserByEmail(req.Email)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("User not found with email: %s", req.Email))
		return nil, errors.NewError(401, "Invalid email or password")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		l.Error().Err(err).Msg("Invalid password")
		return nil, errors.NewError(401, "Invalid email or password")
	}

	// Generate JWT token
	token, err := s.generateToken(user)
	if err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("Error generating token %v", err.Error()))
		return nil, errors.ErrTechnical
	}

	return s.buildLoginRes(user, token), nil
}

func (s loginSvc) validate(req domains.LoginReq, l zerolog.Logger) *errors.APIError {
	if err := s.validator.Struct(req); err != nil {
		l.Error().Err(err).Msg(fmt.Sprintf("validate errors %v", err))
		return errors.ErrBadRequest
	}
	return nil
}

func (s loginSvc) generateToken(user *ports.User) (string, error) {
	secretKey := viper.GetString("auth.secretKey")
	if secretKey == "" {
		return "", fmt.Errorf("secret key not configured")
	}

	issuerCfg := viper.GetString("auth.issuer")
	ttl := viper.GetDuration("auth.timeout")
	if ttl == 0 {
		ttl = time.Duration(1 * time.Hour)
	}

	claims := auth.Claims{
		UserID: user.ID.Hex(),
		Email:  user.Email,
		Name:   user.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    issuerCfg,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (s loginSvc) buildLoginRes(user *ports.User, token string) *domains.LoginRes {
	return &domains.LoginRes{
		UserID: user.ID.Hex(),
		Name:   user.Name,
		Email:  user.Email,
		Token:  token,
	}
}

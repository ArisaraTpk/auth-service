package services_test

import (
	"errors"
	"testing"
	"time"

	"simple-gateway/internal/adapters/repository"
	"simple-gateway/internal/core/domains"
	"simple-gateway/internal/core/ports"
	"simple-gateway/internal/core/services"
	apiErrors "simple-gateway/middleware/errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
	"github.com/rs/zerolog"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

type LoginTestSuite struct {
	suite.Suite
	service  domains.LoginSvc
	userRepo repository.MockUserRepo
}

func (s *LoginTestSuite) SetupSuite() {
	s.userRepo = repository.MockUserRepo{}
	validate := validator.New()
	s.service = services.NewLoginSvc(&s.userRepo, validate)

	// Setup viper config for JWT token generation
	viper.Set("auth.secretKey", "test-secret-key-for-testing-purposes")
	viper.Set("auth.issuer", "test-issuer")
	viper.Set("auth.timeout", time.Hour)
}

func TestLoginTestSuite(t *testing.T) {
	suite.Run(t, new(LoginTestSuite))
}

func (suite *LoginTestSuite) TestValidateFailed() {
	req := domains.LoginReq{}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrBadRequest)
}

func (suite *LoginTestSuite) TestValidateFailedInvalidEmail() {
	req := domains.LoginReq{
		Email:    "invalid-email",
		Password: "password123",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrBadRequest)
}

func (suite *LoginTestSuite) TestUserNotFound() {
	req := domains.LoginReq{
		Email:    "john@example.com",
		Password: "password123",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByEmail", mock.AnythingOfType("string")).Return(nil, errors.New("not found"))
	validate := validator.New()
	suite.service = services.NewLoginSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(401, err.GetCode())
	suite.Equal("Invalid email or password", err.GetMessage())
}

func (suite *LoginTestSuite) TestInvalidPassword() {
	req := domains.LoginReq{
		Email:    "john@example.com",
		Password: "wrongpassword",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	// Hash the correct password
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	existingUser := &ports.User{
		ID:        primitive.NewObjectID(),
		Name:      "John Doe",
		Email:     "john@example.com",
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByEmail", mock.AnythingOfType("string")).Return(existingUser, nil)
	validate := validator.New()
	suite.service = services.NewLoginSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(401, err.GetCode())
	suite.Equal("Invalid email or password", err.GetMessage())
}

func (suite *LoginTestSuite) TestSuccessWithTokenGeneration() {
	req := domains.LoginReq{
		Email:    "john@example.com",
		Password: "password123",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	// Hash the password
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	existingUser := &ports.User{
		ID:        primitive.NewObjectID(),
		Name:      "John Doe",
		Email:     "john@example.com",
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByEmail", mock.AnythingOfType("string")).Return(existingUser, nil)
	validate := validator.New()
	suite.service = services.NewLoginSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(existingUser.ID.Hex(), res.UserID)
	suite.Equal(existingUser.Name, res.Name)
	suite.Equal(existingUser.Email, res.Email)
	suite.NotEmpty(res.Token)
}

func (suite *LoginTestSuite) TestTokenGenerationWithoutSecretKey() {
	req := domains.LoginReq{
		Email:    "john@example.com",
		Password: "password123",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	// Hash the password
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	existingUser := &ports.User{
		ID:        primitive.NewObjectID(),
		Name:      "John Doe",
		Email:     "john@example.com",
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByEmail", mock.AnythingOfType("string")).Return(existingUser, nil)
	validate := validator.New()
	suite.service = services.NewLoginSvc(&suite.userRepo, validate)

	// Clear secret key to test error case
	viper.Set("auth.secretKey", "")

	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrTechnical)

	// Restore secret key for other tests
	viper.Set("auth.secretKey", "test-secret-key-for-testing-purposes")
}


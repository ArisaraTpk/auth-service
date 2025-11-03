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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RegisterTestSuite struct {
	suite.Suite
	service  domains.RegisterSvc
	userRepo repository.MockUserRepo
}

func (s *RegisterTestSuite) SetupSuite() {
	s.userRepo = repository.MockUserRepo{}
	validate := validator.New()
	s.service = services.NewRegisterSvc(&s.userRepo, validate)
}

func TestRegisterTestSuite(t *testing.T) {
	suite.Run(t, new(RegisterTestSuite))
}

func (suite *RegisterTestSuite) TestValidateFailed() {
	req := domains.RegisterReq{}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrBadRequest)
}

func (suite *RegisterTestSuite) TestValidateFailedInvalidEmail() {
	req := domains.RegisterReq{
		Name:     "John Doe",
		Email:    "invalid-email",
		Password: "password123",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrBadRequest)
}

func (suite *RegisterTestSuite) TestValidateFailedShortPassword() {
	req := domains.RegisterReq{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "12345",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrBadRequest)
}

func (suite *RegisterTestSuite) TestUserAlreadyExists() {
	req := domains.RegisterReq{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	existingUser := &ports.User{
		ID:        primitive.NewObjectID(),
		Name:      "John Doe",
		Email:     "john@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByEmail", mock.AnythingOfType("string")).Return(existingUser, nil)
	validate := validator.New()
	suite.service = services.NewRegisterSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(400, err.GetCode())
	suite.Equal("User already exists", err.GetMessage())
}

func (suite *RegisterTestSuite) TestCreateUserFailed() {
	req := domains.RegisterReq{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByEmail", mock.AnythingOfType("string")).Return(nil, errors.New("not found"))
	suite.userRepo.On("CreateUser", mock.AnythingOfType("ports.User")).Return(nil, errors.New("database error"))
	validate := validator.New()
	suite.service = services.NewRegisterSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrTechnical)
}

func (suite *RegisterTestSuite) TestSuccess() {
	req := domains.RegisterReq{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	createdUser := &ports.User{
		ID:        primitive.NewObjectID(),
		Name:      "John Doe",
		Email:     "john@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByEmail", mock.AnythingOfType("string")).Return(nil, errors.New("not found"))
	suite.userRepo.On("CreateUser", mock.AnythingOfType("ports.User")).Return(createdUser, nil)
	validate := validator.New()
	suite.service = services.NewRegisterSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(createdUser.ID.Hex(), res.UserID)
	suite.Equal(createdUser.Name, res.Name)
	suite.Equal(createdUser.Email, res.Email)
	suite.Equal("User registered successfully", res.Message)
}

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

type FetchUserByIdTestSuite struct {
	suite.Suite
	service  domains.FetchUserByIdSvc
	userRepo repository.MockUserRepo
}

func (s *FetchUserByIdTestSuite) SetupSuite() {
	s.userRepo = repository.MockUserRepo{}
	validate := validator.New()
	s.service = services.NewFetchUserByIdSvc(&s.userRepo, validate)
}

func TestFetchUserByIdTestSuite(t *testing.T) {
	suite.Run(t, new(FetchUserByIdTestSuite))
}

func (suite *FetchUserByIdTestSuite) TestValidateFailed() {
	req := domains.FetchUserByIdReq{}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrBadRequest)
}

func (suite *FetchUserByIdTestSuite) TestInvalidObjectIDFormat() {
	req := domains.FetchUserByIdReq{
		UserID: "invalid-object-id",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(400, err.GetCode())
	suite.Equal("Invalid user ID format", err.GetMessage())
}

func (suite *FetchUserByIdTestSuite) TestUserNotFound() {
	objectID := primitive.NewObjectID()
	req := domains.FetchUserByIdReq{
		UserID: objectID.Hex(),
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(nil, errors.New("not found"))
	validate := validator.New()
	suite.service = services.NewFetchUserByIdSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(404, err.GetCode())
	suite.Equal("User not found", err.GetMessage())
}

func (suite *FetchUserByIdTestSuite) TestSuccess() {
	objectID := primitive.NewObjectID()
	req := domains.FetchUserByIdReq{
		UserID: objectID.Hex(),
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	createdAt := time.Now()
	existingUser := &ports.User{
		ID:        objectID,
		Name:      "John Doe",
		Email:     "john@example.com",
		Password:  "hashedpassword",
		CreatedAt: createdAt,
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(existingUser, nil)
	validate := validator.New()
	suite.service = services.NewFetchUserByIdSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(objectID.Hex(), res.UserID)
	suite.Equal("John Doe", res.Name)
	suite.Equal("john@example.com", res.Email)
	suite.Equal(createdAt.Format("2006-01-02 15:04:05"), res.CreatedAt)
}

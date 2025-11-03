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

type DeleteUserTestSuite struct {
	suite.Suite
	service  domains.DeleteUserSvc
	userRepo repository.MockUserRepo
}

func (s *DeleteUserTestSuite) SetupSuite() {
	s.userRepo = repository.MockUserRepo{}
	validate := validator.New()
	s.service = services.NewDeleteUserSvc(&s.userRepo, validate)
}

func TestDeleteUserTestSuite(t *testing.T) {
	suite.Run(t, new(DeleteUserTestSuite))
}

func (suite *DeleteUserTestSuite) TestValidateFailed() {
	req := domains.DeleteUserReq{}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrBadRequest)
}

func (suite *DeleteUserTestSuite) TestInvalidObjectIDFormat() {
	req := domains.DeleteUserReq{
		UserID: "invalid-object-id",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(400, err.GetCode())
	suite.Equal("Invalid user ID format", err.GetMessage())
}

func (suite *DeleteUserTestSuite) TestUserNotFound() {
	objectID := primitive.NewObjectID()
	req := domains.DeleteUserReq{
		UserID: objectID.Hex(),
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(nil, errors.New("not found"))
	validate := validator.New()
	suite.service = services.NewDeleteUserSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(404, err.GetCode())
	suite.Equal("User not found", err.GetMessage())
}

func (suite *DeleteUserTestSuite) TestDeleteUserDatabaseError() {
	objectID := primitive.NewObjectID()
	req := domains.DeleteUserReq{
		UserID: objectID.Hex(),
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	existingUser := &ports.User{
		ID:        objectID,
		Name:      "John Doe",
		Email:     "john@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(existingUser, nil)
	suite.userRepo.On("DeleteUser", mock.AnythingOfType("primitive.ObjectID")).Return(errors.New("database error"))
	validate := validator.New()
	suite.service = services.NewDeleteUserSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrTechnical)
}

func (suite *DeleteUserTestSuite) TestSuccess() {
	objectID := primitive.NewObjectID()
	req := domains.DeleteUserReq{
		UserID: objectID.Hex(),
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	existingUser := &ports.User{
		ID:        objectID,
		Name:      "John Doe",
		Email:     "john@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(existingUser, nil)
	suite.userRepo.On("DeleteUser", mock.AnythingOfType("primitive.ObjectID")).Return(nil)
	validate := validator.New()
	suite.service = services.NewDeleteUserSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(objectID.Hex(), res.UserID)
	suite.Equal("User deleted successfully", res.Message)
}

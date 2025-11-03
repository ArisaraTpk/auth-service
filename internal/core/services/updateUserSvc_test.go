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

type UpdateUserTestSuite struct {
	suite.Suite
	service  domains.UpdateUserSvc
	userRepo repository.MockUserRepo
}

func (s *UpdateUserTestSuite) SetupSuite() {
	s.userRepo = repository.MockUserRepo{}
	validate := validator.New()
	s.service = services.NewUpdateUserSvc(&s.userRepo, validate)
}

func TestUpdateUserTestSuite(t *testing.T) {
	suite.Run(t, new(UpdateUserTestSuite))
}

func (suite *UpdateUserTestSuite) TestValidateFailed() {
	req := domains.UpdateUserReq{}
	ctx := gin.Context{}
	l := zerolog.Logger{}
	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrBadRequest)
}

func (suite *UpdateUserTestSuite) TestNoFieldsProvidedForUpdate() {
	objectID := primitive.NewObjectID()
	req := domains.UpdateUserReq{
		UserID: objectID.Hex(),
		Name:   "",
		Email:  "",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(400, err.GetCode())
	suite.Equal("At least one field (name or email) must be provided for update", err.GetMessage())
}

func (suite *UpdateUserTestSuite) TestInvalidObjectIDFormat() {
	req := domains.UpdateUserReq{
		UserID: "invalid-object-id",
		Name:   "New Name",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(400, err.GetCode())
	suite.Equal("Invalid user ID format", err.GetMessage())
}

func (suite *UpdateUserTestSuite) TestUserNotFound() {
	objectID := primitive.NewObjectID()
	req := domains.UpdateUserReq{
		UserID: objectID.Hex(),
		Name:   "New Name",
	}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(nil, errors.New("not found"))
	validate := validator.New()
	suite.service = services.NewUpdateUserSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(404, err.GetCode())
	suite.Equal("User not found", err.GetMessage())
}

func (suite *UpdateUserTestSuite) TestEmailAlreadyInUse() {
	objectID := primitive.NewObjectID()
	anotherUserID := primitive.NewObjectID()
	req := domains.UpdateUserReq{
		UserID: objectID.Hex(),
		Email:  "taken@example.com",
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

	anotherUser := &ports.User{
		ID:        anotherUserID,
		Name:      "Another User",
		Email:     "taken@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(existingUser, nil)
	suite.userRepo.On("FindUserByEmail", "taken@example.com").Return(anotherUser, nil)
	validate := validator.New()
	suite.service = services.NewUpdateUserSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.NotNil(err)
	suite.Equal(400, err.GetCode())
	suite.Equal("Email already in use", err.GetMessage())
}

func (suite *UpdateUserTestSuite) TestUpdateNameOnlySuccess() {
	objectID := primitive.NewObjectID()
	req := domains.UpdateUserReq{
		UserID: objectID.Hex(),
		Name:   "New Name",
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

	updatedUser := &ports.User{
		ID:        objectID,
		Name:      "New Name",
		Email:     "john@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(existingUser, nil)
	suite.userRepo.On("UpdateUser", mock.AnythingOfType("primitive.ObjectID"), mock.AnythingOfType("map[string]interface {}")).Return(updatedUser, nil)
	validate := validator.New()
	suite.service = services.NewUpdateUserSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(objectID.Hex(), res.UserID)
	suite.Equal("New Name", res.Name)
	suite.Equal("john@example.com", res.Email)
	suite.Equal("User updated successfully", res.Message)
}

func (suite *UpdateUserTestSuite) TestUpdateEmailOnlySuccess() {
	objectID := primitive.NewObjectID()
	req := domains.UpdateUserReq{
		UserID: objectID.Hex(),
		Email:  "newemail@example.com",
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

	updatedUser := &ports.User{
		ID:        objectID,
		Name:      "John Doe",
		Email:     "newemail@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(existingUser, nil)
	suite.userRepo.On("FindUserByEmail", "newemail@example.com").Return(nil, errors.New("not found"))
	suite.userRepo.On("UpdateUser", mock.AnythingOfType("primitive.ObjectID"), mock.AnythingOfType("map[string]interface {}")).Return(updatedUser, nil)
	validate := validator.New()
	suite.service = services.NewUpdateUserSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(objectID.Hex(), res.UserID)
	suite.Equal("John Doe", res.Name)
	suite.Equal("newemail@example.com", res.Email)
	suite.Equal("User updated successfully", res.Message)
}

func (suite *UpdateUserTestSuite) TestUpdateBothFieldsSuccess() {
	objectID := primitive.NewObjectID()
	req := domains.UpdateUserReq{
		UserID: objectID.Hex(),
		Name:   "New Name",
		Email:  "newemail@example.com",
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

	updatedUser := &ports.User{
		ID:        objectID,
		Name:      "New Name",
		Email:     "newemail@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(existingUser, nil)
	suite.userRepo.On("FindUserByEmail", "newemail@example.com").Return(nil, errors.New("not found"))
	suite.userRepo.On("UpdateUser", mock.AnythingOfType("primitive.ObjectID"), mock.AnythingOfType("map[string]interface {}")).Return(updatedUser, nil)
	validate := validator.New()
	suite.service = services.NewUpdateUserSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(objectID.Hex(), res.UserID)
	suite.Equal("New Name", res.Name)
	suite.Equal("newemail@example.com", res.Email)
	suite.Equal("User updated successfully", res.Message)
}

func (suite *UpdateUserTestSuite) TestUpdateWithSameEmail() {
	objectID := primitive.NewObjectID()
	req := domains.UpdateUserReq{
		UserID: objectID.Hex(),
		Name:   "New Name",
		Email:  "john@example.com", // Same email as current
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

	updatedUser := &ports.User{
		ID:        objectID,
		Name:      "New Name",
		Email:     "john@example.com",
		Password:  "hashedpassword",
		CreatedAt: time.Now(),
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindUserByID", mock.AnythingOfType("primitive.ObjectID")).Return(existingUser, nil)
	suite.userRepo.On("UpdateUser", mock.AnythingOfType("primitive.ObjectID"), mock.AnythingOfType("map[string]interface {}")).Return(updatedUser, nil)
	validate := validator.New()
	suite.service = services.NewUpdateUserSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(objectID.Hex(), res.UserID)
	suite.Equal("New Name", res.Name)
	suite.Equal("john@example.com", res.Email)
}

func (suite *UpdateUserTestSuite) TestUpdateUserDatabaseError() {
	objectID := primitive.NewObjectID()
	req := domains.UpdateUserReq{
		UserID: objectID.Hex(),
		Name:   "New Name",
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
	suite.userRepo.On("UpdateUser", mock.AnythingOfType("primitive.ObjectID"), mock.AnythingOfType("map[string]interface {}")).Return(nil, errors.New("database error"))
	validate := validator.New()
	suite.service = services.NewUpdateUserSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrTechnical)
}

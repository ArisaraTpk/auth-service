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
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type FetchListUserTestSuite struct {
	suite.Suite
	service  domains.FetchListUserSvc
	userRepo repository.MockUserRepo
}

func (s *FetchListUserTestSuite) SetupSuite() {
	s.userRepo = repository.MockUserRepo{}
	validate := validator.New()
	s.service = services.NewFetchListUserSvc(&s.userRepo, validate)
}

func TestFetchListUserTestSuite(t *testing.T) {
	suite.Run(t, new(FetchListUserTestSuite))
}

func (suite *FetchListUserTestSuite) TestRepositoryError() {
	req := domains.FetchListUserReq{}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindAllUsers").Return(nil, errors.New("database error"))
	validate := validator.New()
	suite.service = services.NewFetchListUserSvc(&suite.userRepo, validate)

	_, err := suite.service.Execute(req, &ctx, l)
	suite.Equal(err, apiErrors.ErrTechnical)
}

func (suite *FetchListUserTestSuite) TestSuccessWithEmptyList() {
	req := domains.FetchListUserReq{}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	emptyUsers := []*ports.User{}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindAllUsers").Return(emptyUsers, nil)
	validate := validator.New()
	suite.service = services.NewFetchListUserSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(0, res.Total)
	suite.Equal(0, len(res.Users))
}

func (suite *FetchListUserTestSuite) TestSuccessWithMultipleUsers() {
	req := domains.FetchListUserReq{}
	ctx := gin.Context{}
	l := zerolog.Logger{}

	createdAt1 := time.Now()
	createdAt2 := time.Now().Add(-24 * time.Hour)
	createdAt3 := time.Now().Add(-48 * time.Hour)

	users := []*ports.User{
		{
			ID:        primitive.NewObjectID(),
			Name:      "John Doe",
			Email:     "john@example.com",
			Password:  "hashedpassword1",
			CreatedAt: createdAt1,
		},
		{
			ID:        primitive.NewObjectID(),
			Name:      "Jane Smith",
			Email:     "jane@example.com",
			Password:  "hashedpassword2",
			CreatedAt: createdAt2,
		},
		{
			ID:        primitive.NewObjectID(),
			Name:      "Bob Johnson",
			Email:     "bob@example.com",
			Password:  "hashedpassword3",
			CreatedAt: createdAt3,
		},
	}

	suite.userRepo = repository.MockUserRepo{}
	suite.userRepo.On("FindAllUsers").Return(users, nil)
	validate := validator.New()
	suite.service = services.NewFetchListUserSvc(&suite.userRepo, validate)

	res, err := suite.service.Execute(req, &ctx, l)
	suite.Nil(err)
	suite.NotNil(res)
	suite.Equal(3, res.Total)
	suite.Equal(3, len(res.Users))

	// Verify first user
	suite.Equal(users[0].ID.Hex(), res.Users[0].UserID)
	suite.Equal("John Doe", res.Users[0].Name)
	suite.Equal("john@example.com", res.Users[0].Email)
	suite.Equal(createdAt1.Format("2006-01-02 15:04:05"), res.Users[0].CreatedAt)

	// Verify second user
	suite.Equal(users[1].ID.Hex(), res.Users[1].UserID)
	suite.Equal("Jane Smith", res.Users[1].Name)
	suite.Equal("jane@example.com", res.Users[1].Email)
	suite.Equal(createdAt2.Format("2006-01-02 15:04:05"), res.Users[1].CreatedAt)

	// Verify third user
	suite.Equal(users[2].ID.Hex(), res.Users[2].UserID)
	suite.Equal("Bob Johnson", res.Users[2].Name)
	suite.Equal("bob@example.com", res.Users[2].Email)
	suite.Equal(createdAt3.Format("2006-01-02 15:04:05"), res.Users[2].CreatedAt)
}

package repository

import (
	"simple-gateway/internal/core/ports"

	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MockUserRepo struct {
	mock.Mock
}

func NewMockUserRepo() ports.UserRepo {
	return &MockUserRepo{}
}

func (r *MockUserRepo) CreateUser(user ports.User) (*ports.User, error) {
	args := r.Called(user)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.User), args.Error(1)
}

func (r *MockUserRepo) FindUserByEmail(email string) (*ports.User, error) {
	args := r.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.User), args.Error(1)
}

func (r *MockUserRepo) FindUserByID(id primitive.ObjectID) (*ports.User, error) {
	args := r.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.User), args.Error(1)
}

func (r *MockUserRepo) FindAllUsers() ([]*ports.User, error) {
	args := r.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*ports.User), args.Error(1)
}

func (r *MockUserRepo) UpdateUser(id primitive.ObjectID, updateData map[string]interface{}) (*ports.User, error) {
	args := r.Called(id, updateData)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ports.User), args.Error(1)
}

func (r *MockUserRepo) DeleteUser(id primitive.ObjectID) error {
	args := r.Called(id)
	return args.Error(0)
}

func (r *MockUserRepo) CountUsers() (int64, error) {
	args := r.Called()
	return args.Get(0).(int64), args.Error(1)
}

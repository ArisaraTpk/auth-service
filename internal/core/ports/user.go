package ports

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRepo interface {
	CreateUser(user User) (*User, error)
	FindUserByEmail(email string) (*User, error)
	FindUserByID(id primitive.ObjectID) (*User, error)
	FindAllUsers() ([]*User, error)
	UpdateUser(id primitive.ObjectID, updateData map[string]interface{}) (*User, error)
	DeleteUser(id primitive.ObjectID) error
	CountUsers() (int64, error)
}

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	Email     string             `bson:"email" json:"email"`
	Password  string             `bson:"password" json:"password"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}

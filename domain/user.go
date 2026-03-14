package domain

import (
	"context"

)

const (
	CollectionUser = "users"
)

// domain/user.go
type User struct {
    ID       string `bson:"_id" gorm:"primaryKey;type:varchar(24);column:id"`
    Name     string `bson:"name" gorm:"type:varchar(100);column:name"`
    Email    string `bson:"email" gorm:"uniqueIndex;type:varchar(255);column:email"`
    Password string `bson:"password" gorm:"type:varchar(255);column:password"`
}
func (User) TableName() string {
	return "users"
}

type UserRepository interface {
	Create(c context.Context, user *User) error
	Fetch(c context.Context) ([]User, error)
	GetByEmail(c context.Context, email string) (User, error)
	GetByID(c context.Context, id string) (User, error)
}

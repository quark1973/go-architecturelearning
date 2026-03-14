package domain

import (
	"context"

	_"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	CollectionTask = "tasks"
)

// domain/task.go
type Task struct {
    ID     string `bson:"_id" json:"-" gorm:"primaryKey;type:varchar(24);column:id"`
    Title  string `bson:"title" form:"title" binding:"required" json:"title" gorm:"type:varchar(255);column:title"`
    UserID string `bson:"userID" json:"-" gorm:"index;type:varchar(24);column:user_id"`
}
func (Task) TableName() string {
	return "tasks"
}

type TaskRepository interface {
	Create(c context.Context, task *Task) error
	FetchByUserID(c context.Context, userID string) ([]Task, error)
}

type TaskUsecase interface {
	Create(c context.Context, task *Task) error
	FetchByUserID(c context.Context, userID string) ([]Task, error)
}

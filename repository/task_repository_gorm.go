package repository

import (
	"context"
	"go-backend-clean-architecture/domain"
	"gorm.io/gorm"
)

type gormTaskRepository struct {
	db *gorm.DB
}

func NewGormTaskRepository(db interface{}) domain.TaskRepository {
	return &gormTaskRepository{db: db.(*gorm.DB)}
}

func (tr *gormTaskRepository) Create(c context.Context, task *domain.Task) error {
	return tr.db.WithContext(c).Create(task).Error
}

func (tr *gormTaskRepository) FetchByUserID(c context.Context, userID string) ([]domain.Task, error) {
	var tasks []domain.Task
	err := tr.db.WithContext(c).Where("user_id = ?", userID).Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}
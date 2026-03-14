package repository

import (
	"context"
	_"errors"
	_"reflect"
	_"time"
	"go-backend-clean-architecture/domain"
	"gorm.io/gorm"
	_"gorm.io/driver/mysql"
)

type gormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db interface{}) domain.UserRepository {
	return &gormUserRepository{db: db.(*gorm.DB)}
}

func (ur *gormUserRepository) Create(c context.Context, user *domain.User) error{
	return ur.db.WithContext(c).Create(user).Error
}

func (ur *gormUserRepository) Fetch(c context.Context) ([]domain.User, error){
	var users []domain.User
	if err := ur.db.WithContext(c).Select("id","name","email").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (ur *gormUserRepository) GetByEmail(c context.Context, email string) (domain.User, error){
	var user domain.User
	if err := ur.db.WithContext(c).Where("email = ?",email ).First(&user).Error; 
	err != nil {
		return domain.User{}, err
	}
	return user,nil
}

func (ur *gormUserRepository) GetByID(c context.Context, id string) (domain.User, error) {
	var user domain.User
	if err := ur.db.WithContext(c).Where("id = ?",id ).First(&user).Error; 
	err != nil {
		return domain.User{}, err
	}
	return user,nil
}
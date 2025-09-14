package repository

import (
	"base-project/internal/dto"
	"base-project/internal/model"
	"base-project/pkg/database"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &UserRepository{db}
}

func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	return &user, err
}

func (r *UserRepository) UpdateUser(ctx context.Context, id uuid.UUID, user *model.User) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Updates(user).Error
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, id).Error
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *UserRepository) GetUserByPhone(ctx context.Context, phone string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("phone = ?", phone).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *UserRepository) GetUsers(ctx context.Context, pagination *dto.PaginationDTO) ([]*model.User, error) {
	var data []*model.User

	err := r.db.WithContext(ctx).
		Scopes(
			database.ApplyFilters(&pagination.Filter),
			database.GetPaginationScope(pagination),
		).
		Find(&data).Error

	if err != nil {
		return nil, err
	}

	return data, nil
}

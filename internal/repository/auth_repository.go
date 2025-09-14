package repository

import (
	"base-project/internal/model"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepositoryInterface {
	return &AuthRepository{db}
}

func (r *AuthRepository) Create(ctx context.Context, auth *model.Auth) error {
	return r.db.WithContext(ctx).Create(auth).Error
}

func (r *AuthRepository) GetOneByUserID(ctx context.Context, userID uuid.UUID) (*model.Auth, error) {
	var auth model.Auth
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&auth).Error; err != nil {
		return nil, err
	}
	return &auth, nil
}

func (r *AuthRepository) Update(ctx context.Context, id uuid.UUID, auth *model.Auth) error {
	return r.db.WithContext(ctx).Model(&model.Auth{}).Where("id = ?", id).Updates(auth).Error
}

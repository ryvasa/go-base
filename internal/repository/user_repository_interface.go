package repository

import (
	"base-project/internal/dto"
	"base-project/internal/model"
	"context"

	"github.com/google/uuid"
)

type UserRepositoryInterface interface {
	Create(ctx context.Context, user *model.User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, user *model.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUsers(ctx context.Context, pagination *dto.PaginationDTO) ([]*model.User, error)
	GetUserByPhone(ctx context.Context, phone string) (*model.User, error)
}

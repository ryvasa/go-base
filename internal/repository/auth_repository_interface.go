package repository

import (
	"base-project/internal/model"
	"context"

	"github.com/google/uuid"
)

type AuthRepositoryInterface interface {
	Create(ctx context.Context, auth *model.Auth) error
	GetOneByUserID(ctx context.Context, userID uuid.UUID) (*model.Auth, error)
	Update(ctx context.Context, userID uuid.UUID, auth *model.Auth) error
}

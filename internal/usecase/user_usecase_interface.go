package usecase

import (
	"base-project/internal/dto"
	"context"

	"github.com/google/uuid"
)

type UserUseCaseInterface interface {
	GetAllUsers(ctx context.Context, pagination *dto.PaginationDTO) ([]*dto.UserResponseDTO, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserResponseDTO, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req *dto.UserUpdateDTO) (*dto.UserResponseDTO, error)
	DeleteUser(ctx context.Context, id uuid.UUID) (*dto.CommonResponse, error)
}

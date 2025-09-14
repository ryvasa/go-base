package usecase

import (
	"base-project/internal/dto"
	"context"

	"github.com/google/uuid"
)

type AuthUseCaseInterface interface {
	SignIn(ctx context.Context, payload *dto.SignInDTO) (*dto.AuthResponseDTO, error)
	SignUp(ctx context.Context, payload *dto.SignUpDTO) (*dto.AuthResponseDTO, error)
	GetCurrentUser(ctx context.Context, id uuid.UUID) (*dto.UserResponseDTO, error)
}

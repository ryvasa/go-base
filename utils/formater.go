package utils

import (
	"base-project/internal/dto"
	"base-project/internal/model"
)

func UserDtoFormat(user *model.User) *dto.UserResponseDTO {
	return &dto.UserResponseDTO{
		ID:        user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Phone:     user.Phone,
		// Role:      user.Role.Name,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func AuthDtoFormat(user *model.User, token string) *dto.AuthResponseDTO {
	return &dto.AuthResponseDTO{
		User:  *UserDtoFormat(user),
		Token: token,
	}
}

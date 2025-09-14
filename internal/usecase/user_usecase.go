package usecase

import (
	"base-project/internal/dto"
	"base-project/internal/model"
	"base-project/internal/repository"
	"base-project/pkg/database/cache"
	"base-project/pkg/database/transaction"
	"base-project/pkg/logrus"
	"base-project/utils"
	"context"

	"github.com/google/uuid"
)

type UserUseCase struct {
	userRepo  repository.UserRepositoryInterface
	authRepo  repository.AuthRepositoryInterface
	cache     cache.Cache
	hash      utils.Hasher
	txManager transaction.TransactionManager
}

func NewUserUseCase(userRepo repository.UserRepositoryInterface, authRepo repository.AuthRepositoryInterface, cache cache.Cache, hash utils.Hasher, txManager transaction.TransactionManager) UserUseCaseInterface {
	return &UserUseCase{userRepo, authRepo, cache, hash, txManager}
}

func (uc *UserUseCase) DeleteUser(ctx context.Context, id uuid.UUID) (*dto.CommonResponse, error) {
	logger := logrus.WithContext(ctx)

	_, err := uc.userRepo.GetUserByID(ctx, id)
	if err != nil {
		logger.Error("failed to get user")
		return nil, utils.NewNotFoundError("user notfound")
	}

	err = uc.userRepo.DeleteUser(ctx, id)
	if err != nil {
		logger.Error("failed to delete user")
		return nil, err
	}

	logger.Info("user deleted successfully")
	return &dto.CommonResponse{
		Message: "user deleted successfully",
	}, nil
}

func (uc *UserUseCase) GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserResponseDTO, error) {
	logger := logrus.WithContext(ctx)

	data, err := uc.userRepo.GetUserByID(ctx, id)
	if err != nil {
		logger.Error("failed to get user")
		return nil, utils.NewNotFoundError("user notfound")
	}

	logger.Info("user retrieved successfully")
	return utils.UserDtoFormat(data), nil
}

func (uc *UserUseCase) UpdateUser(ctx context.Context, id uuid.UUID, req *dto.UserUpdateDTO) (*dto.UserResponseDTO, error) {
	logger := logrus.WithContext(ctx)

	data, err := uc.userRepo.GetUserByID(ctx, id)
	if err != nil {
		logger.Error("failed to get user")
		return nil, utils.NewNotFoundError("user notfound")
	}

	if req.Email != "" && data.Email != req.Email {
		existingEmail, err := uc.userRepo.GetUserByEmail(ctx, req.Email)
		if err != nil && err.Error() != "record not found" {
			logger.Error("failed to check email")
			return nil, err
		}
		if existingEmail != nil {
			logger.Error("email already in use")
			return nil, utils.NewBadRequestError("email already in use")
		}
	}

	if req.Phone != "" && data.Phone != req.Phone {
		existingPhone, err := uc.userRepo.GetUserByPhone(ctx, req.Phone)
		if err != nil && err.Error() != "record not found" {
			logger.Error("failed to check phone")
			return nil, err
		}
		if existingPhone != nil {
			logger.Error("phone already in use")
			return nil, utils.NewBadRequestError("phone already in use")
		}
	}

	user := &model.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
	}

	if req.Password != "" {
		hashedPassword, err := uc.hash.HashPassword(req.Password)
		if err != nil {
			logger.Error("failed to hash password")
			return nil, utils.NewInternalError(err.Error())
		}
		auth := &model.Auth{
			Password: hashedPassword,
		}

		err = uc.authRepo.Update(ctx, user.ID, auth)
		if err != nil {
			logger.Error("failed to create auth")
			return nil, utils.NewInternalError(err.Error())
		}
	}

	err = uc.userRepo.UpdateUser(ctx, data.ID, user)
	if err != nil {
		logger.Error("failed to update user")
		return nil, err
	}

	logger.Info("user updated successfully")
	return uc.GetUserByID(ctx, data.ID)
}

func (uc *UserUseCase) GetAllUsers(ctx context.Context, pagination *dto.PaginationDTO) ([]*dto.UserResponseDTO, error) {
	logger := logrus.WithContext(ctx)

	data, err := uc.userRepo.GetUsers(ctx, pagination)
	if err != nil {
		logger.Error("failed to get users")
		return nil, err
	}

	response := []*dto.UserResponseDTO{}

	for _, user := range data {
		response = append(response, utils.UserDtoFormat(user))
	}

	logger.Info("users fetched successfully")

	return response, nil
}

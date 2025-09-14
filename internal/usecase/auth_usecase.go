package usecase

import (
	"base-project/internal/dto"
	"base-project/internal/model"
	"base-project/internal/repository"
	"base-project/pkg/auth/token"
	"base-project/pkg/logrus"
	"base-project/utils"
	"context"

	"github.com/google/uuid"
)

type AuthUseCase struct {
	userRepo repository.UserRepositoryInterface
	// roleRepo repository.RoleRepositoryInterface
	authRepo repository.AuthRepositoryInterface
	hash     utils.Hasher
	token    token.Token
}

func NewAuthUseCase(userRepo repository.UserRepositoryInterface, authRepo repository.AuthRepositoryInterface, hash utils.Hasher, token token.Token) AuthUseCaseInterface {
	return &AuthUseCase{
		userRepo: userRepo,
		// roleRepo: roleRepo,
		authRepo: authRepo,
		hash:     hash,
		token:    token,
	}
}

func (uc *AuthUseCase) SignIn(ctx context.Context, payload *dto.SignInDTO) (*dto.AuthResponseDTO, error) {
	user, err := uc.userRepo.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		logrus.Log.Error(err)
		return nil, err
	}

	auth, err := uc.authRepo.GetOneByUserID(ctx, user.ID)
	if err != nil {
		logrus.Log.Error(err)
		return nil, err
	}

	res := uc.hash.ValidatePassword(payload.Password, auth.Password)
	if res == false {
		logrus.Log.Error("invalid password or email")
		return nil, utils.NewBadRequestError("invalid password or email")
	}

	token, err := uc.token.GenerateToken(user.ID, user.RoleID)
	if err != nil {
		logrus.Log.Error(err)
		return nil, utils.NewInternalError(err.Error())
	}

	return utils.AuthDtoFormat(user, token), nil
}

func (uc *AuthUseCase) SignUp(ctx context.Context, payload *dto.SignUpDTO) (*dto.AuthResponseDTO, error) {
	existingUser, err := uc.userRepo.GetUserByEmail(ctx, payload.Email)
	if err != nil && err.Error() != "record not found" {
		logrus.Log.Error("failed to get user")
		return nil, err
	}

	if existingUser != nil && existingUser.Email == payload.Email {
		logrus.Log.Error("email already in use")
		return nil, utils.NewConflictError("email already in use")
	}

	data := model.User{
		ID:        uuid.New(),
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
		RoleID:    1,
	}

	hashedPassword, err := uc.hash.HashPassword(payload.Password)
	if err != nil {
		logrus.Log.Error("hashing password failed")
		return nil, utils.NewInternalError(err.Error())
	}

	authData := model.Auth{
		ID:       uuid.New(),
		UserID:   data.ID,
		Password: hashedPassword,
	}

	err = uc.authRepo.Create(ctx, &authData)
	if err != nil {
		logrus.Log.Error(err)
		return nil, err
	}

	err = uc.userRepo.Create(ctx, &data)
	if err != nil {
		logrus.Log.Error("user registration failed")
		return nil, err
	}

	user, err := uc.userRepo.GetUserByID(ctx, data.ID)
	if err != nil {
		logrus.Log.Error("failed to get user")
		return nil, err
	}

	token, err := uc.token.GenerateToken(user.ID, user.RoleID)
	if err != nil {
		logrus.Log.Error(err)
		return nil, utils.NewInternalError(err.Error())
	}

	logrus.Log.Info("user registered successfully")
	return utils.AuthDtoFormat(user, token), nil
}

func (uc *AuthUseCase) GetCurrentUser(ctx context.Context, id uuid.UUID) (*dto.UserResponseDTO, error) {
	user, err := uc.userRepo.GetUserByID(ctx, id)
	if err != nil {
		logrus.Log.Error("failed to get user")
		return nil, err
	}

	return utils.UserDtoFormat(user), nil
}

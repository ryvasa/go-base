//go:build wireinject
// +build wireinject

package wire

import (
	"base-project/cmd/app"
	"base-project/internal/delivery/http/handler"
	"base-project/internal/delivery/http/route"
	"base-project/internal/repository"
	"base-project/internal/usecase"
	"base-project/pkg/auth/token"
	"base-project/pkg/database"
	"base-project/pkg/database/cache"
	"base-project/pkg/database/transaction"
	"base-project/pkg/env"
	"base-project/pkg/logrus"
	"base-project/pkg/messages"
	"base-project/pkg/minio"
	"base-project/utils"

	"github.com/google/wire"
)

var loggerSet = wire.NewSet(
	wire.Value(logrus.Log),
)

var tokenSet = wire.NewSet(
	token.NewToken,
)

var utilSet = wire.NewSet(
	utils.NewAuthUtil,
	utils.NewHasher,
	// utils.NewOTPGenerator,
	// utils.NewGlobFunc,
)

var repositorySet = wire.NewSet(
	repository.NewBaseRepository,
	repository.NewUserRepository,
	repository.NewAuthRepository,
)

var usecaseSet = wire.NewSet(
	usecase.NewUserUseCase,
	usecase.NewAuthUseCase,
)

var handlerSet = wire.NewSet(
	handler.NewUserHandler,
	handler.NewAuthHandler,
)

var cacheSet = wire.NewSet(
	cache.NewRedisCache,
)

var databaseSet = wire.NewSet(
	database.NewPostgres,
	database.NewRedisClient,
	database.NewMongoDB,
)

var messageSet = wire.NewSet(
	messages.NewRabbitMQ,
)

var monioSet = wire.NewSet(
	minio.NewMinioClient,
)

var txManagerSet = wire.NewSet(
	transaction.NewTransactionManager,
)

func InitializeApp() (*app.App, error) {
	wire.Build(
		env.LoadEnv,
		handler.NewHandlers,
		route.NewRouter,
		// grpc.InitGRPCClient,
		app.NewApp,
		databaseSet,
		tokenSet,
		repositorySet,
		usecaseSet,
		handlerSet,
		cacheSet,
		utilSet,
		loggerSet,
		txManagerSet,
		messageSet,
	)
	return nil, nil
}

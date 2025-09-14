package app

import (
	"base-project/pkg/env"
	"base-project/pkg/messages"

	// pb "base-project/proto/generated"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/gorm"
)

type App struct {
	Router   *gin.Engine
	Env      *env.Env
	Postgres *gorm.DB
	Mongo    *mongo.Database
	RabbitMQ messages.RabbitMQ
	// ReportClient pb.ReportServiceClient
}

func NewApp(
	router *gin.Engine,
	env *env.Env,
	postgres *gorm.DB,
	mongoClient *mongo.Database,
	rabbitMQ messages.RabbitMQ,
	// reportClient pb.ReportServiceClient,
) *App {
	return &App{
		Router:   router,
		Env:      env,
		Postgres: postgres,
		Mongo:    mongoClient,
		RabbitMQ: rabbitMQ,
		// ReportClient: reportClient,
	}
}

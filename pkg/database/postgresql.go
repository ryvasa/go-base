package database

import (
	"base-project/internal/model"
	"base-project/pkg/env"
	"fmt"
	"log"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func NewPostgres(env *env.Env, logger *logrus.Logger) (*gorm.DB, error) {
	host := env.Database.Host
	port := env.Database.Port
	name := env.Database.Name
	user := env.Database.User
	password := env.Database.Password
	timezone := env.Database.Timezone

	if host == "" || port == "" || name == "" || user == "" || password == "" {
		return nil, fmt.Errorf("missing database environment variables")
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s", host, user, password, name, port, timezone)

	var db *gorm.DB
	var err error

	// Create custom GORM logger with correlation ID support
	gormLogger := NewGormLogger(logger, gormlogger.Info)

	for i := 0; i < 5; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: gormLogger,
		})
		if err == nil {
			break
		}
		log.Printf("failed to connect to DB (attempt %d): %v", i+1, err)
		time.Sleep(5 * time.Second)
	}
	if err != nil {
		return nil, err
	}

	db.AutoMigrate(
		&model.User{},
		&model.Auth{},
	)

	return db, nil
}

package env

import (
	"os"

	"github.com/joho/godotenv"
)

type Env struct {
	Server struct {
		Port   string
		AppEnv string
	}
	Database struct {
		Host     string
		User     string
		Password string
		Name     string
		Port     string
		Timezone string
	}
	Secret struct {
		JwtSecretKey string
	}
	RabbitMQ struct {
		Host     string
		User     string
		Password string
		Port     string
	}
	Redis struct {
		Host     string
		Port     string
		Password string
	}
	MongoDB struct {
		URI      string
		Database string
	}
	Casbin struct {
		ModelPath  string
		PolicyPath string
	}
	MinIO struct {
		ID       string
		Secret   string
		EndPoint string
	}
}

func LoadEnv() (*Env, error) {
	// GODOTENV for development only
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}
	env := &Env{}

	// Load Server Config
	env.Server.Port = os.Getenv("SERVER_PORT")
	env.Server.AppEnv = os.Getenv("APP_ENV")

	// Load Database Config
	env.Database.Host = os.Getenv("DB_HOST")
	env.Database.User = os.Getenv("DB_USER")
	env.Database.Port = os.Getenv("DB_PORT")
	env.Database.Password = os.Getenv("DB_PASSWORD")
	env.Database.Name = os.Getenv("DB_NAME")
	env.Database.Timezone = os.Getenv("DB_TIMEZONE")

	// Secret
	env.Secret.JwtSecretKey = os.Getenv("JWT_SECRET_KEY")

	// RabbitMQ
	env.RabbitMQ.Host = os.Getenv("RABBITMQ_HOST")
	env.RabbitMQ.User = os.Getenv("RABBITMQ_USER")
	env.RabbitMQ.Password = os.Getenv("RABBITMQ_PASSWORD")
	env.RabbitMQ.Port = os.Getenv("RABBITMQ_PORT")

	// Redis
	env.Redis.Host = os.Getenv("REDIS_HOST")
	env.Redis.Port = os.Getenv("REDIS_PORT")
	env.Redis.Password = os.Getenv("REDIS_PASSWORD")

	// MongoDB
	env.MongoDB.URI = os.Getenv("MONGODB_URI")
	env.MongoDB.Database = os.Getenv("MONGODB_DATABASE")

	// Casbin
	env.Casbin.ModelPath = os.Getenv("CASBIN_MODEL_PATH")
	env.Casbin.PolicyPath = os.Getenv("CASBIN_POLICY_PATH")

	// MINIO
	env.MinIO.ID = os.Getenv("MINIO_ID")
	env.MinIO.Secret = os.Getenv("MINIO_SECRET")
	env.MinIO.EndPoint = os.Getenv("MINIO_ENDPOINT")

	return env, nil
}

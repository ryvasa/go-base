package database

import (
	"base-project/pkg/env"

	"github.com/go-redis/redis/v8"
)

func NewRedisClient(env *env.Env) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     env.Redis.Host + ":" + env.Redis.Port,
		Password: env.Redis.Password,
		DB:       0,
	})
}

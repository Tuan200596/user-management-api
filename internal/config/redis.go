package config

import (
	"context"
	"errors"
	"time"

	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/redis/go-redis/v9"
)

type RedisConfig struct {
	Addr     string
	Username string
	Password string
	DB       int
}

func NewRedisConfig() RedisConfig {
	return RedisConfig{
		Addr: utils.GetEnv(
			"REDIS_ADDR",
			"localhost:6379",
		),
		Username: utils.GetEnv(
			"REDIS_USER",
			"",
		),
		Password: utils.GetEnv(
			"REDIS_PASSWORD",
			"",
		),
		DB: utils.GetIntEnv(
			"REDIS_DB",
			0,
		),
	}
}

func NewRedisClient() (*redis.Client, error) {
	cfg := NewRedisConfig()

	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Username:     cfg.Username,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     20,
		MinIdleConns: 5,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()

		return nil, errors.New("failed to connect to Redis")
	}

	return client, nil
}

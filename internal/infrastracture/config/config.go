package config

import (
	"board/internal/core/domain"
	"errors"
	"fmt"
	"os"
)

func Load() (*domain.Config, error) {
	dsn := fmt.Sprintf("user=%s password=%s host=%s port=%s dbname=%s sslmode=disable",
    os.Getenv("DB_USER"), 
    os.Getenv("DB_PASS"),
    os.Getenv("DB_HOST"),
    os.Getenv("DB_PORT"),
    os.Getenv("DB_NAME"), 
)
	cfg := &domain.Config{
		Port:           os.Getenv("PORT"),
		PostgresURL:    dsn,
		RedisAddr:      os.Getenv("REDIS_ADDR"),
		MinioURL:       os.Getenv("MINIO_ENDPOINT"),
		MinioKey:       os.Getenv("MINIO_ROOT_USER"),
		MinioSecret:    os.Getenv("MINIO_ROOT_PASS"),
		MinioBucket:    os.Getenv("MINIO_BUCKETNAME"),
		MinioPublicURL: os.Getenv("MINIO_PUBLIC_URL"),
	}

	if cfg.Port == "" || cfg.PostgresURL == "" || cfg.RedisAddr == "" || cfg.MinioURL == "" || cfg.MinioKey == "" || cfg.MinioSecret == "" || cfg.MinioBucket == "" || cfg.MinioPublicURL == "" {
		return &domain.Config{}, errors.New("missing required environment variables")
	}
	return cfg, nil
}

package app

import (
	"board/internal/adapters/repositories/minio"
	"board/internal/adapters/repositories/postgres"
	"board/internal/adapters/repositories/redis"
	"board/internal/core/services"
	handler "board/internal/handlers/posthandler"
	"board/internal/handlers/routes"
	"board/internal/handlers/sessionhandler"
	"board/internal/infrastracture/config"
	"log"
	"net/http"
)

func Run() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	userRepo, err := postgres.NewUserRepository(cfg.PostgresURL)
	if err != nil {
		log.Fatalf("failed to init user repository %v", err)

	}
	cache, err := redis.RedisInit(cfg.RedisAddr)
	if err != nil {
		log.Fatalf("failed to init cache %v", err)

	}
	minioStorage, err := minio.NewMinio(cfg.MinioURL, cfg.MinioKey, cfg.MinioSecret, cfg.MinioPublicURL)
	if err != nil {
		log.Fatalf("failed to init image storage %v", err)

	}
	err = minioStorage.CreateBucket(cfg.MinioBucket)
	if err != nil {
		log.Fatalf("failed to init create bucket %v", err)
	}

	svc := services.NewService(minioStorage, cache, userRepo, cfg.MinioBucket)
	svc.CleanUpTicker()

	handlers := handler.NewHandler(svc)
	session := sessionhandler.NewSession(svc)

	mux := http.NewServeMux()

	routes.SetupRoutes(mux, handlers, session)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Server error:", err)
	}

}

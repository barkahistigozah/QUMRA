package main

import (
	"context"
	"log"

	"github.com/barkah/qumra/backend/internal/config"
	"github.com/barkah/qumra/backend/internal/database"
	"github.com/barkah/qumra/backend/internal/handler"
	"github.com/barkah/qumra/backend/internal/httpserver"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("../.env", ".env")

	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("invalid config: %v", err)
	}
	ctx := context.Background()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	repo := handler.NewPostgresRepository(pool)
	router := httpserver.NewRouter(cfg, handler.New(repo, cfg.AuthTokenSecret))

	if err := router.Run(":" + cfg.APIPort); err != nil {
		log.Fatalf("run api: %v", err)
	}
}

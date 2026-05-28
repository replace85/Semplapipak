package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"semplapipak/backend/internal/config"
	"semplapipak/backend/internal/database"
	"semplapipak/backend/internal/handlers"
	"semplapipak/backend/internal/middleware"
	"semplapipak/backend/internal/repositories"
	"semplapipak/backend/internal/routes"
	"semplapipak/backend/internal/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connection failed")
	}
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("database migration failed")
	}
	if err := database.SeedDefaultUser(db, cfg); err != nil {
		log.Fatalf("database seed failed")
	}

	repo := repositories.New(db)
	authService := services.NewAuthService(repo, cfg)
	opsService := services.NewOperationsService(repo)

	router := gin.New()
	routes.Register(
		router,
		cfg,
		handlers.NewAuthHandler(authService, cfg),
		handlers.NewOperationsHandler(repo, opsService),
		middleware.Auth(authService),
	)

	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("server shutdown failed: %v", err)
	}
}

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/method-tracker-api/internal/config"
	"github.com/method-tracker-api/internal/handlers"
	"github.com/method-tracker-api/internal/repository"
	"github.com/method-tracker-api/internal/services"
	pkgredis "github.com/method-tracker-api/pkg/redis"
	"github.com/method-tracker-api/routes"
)

func main() {
	// ── Load configuration ──────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// ── Initialize Redis ────────────────────────────────────────────────
	ctx := context.Background()
	redisOpts := pkgredis.DefaultOptions(cfg.RedisAddr(), cfg.RedisPassword, cfg.RedisDB)
	redisClient, err := pkgredis.NewClient(ctx, redisOpts)
	if err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("error closing Redis connection: %v", err)
		}
	}()
	log.Println("connected to Redis successfully")

	// ── Dependency injection wiring ─────────────────────────────────────
	userRepo := repository.NewUserRepository(redisClient)
	trackingRepo := repository.NewTrackingRepository(redisClient)

	userService := services.NewUserService(userRepo)

	userHandler := handlers.NewUserHandler(userService)
	healthHandler := handlers.NewHealthHandler(redisClient)

	// ── Router setup ────────────────────────────────────────────────────
	router := routes.Setup(userHandler, healthHandler, trackingRepo)

	// ── HTTP server with graceful shutdown ───────────────────────────────
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine.
	go func() {
		log.Printf("server starting on port %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server stopped gracefully")
}

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fento-be/internal/common/database"
	"fento-be/internal/common/utils"
	"fento-be/internal/features/user"
	"fento-be/internal/router"
)

func main() {
	cfg := utils.Load()

	// Connect to Postgres (GORM).
	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	log.Println("connected to postgres")

	// Auto-migrate feature models. In production you'd usually replace this
	// with versioned SQL migrations (see /migrations).
	if err := db.AutoMigrate(&user.User{}); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// Connect to Redis.
	rdb, err := database.NewRedis(cfg.RedisURL)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	log.Println("connected to redis")

	// Build the HTTP router with all features wired in.
	handler := router.New(router.Deps{
		DB:        db,
		Redis:     rdb,
		AppEnv:    cfg.AppEnv,
		JWTSecret: cfg.JWTSecret,
		JWTTTL:    cfg.JWTTTL,
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Run the server in a goroutine so it doesn't block the shutdown handler.
	go func() {
		log.Printf("server listening on http://localhost:%s (env: %s)", cfg.Port, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	// Wait for an interrupt signal, then shut down gracefully.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("server exited cleanly")
}

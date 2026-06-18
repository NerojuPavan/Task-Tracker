package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tasktracker/backend/internal/api"
	"github.com/tasktracker/backend/internal/notifier"
	"github.com/tasktracker/backend/internal/repository"
	"github.com/tasktracker/backend/internal/service"
)

func main() {
	dbURL := env("DATABASE_URL", "postgres://tasktracker:secret@localhost:5432/tasktracker?sslmode=disable")
	port := env("PORT", "8080")
	corsOrigin := env("CORS_ORIGIN", "http://localhost:5173")
	notifInterval := env("NOTIFICATION_INTERVAL", "10m")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	repo := repository.New(pool)
	svc := service.New(repo)

	interval, err := time.ParseDuration(notifInterval)
	if err != nil {
		interval = 10 * time.Minute
	}
	worker := notifier.New(svc, interval)
	go worker.Start(ctx)

	router := api.NewRouter(svc, corsOrigin)
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

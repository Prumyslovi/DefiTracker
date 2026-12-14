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

	"github.com/gin-gonic/gin"

	authapp "defitracker/internal/application/auth"
	"defitracker/internal/config"
	"defitracker/internal/infrastructure/postgres"
	"defitracker/internal/infrastructure/security"
	httpserver "defitracker/internal/presentation/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	gin.SetMode(cfg.GinMode)

	tokenManager, err := security.NewTokenManager(
		cfg.JWTSecret,
		cfg.AccessTokenTTL,
	)
	if err != nil {
		log.Fatalf("JWT initialization error: %v", err)
	}

	startupCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := postgres.NewPool(startupCtx, cfg)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	// Repository
	userRepository := postgres.NewUserRepository(pool)

	// Application service
	authService := authapp.NewService(
		userRepository,
		tokenManager,
		security.VerifyPassword,
	)

	// HTTP handler
	authHandler := httpserver.NewAuthHandler(authService)

	// Router
	router := httpserver.NewRouter(
		pool,
		tokenManager,
		authHandler,
	)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("HTTP server listening on %s", cfg.HTTPAddr)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	stopCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-serverErrors:
		log.Fatalf("HTTP server error: %v", err)
	case <-stopCtx.Done():
		log.Println("Shutting down HTTP server...")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
}
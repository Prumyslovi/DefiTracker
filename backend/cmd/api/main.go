package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	authapp "defitracker/internal/application/auth"
	analyticsapp "defitracker/internal/application/analytics"
	notifyapp "defitracker/internal/application/notifications"
	taskapp "defitracker/internal/application/tasks"
	recapp "defitracker/internal/application/recurrence"
	userapp "defitracker/internal/application/users"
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
	if len(os.Args) > 1 && os.Args[1] == "bootstrap-admin" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		pool, err := postgres.NewPool(ctx, cfg)
		if err != nil { log.Fatalf("database connection error: %v", err) }
		defer pool.Close()
		if err := bootstrapAdmin(ctx, pool); err != nil { log.Fatalf("administrator bootstrap failed: %v", err) }
		log.Println("Первый администратор создан.")
		return
	}
	gin.SetMode(cfg.GinMode)

	tokenManager, err := security.NewTokenManager(cfg.JWTSecret, cfg.AccessTokenTTL)
	if err != nil {
		log.Fatalf("JWT initialization error: %v", err)
	}

	// Хеш создаётся один раз при запуске для одинаковой стоимости проверки неизвестных пользователей.
	dummyPassword := make([]byte, 32)
	if _, err := rand.Read(dummyPassword); err != nil {
		log.Fatalf("dummy password generation error: %v", err)
	}
	dummyHash, err := security.HashPassword(base64.RawURLEncoding.EncodeToString(dummyPassword))
	if err != nil {
		log.Fatalf("dummy password hash error: %v", err)
	}

	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := postgres.NewPool(startupCtx, cfg)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	userRepository := postgres.NewUserRepository(pool)
	authService := authapp.NewService(
		userRepository, tokenManager, security.VerifyPasswordContext, dummyHash, cfg.AccessTokenTTL, cfg.RefreshTokenTTL,
	)
	authHandler := httpserver.NewAuthHandler(authService)
	taskRepository := postgres.NewTaskRepository(pool)
	taskService := taskapp.NewService(taskRepository)
	taskHandler := httpserver.NewTaskHandler(taskService)
	managementUserRepository := postgres.NewUserManagementRepository(pool)
	userService := userapp.NewService(managementUserRepository, security.HashPasswordContext, security.VerifyPasswordContext)
	userHandler := httpserver.NewUserHandler(userService)

	recurrenceRepository := postgres.NewRecurrenceRepository(pool)
	recurrenceService := recapp.NewService(recurrenceRepository)
	recurrenceHandler := httpserver.NewRecurrenceHandler(recurrenceService)

	notificationRepository := postgres.NewNotificationRepository(pool)
	notificationService := notifyapp.NewService(notificationRepository)
	notificationHandler := httpserver.NewNotificationHandler(notificationService)

	analyticsRepository := postgres.NewAnalyticsRepository(pool)
	analyticsService := analyticsapp.NewService(analyticsRepository)
	analyticsHandler := httpserver.NewAnalyticsHandler(analyticsService)

	router := httpserver.NewRouter(pool, tokenManager, authHandler, taskHandler,
		userHandler, recurrenceHandler, notificationHandler, analyticsHandler)

	workerCtx, workerCancel := context.WithCancel(context.Background())
	var workerWG sync.WaitGroup
	workerWG.Add(1)
	go func() {
		defer workerWG.Done()
		runBackgroundWorker(workerCtx, recurrenceService, notificationService)
	}()

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("HTTP server listening on %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serverErrors:
		log.Fatalf("HTTP server error: %v", err)
	case <-stopCtx.Done():
		log.Println("Shutting down HTTP server...")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
	workerCancel()
	workerWG.Wait()
}


func runBackgroundWorker(ctx context.Context, recurring *recapp.Service, notifications *notifyapp.Service) {
	process := func() {
		recurringCtx, recurringCancel := context.WithTimeout(ctx, 30*time.Second)
		count, err := recurring.ProcessDue(recurringCtx)
		recurringCancel()
		if err != nil {
			log.Printf("Обработка повторяющихся задач завершилась ошибкой: %v", err)
		} else if count > 0 {
			log.Printf("Создано повторяющихся задач: %d", count)
		}

		notificationCtx, notificationCancel := context.WithTimeout(ctx, 30*time.Second)
		reminders, err := notifications.GenerateDeadlineReminders(notificationCtx)
		notificationCancel()
		if err != nil {
			log.Printf("Создание напоминаний о сроках завершилось ошибкой: %v", err)
		} else if reminders > 0 {
			log.Printf("Создано напоминаний о сроках: %d", reminders)
		}
	}
	process()
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			process()
		}
	}
}

package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"effective-mobile/internal/config"
	"effective-mobile/internal/handler"
	"effective-mobile/internal/repository"
	"effective-mobile/internal/service"

	"github.com/gofiber/fiber/v2"
)

// @title           REST API подписок пользователей
// @version         1.0
// @description     REST API сервис для агрегации и управления онлайн-подписками пользователей.
// @host            localhost:8080
// @BasePath        /
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	logger.Info("запуск сервиса подписок пользователей")

	cfg := config.LoadConfig()

	db, err := repository.NewPostgresDB(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
	if err != nil {
		logger.Error("не удалось подключиться к базе данных", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("не удалось закрыть соединение с базой данных", "error", err)
		}
	}()
	logger.Info("успешное подключение к базе данных")

	migrationPath := os.Getenv("MIGRATION_PATH")
	if migrationPath == "" {
		migrationPath = "./migrations/000001_create_subscriptions_table.up.sql"
	}
	logger.Info("запуск миграций базы данных", "path", migrationPath)
	if err := repository.RunMigrations(db, migrationPath); err != nil {
		logger.Error("ошибка при выполнении миграций базы данных", "error", err)
		os.Exit(1)
	}
	logger.Info("миграции базы данных успешно применены")

	repo := repository.NewPostgresRepository(db)
	svc := service.NewSubscriptionService(repo)
	h := handler.NewHandler(svc, logger)

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ReadTimeout:           10 * time.Second,
		WriteTimeout:          10 * time.Second,
		IdleTimeout:           120 * time.Second,
	})

	h.RegisterRoutes(app)

	shutdownError := make(chan error)

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigChan

		logger.Info("получен сигнал завершения работы, остановка сервера", "signal", sig.String())

		shutdownError <- app.Shutdown()
	}()

	logger.Info("сервер слушает порт", "port", cfg.Port)
	if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		logger.Error("не удалось запустить сервер", "error", err)
		os.Exit(1)
	}

	err = <-shutdownError
	if err != nil {
		logger.Error("ошибка плавного завершения работы", "error", err)
		os.Exit(1)
	}

	logger.Info("сервер успешно остановлен")
}

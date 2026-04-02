// @title          Subscription Service API
// @version        1.0
// @description    REST API для управления подписками пользователей
// @host           localhost:8080
// @BasePath       /
package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-starter/internal/core/config"
	"go-starter/internal/core/database"
	"go-starter/internal/core/transport/http/middleware"
	"go-starter/internal/core/transport/http/server"
	sub_repository "go-starter/internal/features/subscription/repository"
	sub_services "go-starter/internal/features/subscription/services"
	sub_handlers "go-starter/internal/features/subscription/transport/http"

	_ "go-starter/docs"
)

func main() {
	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	cfg := config.NewConfig()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	pool, err := database.Connect(rootCtx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	subRepo := sub_repository.NewSubscriptionRepository(pool)
	subHandler := sub_handlers.NewSubscriptionHandler(sub_services.NewSubscriptionService(subRepo))

	srv := server.New(
		server.Config{
			Port:            cfg.AppPort,
			ShutdownTimeout: 15 * time.Second,
			DrainDelay:      5 * time.Second,
			HardStopDelay:   3 * time.Second,
		},
		logger,
		middleware.Logger(logger),
		middleware.CORS(cfg.AllowedOrigins),
		middleware.SecurityHeaders(),
	)

	subGroup := server.NewRouterGroup("/subscriptions")
	subGroup.AddRoutes(subHandler.Routes()...)
	srv.RegisterGroups(subGroup)
	srv.RegisterSwagger()

	if err := srv.Run(rootCtx); err != nil {
		logger.Error("server error", slog.String("error", err.Error()))
	}
}

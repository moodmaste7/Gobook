package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gobook/internal/api"
	"gobook/internal/config"
	"gobook/internal/db"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		logger.Error("не удалось открыть базу данных", "err", err)
		os.Exit(1)
	}
	if err := db.Seed(database, cfg.AdminLogin, cfg.AdminPassword); err != nil {
		logger.Error("не удалось подготовить базу данных", "err", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.New(database, cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("сервер запущен", "url", "http://localhost:"+cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("ошибка сервера", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("останавливаем сервер")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("не удалось корректно остановить сервер", "err", err)
	}
	logger.Info("сервер остановлен")
}

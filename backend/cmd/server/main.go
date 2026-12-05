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

	"friday/backend/internal/api"
	"friday/backend/internal/catchreport"
	"friday/backend/internal/config"
	"friday/backend/internal/database"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		logger.Error("could not connect to MongoDB", "error", err)
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = db.Close(shutdownCtx)
	}()

	server := api.NewServer(db, cfg)
	if cfg.SeedDemo {
		if err := server.Seed(ctx); err != nil {
			logger.Warn("demo seed failed", "error", err)
		}
	}
	if err := server.EnsureWorkspaces(ctx); err != nil {
		logger.Warn("workspace migration failed", "error", err)
	}
	if err := server.BackfillBoardVersions(ctx); err != nil {
		logger.Warn("board version backfill failed", "error", err)
	}
	if err := server.BackfillItemAssignees(ctx); err != nil {
		logger.Warn("assignee backfill failed", "error", err)
	}
	if err := server.BackfillItemFlags(ctx); err != nil {
		logger.Warn("item flag backfill failed", "error", err)
	}
	if err := server.BackfillItemDates(ctx); err != nil {
		logger.Warn("item date backfill failed", "error", err)
	}
	go server.RunDueReminders(ctx, 6*time.Hour)

	catch := catchreport.NewFromEnv()
	catch.Startup("Friday API started")
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           catch.Wrap(server.Router()),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		logger.Info("Friday API listening", "addr", httpServer.Addr, "oidc", cfg.OIDCEnabled(), "registration", cfg.AllowRegistration)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}

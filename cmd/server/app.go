package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/LHyphen/realworld/internal/data"
	"github.com/LHyphen/realworld/internal/server"
	"github.com/LHyphen/realworld/internal/server/middleware"
	"github.com/LHyphen/realworld/internal/service"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

type App struct {
	log    *slog.Logger
	server *http.Server
}

func NewApp(flagconf string, logger *slog.Logger) (*App, func(), error) {
	cfg, err := server.NewConfig(flagconf)
	if err != nil {
		return nil, nil, err
	}
	db, err := data.NewDatabase(cfg)
	if err != nil {
		return nil, nil, err
	}
	dataData, cleanup, err := data.NewData(logger, db)
	if err != nil {
		return nil, nil, err
	}
	jwtClient := middleware.NewJwtClient(cfg)
	userRepo := data.NewUserRepo(logger, dataData)
	userFollowRepo := data.NewUserFollowRepo(logger, dataData)
	userService := service.NewUserService(logger, cfg, userRepo, userFollowRepo, jwtClient)
	httpServer := server.NewHttpServer(logger, cfg, jwtClient, userService)
	app := &App{
		server: httpServer,
		log:    logger.With("module", "app"),
	}
	return app, func() {
		cleanup()
	}, nil
}

func (a *App) Run() error {
	// Create a done channel to signal when the shutdown is complete
	done := make(chan bool, 1)

	// Run graceful shutdown in a separate goroutine
	go a.gracefulShutdown(a.server, done)

	// TODO log换一下
	a.log.Info("Server started", "addr", a.server.Addr)
	err := a.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server error: %w", err)
	}

	// Wait for the graceful shutdown to complete
	<-done
	a.log.Info("Graceful shutdown complete.")

	return nil
}

func (a *App) gracefulShutdown(apiServer *http.Server, done chan bool) {
	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Listen for the interrupt signal.
	<-ctx.Done()
	a.log.Info("shutting down gracefully, press Ctrl+C again to force")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := apiServer.Shutdown(ctx); err != nil {
		a.log.Error("Server forced to shutdown", "err", err)
	}

	a.log.Info("Server exiting")

	// Notify the main goroutine that the shutdown is complete
	done <- true
}

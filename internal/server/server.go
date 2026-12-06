package server

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/SapphireDAOO/contract-api/internal/api/routes"
	"github.com/SapphireDAOO/contract-api/internal/config"
)

func Run() error {
	if err := loadEnv(); err != nil {
		return err
	}
	setupLogging()

	cfg, err := config.Load(config.Path())
	if err != nil {
		return err
	}
	slog.Info("configuration loaded", "network", cfg.Network)

	deps, err := newDependencies(cfg)
	if err != nil {
		return err
	}
	defer deps.close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listeners := deps.startListeners(ctx)

	contractHandler := deps.contractHandler(cfg)
	healthHandler := deps.healthHandler()
	router := routes.Route(contractHandler, healthHandler)

	if err := serve(ctx, newHTTPServer(router)); err != nil {
		return err
	}

	listeners.Wait()
	slog.Info("shutdown complete")
	return nil
}

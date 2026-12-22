package server

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	cfg "github.com/janobono/captcha-service/internal/config"
	"github.com/janobono/captcha-service/internal/db"
)

func Run(config *cfg.ServerConfig, dependencies Dependencies) {
	if config == nil {
		config = cfg.InitConfig()
	}

	initSlog(config)

	if dependencies == nil {
		dataSource := db.NewDataSource(config.DbConfig)
		defer dataSource.Close()

		dependencies = NewDependencies(config, dataSource)
	}

	slog.Info("Starting server...")

	grpcServer := NewGrpcServer(dependencies).Start()
	httpServer := NewHttpServer(dependencies).Start()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	slog.Info("Server started. Press Ctrl+C to exit.")

	<-stop
	slog.Info("Shutting down server...")

	grpcServer.GracefulStop()
	slog.Info("gRPC server stopped gracefully")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		slog.Error("Http server forced to stop", "error", err)
	} else {
		slog.Info("Http server stopped gracefully")
	}

	slog.Info("Server shut down")
}

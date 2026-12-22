package server

import (
	"errors"
	"log/slog"
	"net/http"
)

type HttpServer struct {
	dependencies Dependencies
}

func NewHttpServer(dependencies Dependencies) *HttpServer {
	return &HttpServer{dependencies}
}

func (s *HttpServer) Start() *http.Server {
	slog.Info("Starting http server...")

	httpServer := &http.Server{
		Addr:    s.dependencies.ServerConfig().HTTPAddress,
		Handler: NewRouter(s.dependencies),
	}

	// Start server in goroutine
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Failed to serve", "error", err)
			panic(err)
		}
	}()

	slog.Info("Http server started", "port", s.dependencies.ServerConfig().HTTPAddress)
	return httpServer
}

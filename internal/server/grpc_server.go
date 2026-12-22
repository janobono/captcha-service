package server

import (
	"log/slog"
	"net"

	"github.com/janobono/captcha-service/generated/proto/captcha"
	"google.golang.org/grpc"
)

type GrpcServer struct {
	dependencies Dependencies
}

func NewGrpcServer(dependencies Dependencies) *GrpcServer {
	return &GrpcServer{dependencies}
}

func (s *GrpcServer) Start() *grpc.Server {
	slog.Info("Starting gRPC server...")

	lis, err := net.Listen("tcp", s.dependencies.ServerConfig().GRPCAddress)
	if err != nil {
		slog.Error("Failed to listen", "error", err)
		panic(err)
	}

	grpcServer := grpc.NewServer()

	captcha.RegisterCaptchaServiceServer(grpcServer, NewCaptchaServer(s.dependencies))

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			slog.Error("Failed to serve", "error", err)
			panic(err)
		}
	}()

	slog.Info("gRPC server started", "port", s.dependencies.ServerConfig().GRPCAddress)
	return grpcServer
}

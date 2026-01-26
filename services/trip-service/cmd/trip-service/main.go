package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	grpcsrv "ride-sharing/services/trip-service/internal/infrastructure/grpc"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
	"ride-sharing/shared/env"
	"syscall"

	"google.golang.org/grpc"
)

var (
	grpcAddr = env.GetString("GRPC_ADDR", ":9093")
)

func main() {

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	slog.Info("Wiring trip-service")
	repo := repository.NewInMemRepository()
	svc := service.NewService(repo)

	// Start gRPC server
	slog.Info("Starting trip-service gRPC server", "address", grpcAddr)
	lst, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		slog.Error("Failed to start TCP listener for gRPC server", "error", err)
		os.Exit(1)
	}
	server := grpc.NewServer()
	// TODO init grpc handlers

	grpcsrv.NewGRPCHandler(server, svc)

	// Set up graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
		<-signals
		cancel()
	}()

	go func() {
		if err = server.Serve(lst); err != nil {
			slog.Error("Failed to start gRPC server", "error", err)
			cancel()
		}
	}()

	<-ctx.Done() // wait for context cancel (either b/c of signals, or server error
	slog.Info("trip-service gRPC server shutting down...")
	server.GracefulStop()
	slog.Info("trip-service gRPC server shut down successfully.")
}
